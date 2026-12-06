package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/repository"
)

// Errori che il provider traduce dai propri codici HTTP. Stanno nel service perché è il
// service a decidere cosa farne: un simbolo sconosciuto non si riprova, un rate limit
// interrompe il ciclo corrente, ogni altro errore si riprova.
var (
	ErrSymbolNotFound = errors.New("symbol not found at provider")
	ErrRateLimited    = errors.New("provider rate limit reached")
)

const (
	// NYSE/NASDAQ chiudono alle 16:00 di New York. Si aspetta altri 30 minuti prima di
	// considerare definitivo il dato della giornata.
	marketCloseHour   = 16
	marketCloseMinute = 0
	publishDelay      = 30 * time.Minute

	retryAttempts   = 3 // tentativi per ogni richiesta al provider
	stocksRetryBase = 30 * time.Second
	stocksRetryMax  = 10 * time.Minute
)

// Interfacce dichiarate dal consumer: il service chiede solo ciò che usa

type popularSymbolReader interface {
	ListPopularSymbols(context.Context) ([]string, error)
}

type trackedStore interface {
	Add(ctx context.Context, symbol string, seenAt time.Time) error
	ListSymbolsToUpdate(ctx context.Context, now time.Time) ([]models.TrackedSymbol, error)
	TraceSync(ctx context.Context, symbol string, at, nextSyncAt time.Time) error
}

type stockCatalog interface {
	UpsertMany(context.Context, []models.Stock) error
	Count(context.Context) (int64, error)
}

type priceBatchWriter interface {
	UpsertMany(context.Context, []models.StockPrice) error
}

// SyncDeps raccoglie le dipendenze: si assemblano nel main.
type SyncDeps struct {
	Symbols  popularSymbolReader
	Tracked  trackedStore
	Catalog  stockCatalog
	Prices   priceBatchWriter
	Provider MarketDataProvider
	Logger   *slog.Logger
}

// SyncConfig ha valori predefiniti sensati: i campi a zero vengono sostituiti.
type SyncConfig struct {
	SymbolsEvery time.Duration  // default 15 secondi
	PricesEvery  time.Duration  // default 60 secondi
	MinCallGap   time.Duration  // pausa minima fra due richieste sui prezzi (default 8 secondi)
	RetryBackoff time.Duration  // pausa base fra i tentativi verso il provider (default 1 secondo)
	Location     *time.Location // fuso del mercato (default America/New_York)
}

// SyncService esegue tre procedure indipendenti, ciascuna con il proprio ritmo:
//
//  1. SyncStocks: catalogo dei titoli. Subito se il catalogo è vuoto, altrimenti una volta al
//     giorno dopo la chiusura del mercato. Se fallisce ritenta con attesa crescente
//  2. SyncSymbols: ogni 15 secondi chiede a Identity (gRPC) i simboli seguiti
//  3. SyncPrices: ogni 60 secondi scarica i prezzi dei simboli seguiti che ne hanno bisogno
//
// Catalogo e prezzi condividono il limite di richieste del provider, quindi non si
// sovrappongono mai (providerSlot)
type SyncService struct {
	symbols  popularSymbolReader
	tracked  trackedStore
	catalog  stockCatalog
	prices   priceBatchWriter
	provider MarketDataProvider
	log      *slog.Logger
	cfg      SyncConfig
	now      func() time.Time

	// Una sola procedura alla volta parla con il provider. Canale da 1 posto e non mutex,
	// perché l'attesa si può annullare. Protegge anche lastCall.
	providerSlot chan struct{}
	lastCall     time.Time
}

func NewSyncService(deps SyncDeps, cfg SyncConfig) (*SyncService, error) {
	if cfg.SymbolsEvery <= 0 {
		cfg.SymbolsEvery = 15 * time.Second
	}
	if cfg.PricesEvery <= 0 {
		cfg.PricesEvery = 60 * time.Second
	}
	if cfg.MinCallGap <= 0 {
		cfg.MinCallGap = 8 * time.Second // piano gratuito Twelve Data: 8 richieste al minuto
	}
	if cfg.RetryBackoff <= 0 {
		cfg.RetryBackoff = time.Second
	}
	if cfg.Location == nil {
		location, err := time.LoadLocation("America/New_York")
		if err != nil {
			return nil, fmt.Errorf("load market timezone: %w", err)
		}
		cfg.Location = location
	}
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &SyncService{
		symbols:      deps.Symbols,
		tracked:      deps.Tracked,
		catalog:      deps.Catalog,
		prices:       deps.Prices,
		provider:     deps.Provider,
		log:          logger,
		cfg:          cfg,
		now:          time.Now,
		providerSlot: make(chan struct{}, 1),
	}, nil
}

// Run avvia le tre procedure e ritorna quando il context termina
func (s *SyncService) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for _, loop := range []func(context.Context){s.runStocks, s.runSymbols, s.runPrices} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			loop(ctx)
		}()
	}
	wg.Wait()
}

func (s *SyncService) runSymbols(ctx context.Context) {
	every(ctx, s.cfg.SymbolsEvery, func() {
		if err := s.SyncSymbols(ctx); err != nil {
			s.log.Warn("symbols sync failed, will retry", "error", err)
		}
	})
}

func (s *SyncService) runPrices(ctx context.Context) {
	every(ctx, s.cfg.PricesEvery, func() {
		if err := s.SyncPrices(ctx); err != nil {
			s.log.Warn("prices sync stopped, will continue next cycle", "error", err)
		}
	})
}

// runStocks parte subito se il catalogo è vuoto, altrimenti aspetta la prossima chiusura.
// Dopo un errore ritenta con attesa crescente (30 secondi, 1 minuto... fino a 10 minuti)
func (s *SyncService) runStocks(ctx context.Context) {
	var delay time.Duration
	if ready, err := s.CatalogReady(ctx); err == nil && ready {
		delay = s.untilNextClose()
	}
	failures := 0
	for {
		if !sleep(ctx, delay) {
			return
		}
		if err := s.SyncStocks(ctx); err != nil {
			failures++
			delay = min(stocksRetryBase<<min(failures-1, 5), stocksRetryMax)
			s.log.Error("stocks sync failed, retrying", "error", err, "retry_in", delay)
			continue
		}
		failures = 0
		delay = s.untilNextClose()
	}
}

func (s *SyncService) untilNextClose() time.Duration {
	now := s.now()
	return nextCutoff(now, s.cfg.Location).Sub(now)
}

// CatalogReady dice se il catalogo contiene almeno un titolo. Serve a a RPC con
// cui Identity verifica un simbolo prima di aggiungerlo ai favorites.
func (s *SyncService) CatalogReady(ctx context.Context) (bool, error) {
	total, err := s.catalog.Count(ctx)
	if err != nil {
		return false, err
	}
	return total > 0, nil
}

// SyncStocks scarica il catalogo dei titoli e lo salva in batch.
func (s *SyncService) SyncStocks(ctx context.Context) error {
	if err := s.acquireProvider(ctx); err != nil {
		return err
	}
	defer s.releaseProvider()

	var fetched []models.Stock
	err := s.retry(ctx, func() (err error) {
		fetched, err = s.provider.FetchStocks(ctx)
		return err
	})
	s.lastCall = time.Now() // i prezzi rispettano la pausa minima anche dopo il catalogo
	if err != nil {
		return err
	}

	// Postgres rifiuta un upsert in batch che tocca due volte la stessa riga, quindi li filtriamo
	stocks := make([]models.Stock, 0, len(fetched))
	seen := make(map[string]struct{}, len(fetched))
	for _, stock := range fetched {
		stock.Symbol = normalizeSymbol(stock.Symbol)
		if !symbolPattern.MatchString(stock.Symbol) {
			continue
		}
		if _, duplicate := seen[stock.Symbol]; duplicate {
			continue
		}
		seen[stock.Symbol] = struct{}{}
		stocks = append(stocks, stock)
	}
	if len(stocks) == 0 {
		return errors.New("provider returned an empty catalog")
	}
	if err := s.catalog.UpsertMany(ctx, stocks); err != nil {
		return err
	}
	s.log.Info("stocks synced", "stocks", len(stocks))
	return nil
}

// SyncSymbols chiede a Identity i simboli seguiti e li registra con LastSeenAt = adesso.
// Il retry della RPC è nel client (identityclient.SymbolSource).
func (s *SyncService) SyncSymbols(ctx context.Context) error {
	ready, err := s.CatalogReady(ctx)
	if err != nil {
		return err
	}
	if !ready {
		return nil // senza catalogo nessun simbolo è valido: si aspetta SyncStocks
	}

	raw, err := s.symbols.ListPopularSymbols(ctx)
	if err != nil {
		return fmt.Errorf("read followed symbols from Identity: %w", err)
	}

	// Stesso LastSeenAt per tutto il ciclo: i valori più recenti sono i simboli attivi.
	seenAt := s.now().UTC()
	seen := make(map[string]struct{}, len(raw))
	for _, item := range raw {
		symbol := normalizeSymbol(item)
		if !symbolPattern.MatchString(symbol) {
			s.log.Warn("ignoring malformed symbol from Identity", "symbol", item)
			continue
		}
		if _, duplicate := seen[symbol]; duplicate {
			continue
		}
		seen[symbol] = struct{}{}

		err := s.tracked.Add(ctx, symbol, seenAt)
		switch {
		case err == nil:
		case errors.Is(err, repository.ErrNotInCatalog):
			s.log.Warn("followed symbol not in catalog, skipping", "symbol", symbol)
		default:
			return err
		}
	}
	return nil
}

// SyncPrices scarica i prezzi dei simboli attivi il cui NextSyncAt è passato o mai impostato.
// Se sono più di quanti il limite di richieste consenta in un ciclo, i rimanenti restano "da
// aggiornare" e vengono presi al ciclo successivo.
func (s *SyncService) SyncPrices(ctx context.Context) error {
	items, err := s.tracked.ListSymbolsToUpdate(ctx, s.now().UTC())
	if err != nil || len(items) == 0 {
		return err
	}
	if err := s.acquireProvider(ctx); err != nil {
		return err
	}
	defer s.releaseProvider()

	for _, item := range items {
		err := s.syncSymbol(ctx, item.Symbol)
		switch {
		case err == nil:
		case errors.Is(err, ErrRateLimited), ctx.Err() != nil:
			return err // le richieste successive fallirebbero allo stesso modo
		default:
			// un simbolo che fallisce non blocca gli altri; NextSyncAt invariato = riprovato al ciclo dopo
			s.log.Error("price sync failed", "symbol", item.Symbol, "error", err)
		}
	}
	return nil
}

// syncSymbol scarica e salva i prezzi di un simbolo. LastSyncedAt e NextSyncAt si scrivono per
// ultimi: se un passo fallisce il simbolo resta com'era e il ciclo dopo ripete tutto (upsert).
func (s *SyncService) syncSymbol(ctx context.Context, symbol string) error {
	var prices []models.StockPrice
	err := s.retry(ctx, func() (err error) {
		if err := s.throttle(ctx); err != nil {
			return err
		}
		prices, err = s.provider.FetchDailyPrices(ctx, symbol)
		return err
	})
	if errors.Is(err, ErrSymbolNotFound) {
		// Nel catalogo ma senza prezzi: si rimanda alla prossima chiusura.
		s.log.Warn("no prices at provider, will retry after next close", "symbol", symbol, "error", err)
		return s.traceSync(ctx, symbol)
	}
	if err != nil {
		return err
	}

	for i := range prices {
		prices[i].Symbol = symbol // deve coincidere con la chiave esterna verso stocks
	}
	if err := s.prices.UpsertMany(ctx, prices); err != nil {
		return err
	}
	if err := s.traceSync(ctx, symbol); err != nil {
		return err
	}
	s.log.Info("prices synced", "symbol", symbol, "rows", len(prices))
	return nil
}

// traceSync registra LastSyncedAt = adesso e NextSyncAt = prossima chiusura.
func (s *SyncService) traceSync(ctx context.Context, symbol string) error {
	now := s.now().UTC()
	return s.tracked.TraceSync(ctx, symbol, now, nextCutoff(now, s.cfg.Location).UTC())
}

// retry ripete fn fino a retryAttempts volte con pausa crescente. Non ritenta gli errori che
// riprovare subito non risolve: simbolo sconosciuto, rate limit, servizio in chiusura.
func (s *SyncService) retry(ctx context.Context, fn func() error) error {
	var err error
	for attempt := 1; attempt <= retryAttempts; attempt++ {
		if err = fn(); err == nil {
			return nil
		}
		if errors.Is(err, ErrSymbolNotFound) || errors.Is(err, ErrRateLimited) || ctx.Err() != nil {
			return err
		}
		if attempt < retryAttempts && !sleep(ctx, time.Duration(attempt)*s.cfg.RetryBackoff) {
			return ctx.Err()
		}
	}
	return err
}

func (s *SyncService) acquireProvider(ctx context.Context) error {
	select {
	case s.providerSlot <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *SyncService) releaseProvider() { <-s.providerSlot }

// throttle garantisce una pausa minima fra due richieste al provider.
// Va chiamata solo con providerSlot acquisito
func (s *SyncService) throttle(ctx context.Context) error {
	if wait := s.cfg.MinCallGap - time.Since(s.lastCall); wait > 0 && !sleep(ctx, wait) {
		return ctx.Err()
	}
	s.lastCall = time.Now()
	return nil
}

// every esegue task subito e poi a ogni intervallo, finché il context non termina.
func every(ctx context.Context, interval time.Duration, task func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		task()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// sleep attende d; restituisce false se il context termina prima.
func sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// nextCutoff restituisce il primo istante successivo a now in cui il dato di una giornata di
// borsa è definitivo: 16:00 New York + ritardo di pubblicazione, solo nei giorni feriali.
// I festivi di borsa non sono gestiti: il simbolo viene comunque rimandato alla chiusura seguente.
func nextCutoff(now time.Time, location *time.Location) time.Time {
	local := now.In(location)
	cutoff := time.Date(local.Year(), local.Month(), local.Day(),
		marketCloseHour, marketCloseMinute, 0, 0, location).Add(publishDelay)
	if !cutoff.After(now) {
		cutoff = cutoff.AddDate(0, 0, 1)
	}
	for cutoff.Weekday() == time.Saturday || cutoff.Weekday() == time.Sunday {
		cutoff = cutoff.AddDate(0, 0, 1)
	}
	return cutoff
}
