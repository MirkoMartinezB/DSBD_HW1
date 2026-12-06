package service

import (
	"context"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
)

// MarketDataProvider descrive i dati esterni che il service può richiedere
// Non voglio che il service dipenda unicamente dalla configurazione specifica di Twelve Data
type MarketDataProvider interface {
	FetchStocks(ctx context.Context) ([]models.Stock, error)
	FetchDailyPrices(ctx context.Context, symbol string) ([]models.StockPrice, error)
}

type MarketDataProviderService struct {
	marketDataProvider MarketDataProvider
}

func NewMarketDataProviderService(marketDataProvider MarketDataProvider) *MarketDataProviderService {
	return &MarketDataProviderService{marketDataProvider: marketDataProvider}
}

func (m *MarketDataProviderService) FetchStocks(ctx context.Context) ([]models.Stock, error) {
	return m.marketDataProvider.FetchStocks(ctx)
}

func (m *MarketDataProviderService) FetchDailyPrices(ctx context.Context, symbol string) ([]models.StockPrice, error) {
	return m.marketDataProvider.FetchDailyPrices(ctx, symbol)
}
