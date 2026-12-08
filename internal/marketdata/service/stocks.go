package service

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/repository"
)

var (
	ErrInvalidSymbol = errors.New("invalid symbol")
	ErrStockNotFound = errors.New("stock not found")
	symbolPattern    = regexp.MustCompile(`^[A-Z0-9][A-Z0-9.-]{0,15}$`)
)

type stockStore interface {
	List(context.Context) ([]models.Stock, error)
	ListByName(context.Context, string) ([]models.Stock, error)
	Get(context.Context, string) (*models.Stock, error)
	UpsertMany(context.Context, []models.Stock) error
	Count(context.Context) (int64, error)
}

type StockService struct {
	stocks stockStore
}

func NewStockService(stocks stockStore) *StockService {
	return &StockService{stocks: stocks}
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
	stock, err := s.stocks.Get(ctx, symbol)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrStockNotFound
	}
	return stock, err
}

// UpsertMany normalizza, scarta i simboli malformati e elimina copie ridondanti prima di scrivere
func (s *StockService) UpsertMany(ctx context.Context, in []models.Stock) error {
	out := make([]models.Stock, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, st := range in {
		st.Symbol = normalizeSymbol(st.Symbol)
		if !symbolPattern.MatchString(st.Symbol) {
			continue
		}
		if _, dup := seen[st.Symbol]; dup {
			continue
		}
		seen[st.Symbol] = struct{}{}
		out = append(out, st)
	}
	if len(out) == 0 {
		return errors.New("no valid stocks to save")
	}
	return s.stocks.UpsertMany(ctx, out)
}

func (s *StockService) Count(ctx context.Context) (int64, error) { return s.stocks.Count(ctx) }

func normalizeSymbol(symbol string) string {
	return strings.ToUpper(strings.TrimSpace(symbol))
}
