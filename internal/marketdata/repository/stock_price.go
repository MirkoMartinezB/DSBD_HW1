package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type StockPriceRepository struct {
	db *gorm.DB
}

func NewStockPriceRepository(db *gorm.DB) *StockPriceRepository {
	return &StockPriceRepository{db: db}
}

// UpsertMany salva tutti i prezzi in poche query invece di una per riga, riducendo l'overhead
// ON CONFLICT (symbol, datetime) DO UPDATE rende il ripetersi dello stesso sync innocuo
// e permette di sovrascrivere il valore provvisorio di una giornata ancora aperta
func (r *StockPriceRepository) UpsertMany(ctx context.Context, prices []models.StockPrice) error {
	if len(prices) == 0 {
		return nil
	}
	err := r.db.WithContext(ctx).
		Omit(clause.Associations).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "symbol"}, {Name: "datetime"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"open", "high", "low", "close", "volume", "fetched_at",
			}),
		}).
		CreateInBatches(prices, 100).Error
	if err != nil {
		return fmt.Errorf("upsert %d stock prices: %w", len(prices), err)
	}
	return nil
}

// ListDaily restituisce la lista dei prezzi di una slice di simboli di un determinato giorno
func (r *StockPriceRepository) ListDaily(ctx context.Context, symbols []string, date time.Time) ([]models.StockPrice, error) {
	var stockPrices []models.StockPrice
	day := date.Format("2006-01-02")
	if err := r.db.WithContext(ctx).
		Where("symbol IN ? AND DATE(datetime) = ?", symbols, day).
		Order("symbol, datetime DESC").
		Find(&stockPrices).Error; err != nil {
		return nil, fmt.Errorf("list stock prices: %w", err)
	}
	return stockPrices, nil
}

// ListLasts restituisce l'elenco dei prezzi di più recenti una slice di simboli
func (r *StockPriceRepository) ListLasts(ctx context.Context, symbols []string) ([]models.StockPrice, error) {
	if len(symbols) == 0 {
		return nil, nil
	}
	var stockPrices []models.StockPrice
	if err := r.db.WithContext(ctx).
		Select("DISTINCT ON (symbol) *").
		Where("symbol IN ?", symbols).
		Order("symbol, datetime DESC").
		Find(&stockPrices).Error; err != nil {
		return nil, fmt.Errorf("list last stock prices: %w", err)
	}
	return stockPrices, nil
}

// ListPeriod restituisce l'elenco dei prezzi di una slice di simboli per un determinato periodo
func (r *StockPriceRepository) ListPeriod(ctx context.Context, symbols []string, begin, end time.Time) ([]models.StockPrice, error) {
	if len(symbols) == 0 {
		return nil, nil
	}
	// Pulizia dell'intervallo
	begin = time.Date(begin.Year(), begin.Month(), begin.Year(), 0, 0, 0, 0, time.UTC)
	end = begin.AddDate(0, 0, 1).Add(-time.Nanosecond)
	if !begin.Before(end) {
		return nil, fmt.Errorf("invalid period: begin (%s) must be before or equal to end (%s)", begin, end)
	}

	var stockPrices []models.StockPrice
	if err := r.db.WithContext(ctx).
		Where("symbol IN ? AND datetime >= ? and datetime <=", symbols, begin, end).
		Order("symbol asc, datetime DESC").
		Find(&stockPrices).Error; err != nil {
		return nil, fmt.Errorf("list stock prices: %w", err)
	}
	return stockPrices, nil
}
