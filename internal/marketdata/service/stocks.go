package service

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
)

var (
	ErrInvalidSymbol = errors.New("invalid symbol")
	symbolPattern    = regexp.MustCompile(`^[A-Z0-9][A-Z0-9.-]{0,15}$`)
)

type stockStore interface {
	AddOrUpdate(context.Context, string, string, string, string, string, string) error
	List(context.Context) ([]models.Stock, error)
	ListByName(context.Context, string) ([]models.Stock, error)
	Get(context.Context, string) (*models.Stock, error)
}

type StockService struct {
	stocks stockStore
}

func NewStockService(stocks stockStore) *StockService {
	return &StockService{stocks: stocks}
}

func (s *StockService) AddOrUpdate(ctx context.Context, symbol string, name string, currency string, exchange string, country string, stockType string) error {
	symbol = normalizeSymbol(symbol)
	if !symbolPattern.MatchString(symbol) {
		return ErrInvalidSymbol
	}
	err := s.stocks.AddOrUpdate(ctx, symbol, name, currency, exchange, country, stockType)
	return err
}

func (s *StockService) List(ctx context.Context) ([]models.Stock, error) {
	return s.stocks.List(ctx)
}

func (s *StockService) ListByName(ctx context.Context, name string) ([]models.Stock, error) {
	return s.stocks.ListByName(ctx, name)
}

func (s *StockService) Get(ctx context.Context, symbol string) (*models.Stock, error) {
	symbol = normalizeSymbol(symbol)
	if !symbolPattern.MatchString(symbol) {
		return nil, ErrInvalidSymbol
	}
	return s.stocks.Get(ctx, symbol)
}

func normalizeSymbol(symbol string) string {
	return strings.ToUpper(strings.TrimSpace(symbol))
}
