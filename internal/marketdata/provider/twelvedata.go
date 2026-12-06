package provider

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/config"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/service"
	"github.com/shopspring/decimal"
	"github.com/twelvedata/twelvedata-go/twelvedata"
)

// TwelveDataClient viene utilizzato per incapsulare il client
// che sfrutta le librerie offerte direttamente da twelvedata
type TwelveDataClient struct {
	client *twelvedata.APIClient
	config config.Config
}

func NewTwelveDataClient(cfg config.Config) (*TwelveDataClient, error) {
	sdkConfig, err := twelvedata.NewConfig(cfg.ApiKeyTwelveData)
	if err != nil {
		return nil, fmt.Errorf("configure Twelve Data client: %w", err)
	}
	return &TwelveDataClient{client: twelvedata.NewAPIClient(sdkConfig), config: cfg}, nil
}

// FetchStocks recupera l'elenco degli stock filtrato per exchange e tipo (NASDAQ - common stock)
// Sfrutto la paginazione presente nell'endpoint indicando come outputsize 100 per avere performance costanti
func (p *TwelveDataClient) FetchStocks(ctx context.Context) ([]models.Stock, error) {
	stocks := make([]models.Stock, 0)
	seen := make(map[string]struct{})

	// Il tetto di pagine e il controllo sui simboli nuovi evitano un ciclo infinito
	// se l'endpoint ignorasse la paginazione e restituisse sempre lo stesso elenco
	for page := int64(1); page <= maxCatalogPages; page++ {
		resp, httpResp, err := p.client.ReferenceDataAPI.GetStocks(ctx).
			Exchange(p.config.StockExchange).
			Type_(twelvedata.TypeEnum(p.config.StockType)).
			Page(page).
			Outputsize(100).
			Execute()
		if err != nil {
			return nil, mapProviderError("stock catalog", httpResp, err)
		}

		items := resp.GetData()
		newItems := 0
		for _, item := range items {
			if _, duplicate := seen[item.GetSymbol()]; duplicate {
				continue
			}
			seen[item.GetSymbol()] = struct{}{}
			newItems++
			stocks = append(stocks, models.Stock{
				Symbol:   item.GetSymbol(),
				Name:     item.GetName(),
				Currency: item.GetCurrency(),
				Exchange: item.GetExchange(),
				Country:  item.GetCountry(),
				Type:     item.GetType(),
			})
		}

		if len(items) < 100 || newItems == 0 {
			break
		}
		// Dato che il numero di stock è molto grande ed il rate è di 8 al minuto
		// eseguo una richiesta ogni 9 secondi in modo da non superare questo rate
		err = wait(ctx, 9*time.Second)
		if err != nil {
			return nil, err
		}
	}

	return stocks, nil
}

func (p *TwelveDataClient) FetchDailyPrices(ctx context.Context, symbol string) ([]models.StockPrice, error) {
	resp, httpResp, err := p.client.MarketDataAPI.GetTimeSeries(ctx).
		Symbol(symbol).
		Interval(twelvedata.IntervalEnum(p.config.Interval)).
		Outputsize(30).
		Execute()
	if err != nil {
		return nil, mapProviderError(symbol, httpResp, err)
	}

	fetchedAt := time.Now().UTC()
	prices := make([]models.StockPrice, 0, len(resp.GetValues()))

	for _, value := range resp.GetValues() {
		datetime, err := time.Parse("2006-01-02", value.GetDatetime())
		if err != nil {
			return nil, fmt.Errorf("parse datetime for %s: %w", symbol, err)
		}

		open, err := decimal.NewFromString(value.GetOpen())
		if err != nil {
			return nil, fmt.Errorf("parse open price for %s: %w", symbol, err)
		}

		high, err := decimal.NewFromString(value.GetHigh())
		if err != nil {
			return nil, fmt.Errorf("parse high price for %s: %w", symbol, err)
		}

		low, err := decimal.NewFromString(value.GetLow())
		if err != nil {
			return nil, fmt.Errorf("parse low price for %s: %w", symbol, err)
		}

		closePrice, err := decimal.NewFromString(value.GetClose())
		if err != nil {
			return nil, fmt.Errorf("parse close price for %s: %w", symbol, err)
		}

		volume, err := strconv.ParseInt(value.GetVolume(), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse volume for %s: %w", symbol, err)
		}

		prices = append(prices, models.StockPrice{
			Symbol:    symbol,
			Datetime:  datetime,
			Open:      open,
			High:      high,
			Low:       low,
			Close:     closePrice,
			Volume:    volume,
			FetchedAt: fetchedAt,
		})
	}

	return prices, nil
}

// Limito il rate di ogni richiesta mettendo un timer fra una richieste
// e l'altra in modo da rispettare il rate di 8 richieste per minuto
func wait(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// maxCatalogPages limita le pagine richieste: 100 titoli a pagina, quindi 200 pagine bastano di molto
const maxCatalogPages = 200

// mapProviderError traduce l'errore del provider in quelli del service, così il service
// non conosce HTTP: ErrRateLimited ferma il ciclo, ErrSymbolNotFound non si ritenta subito.
//
// DA VERIFICARE con una chiamata reale: che Execute() restituisca *http.Response come secondo
// valore, e come Twelve Data segnali un simbolo inesistente (HTTP 400/404 oppure 200 con errore).
func mapProviderError(what string, httpResp *http.Response, err error) error {
	if httpResp != nil {
		switch httpResp.StatusCode {
		case http.StatusTooManyRequests:
			return fmt.Errorf("%w (%s): %v", service.ErrRateLimited, what, err)
		case http.StatusBadRequest, http.StatusNotFound:
			return fmt.Errorf("%w (%s): %v", service.ErrSymbolNotFound, what, err)
		}
	}
	return fmt.Errorf("request %s from Twelve Data: %w", what, err)
}
