package service

import (
	"context"
	"errors"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
)

type stockPriceStore interface {
	UpsertMany(context.Context, []models.StockPrice) error
	ListDaily(context.Context, []string, time.Time) ([]models.StockPrice, error)
	ListLasts(context.Context, []string) ([]models.StockPrice, error)
	ListPeriod(context.Context, []string, time.Time, time.Time) ([]models.StockPrice, error)
}

type StockPriceService struct {
	stockPrices stockPriceStore
}

func NewStockPriceService(stockPrices stockPriceStore) *StockPriceService {
	return &StockPriceService{stockPrices: stockPrices}
}

// UpsertMany permette di aggiornare o inserire in batch i prezzi di stock differenti
// prima di lasciare al repo l'inserimento del dato effettua dei controlli su eventuali duplicati
// e sulla presenza di dati non in formato corretto
func (s *StockPriceService) UpsertMany(ctx context.Context, in []models.StockPrice) error {
	out := make([]models.StockPrice, 0, len(in))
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
	return s.stockPrices.UpsertMany(ctx, out)
}

func (s *StockPriceService) ListDaily(ctx context.Context, symbols []string, date time.Time) ([]models.StockPrice, error) {
	return s.stockPrices.ListDaily(ctx, symbols, date)
}

func (s *StockPriceService) ListLast(ctx context.Context, symbols []string) ([]models.StockPrice, error) {
	return s.stockPrices.ListLasts(ctx, symbols)
}

func (s *StockPriceService) ListPeriod(ctx context.Context, symbols []string, begin, end time.Time) ([]models.StockPrice, error) {
	return s.stockPrices.ListPeriod(ctx, symbols, begin, end)
}
