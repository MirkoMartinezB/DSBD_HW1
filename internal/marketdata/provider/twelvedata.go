package provider

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/config"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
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
// Sfrutto la paginazione presente nell'endpoint indicando
// come outputsize 100 per avere performance costanti
func (p *TwelveDataClient) FetchStocks(ctx context.Context) ([]models.Stock, error) {
	stocks := make([]models.Stock, 0)

	for page := int64(1); ; page++ {
		resp, _, err := p.client.ReferenceDataAPI.GetStocks(ctx).
			Exchange(p.config.StockExchange).
			Type_(twelvedata.TypeEnum(p.config.StockType)).
			Page(page).
			Outputsize(100).
			Execute()
		if err != nil {
			return nil, fmt.Errorf("request stock catalog from Twelve Data: %w", err)
		}

		items := resp.GetData()
		for _, item := range items {
			stocks = append(stocks, models.Stock{
				Symbol:   item.GetSymbol(),
				Name:     item.GetName(),
				Currency: item.GetCurrency(),
				Exchange: item.GetExchange(),
				Country:  item.GetCountry(),
				Type:     item.GetType(),
			})
		}

		if len(items) < 100 {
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
	resp, _, err := p.client.MarketDataAPI.GetTimeSeries(ctx).
		Symbol(symbol).
		Interval(twelvedata.IntervalEnum(p.config.Interval)).
		Outputsize(30).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("request time series for %s from Twelve Data: %w", symbol, err)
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
