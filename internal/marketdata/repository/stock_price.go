package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type StockPriceRepository struct {
	db *gorm.DB
}

func NewStockPriceRepository(db *gorm.DB) *StockPriceRepository {
	return &StockPriceRepository{db: db}
}

func (r *StockPriceRepository) Add(ctx context.Context, symbol string, datetime time.Time, open decimal.Decimal, high decimal.Decimal, low decimal.Decimal, close decimal.Decimal, volume int64, fetchedAt time.Time) error {
	stockPrice := models.StockPrice{
		Symbol:    symbol,
		Datetime:  datetime,
		Open:      open,
		High:      high,
		Low:       low,
		Close:     close,
		Volume:    volume,
		FetchedAt: fetchedAt,
	}
	return r.Upsert(ctx, stockPrice)
}

// Tramite l'upsert sfruttiamo gorm per simulare il vincolo sql
// INSERT ... ON CONFLICT (symbol, datetime) DO UPDATE
func (r *StockPriceRepository) Upsert(ctx context.Context, price models.StockPrice) error {
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "symbol"},
				{Name: "datetime"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"open",
				"high",
				"low",
				"close",
				"volume",
				"fetched_at",
			}),
		}).
		Create(&price).Error

	if err != nil {
		return fmt.Errorf("upsert stock price for %s: %w", price.Symbol, err)
	}

	return nil
}

func (r *StockPriceRepository) ListDaily(ctx context.Context, symbol string, date time.Time) ([]models.StockPrice, error) {
	var stockPrices []models.StockPrice
	day := date.Format("2006-01-02")
	if err := r.db.WithContext(ctx).
		Where("symbol = ? AND DATE(datetime) = ?", symbol, day).
		Order("datetime DESC").
		Find(&stockPrices).Error; err != nil {
		return nil, fmt.Errorf("list stock prices: %w", err)
	}
	return stockPrices, nil
}
