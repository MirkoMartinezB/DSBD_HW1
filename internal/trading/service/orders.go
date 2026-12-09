package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/shared/marketdataclient"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/repository"
	"github.com/shopspring/decimal"
)

// sideToCausale traduce il lato dell'ordine nella causale corrispondente
var sideToCausale = map[string]int64{
	"BUY":  models.CausaleBuy,
	"SELL": models.CausaleSell,
}

// PlaceOrderRequest raccoglie ciò che arriva dal client: prezzo e totale li decide il sistema
type PlaceOrderRequest struct {
	UserID         int64
	IdempotencyKey string
	Symbol         string
	Side           string // BUY o SELL
	Quantity       int64
}

// PlaceOrder esegue un ordine al prezzo dell'ultima chiusura disponibile. Il secondo valore è true
// se l'ordine era già stato eseguito (richiesta ripetuta con la stessa chiave): in quel caso
// il portafoglio non viene toccato e si restituisce l'ordine originale
func (s *TradingService) PlaceOrder(ctx context.Context, req PlaceOrderRequest) (models.Order, bool, error) {
	// 1. Validazione dell'input
	if err := validateIdempotencyKey(req.IdempotencyKey); err != nil {
		return models.Order{}, false, err
	}
	symbol := normalizeSymbol(req.Symbol)
	if !symbolPattern.MatchString(symbol) {
		return models.Order{}, false, ErrInvalidSymbol
	}
	causaleID, ok := sideToCausale[strings.ToUpper(strings.TrimSpace(req.Side))]
	if !ok {
		return models.Order{}, false, ErrInvalidSide
	}
	if req.Quantity <= 0 {
		return models.Order{}, false, ErrInvalidQuantity
	}

	// 2. Chiamate a Marketdata, fuori dalla transazione
	exists, err := s.market.ValidateSymbol(ctx, symbol)
	if err != nil {
		return models.Order{}, false, fmt.Errorf("%w: %v", ErrMarketdataUnavailable, err)
	}
	if !exists {
		return models.Order{}, false, ErrUnknownSymbol
	}
	last, err := s.market.GetLastPrice(ctx, symbol)
	if errors.Is(err, marketdataclient.ErrPriceNotFound) {
		return models.Order{}, false, ErrPriceUnavailable
	}
	if err != nil {
		return models.Order{}, false, fmt.Errorf("%w: %v", ErrMarketdataUnavailable, err)
	}

	// 3. Il totale si fissa ora e non cambia più
	price := last.Close.Round(4)
	order := models.Order{
		UserID:         req.UserID,
		IdempotencyKey: req.IdempotencyKey,
		Symbol:         symbol,
		CausaleID:      causaleID,
		Quantity:       req.Quantity,
		Price:          price,
		Total:          price.Mul(decimal.NewFromInt(req.Quantity)).Round(4),
	}

	// 4. Una sola transazione: ordine, saldo e posizione insieme, oppure niente
	var (
		saved    models.Order
		replayed bool
	)
	err = s.store.Transaction(ctx, func(tx *repository.Tx) error {
		var err error
		saved, replayed, err = s.applyOrder(ctx, tx, order)
		return err
	})
	if err != nil {
		return models.Order{}, false, err
	}
	return saved, replayed, nil
}

// applyOrder registra l'ordine e ne applica gli effetti. Va chiamata dentro una transazione:
// se un passo fallisce, il chiamante restituisce l'errore e tutto viene annullato.
// Lo usano PlaceOrder e OpenBalance (il Signing Bonus è un ordine con causale propria)
func (s *TradingService) applyOrder(ctx context.Context, tx *repository.Tx, order models.Order) (models.Order, bool, error) {
	// 1. L'ordine si inserisce per primo: se la chiave esiste già, l'inserimento non fa nulla
	inserted, err := tx.Orders.Add(ctx, &order)
	if err != nil {
		return models.Order{}, false, err
	}
	if !inserted {
		existing, err := tx.Orders.GetByKey(ctx, order.UserID, order.IdempotencyKey)
		if err != nil {
			return models.Order{}, false, err
		}
		// Stessa chiave ma ordine diverso: errore del client, non una ripetizione
		if existing.Symbol != order.Symbol || existing.CausaleID != order.CausaleID || existing.Quantity != order.Quantity {
			return models.Order{}, false, ErrIdempotencyConflict
		}
		return *existing, true, nil
	}

	// 2. Segni della causale
	causale, ok := causaleByID(order.CausaleID)
	if !ok {
		return models.Order{}, false, fmt.Errorf("unknown causale %d", order.CausaleID)
	}

	// 3. Saldo: il CHECK (saldo >= 0) rifiuta lo scoperto con ErrInsufficientFunds
	delta := order.Total.Mul(decimal.NewFromInt(causale.SegnoBalance))
	if err := tx.Balances.Apply(ctx, order.UserID, delta); err != nil {
		return models.Order{}, false, err
	}

	// 4. Posizione, se la causale la modifica (il Signing Bonus ha SegnoPosition = 0)
	switch {
	case causale.SegnoPosition > 0:
		err = tx.Positions.Increase(ctx, order.UserID, order.Symbol, order.Quantity)
	case causale.SegnoPosition < 0:
		err = tx.Positions.Decrease(ctx, order.UserID, order.Symbol, order.Quantity)
	}
	if err != nil {
		return models.Order{}, false, err
	}
	return order, false, nil
}

// List restituisce l'elenco completo degli ordini effettuati da un utente
// in futuro bisognerà gestire la paginazione nel recupero dei dati
func (s *TradingService) List(ctx context.Context, userID int64) ([]models.Order, error) {
	return s.orders.List(ctx, userID)
}

func (s *TradingService) ListSymbol(ctx context.Context, userID int64, symbol string) ([]models.Order, error) {
	// Pulizia dell'intervallo

	return s.orders.ListSymbol(ctx, userID, symbol)
}

func (s *TradingService) ListPeriod(ctx context.Context, userID int64, begin, end time.Time) ([]models.Order, error) {
	// Pulizia dell'intervallo
	begin = time.Date(begin.Year(), begin.Month(), begin.Day(), 0, 0, 0, 0, time.UTC)
	end = end.AddDate(0, 0, 1).Add(-time.Nanosecond)
	return s.orders.ListPeriod(ctx, userID, begin, end)
}
func (s *TradingService) ListSymbolAndPeriod(ctx context.Context, userID int64, symbol string, begin, end time.Time) ([]models.Order, error) {
	// Pulizia dell'intervallo
	begin = time.Date(begin.Year(), begin.Month(), begin.Day(), 0, 0, 0, 0, time.UTC)
	end = end.AddDate(0, 0, 1).Add(-time.Nanosecond)
	return s.orders.ListSymbolAndPeriod(ctx, userID, symbol, begin, end)
}

func validateIdempotencyKey(key string) error {
	// 64 è la lunghezza della colonna; la chiave del bonus è riservata al sistema
	if key == "" || len(key) > 64 || key == models.KeySigningBonus {
		return ErrInvalidIdempotencyKey
	}
	return nil
}

// causaleByID cerca la causale fra quelle precaricate che sono costanti per cui non serve leggerle dal database
func causaleByID(id int64) (models.Causale, bool) {
	for _, causale := range models.Causali {
		if causale.ID == id {
			return causale, true
		}
	}
	return models.Causale{}, false
}
