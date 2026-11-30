package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type StockPriceRepository struct {
	db *gorm.DB
}

func NewStockPriceRepository(db *gorm.DB) *StockPriceRepository {
	return &StockPriceRepository{db: db}
}

func (r *StockPriceRepository) Add(ctx context.Context, symbol string, datetime time.Time, open decimal.Decimal, high decimal.Decimal, low decimal.Decimal, close decimal.Decimal, volume int64) error {
	stockPrice := models.StockPrice{
		Symbol:   symbol,
		Datetime: datetime,
		Open:     open,
		High:     high,
		Low:      low,
		Close:    close,
		Volume:   volume,
	}
	if err := r.db.WithContext(ctx).Create(&stockPrice).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrDuplicate
		}
		return fmt.Errorf("add stock price: %w", err)
	}
	return nil
}

func (r *StockPriceRepository) ListDaily(ctx context.Context, symbol string, date time.Time) ([]models.StockPrice, error) {
	var stockPrices []models.StockPrice
	day := date.Format("YYYY-MM-DD")
	if err := r.db.WithContext(ctx).
		Where("symbol = ? AND DATE(datetime) = ?", symbol, day).
		Order("datetime DESC").
		Find(&stockPrices).Error; err != nil {
		return nil, fmt.Errorf("list stock prices: %w", err)
	}
	return stockPrices, nil
}
