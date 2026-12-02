package service

import (
	"context"
	"errors"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/repository"
	"github.com/shopspring/decimal"
)

type stockPriceStore interface {
	Add(context.Context, string, time.Time, decimal.Decimal, decimal.Decimal, decimal.Decimal, decimal.Decimal, int64, time.Time) error
	ListDaily(context.Context, string, time.Time) ([]models.StockPrice, error)
}

type StockPriceService struct {
	stockPrices stockPriceStore
}

func NewStockPriceService(stockPrices stockPriceStore) *StockPriceService {
	return &StockPriceService{stockPrices: stockPrices}
}

func (s *StockPriceService) Add(ctx context.Context, symbol string, datetime time.Time, open decimal.Decimal, high decimal.Decimal, low decimal.Decimal, close decimal.Decimal, volume int64, fetchAt time.Time) error {
	symbol = normalizeSymbol(symbol)
	if !symbolPattern.MatchString(symbol) {
		return ErrInvalidSymbol
	}
	err := s.stockPrices.Add(ctx, symbol, datetime, open, high, low, close, volume, fetchAt)
	if errors.Is(err, repository.ErrDuplicate) {
		return nil // Repeating the same add is safe and creates no duplicate row.
	}
	return err
}
func (s *StockPriceService) ListDaily(ctx context.Context, symbol string, date time.Time) ([]models.StockPrice, error) {
	return s.stockPrices.ListDaily(ctx, symbol, date)
}
