package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrDuplicate = errors.New("record already exists")

// StockRepository contiene le query GORM
type StockRepository struct {
	db *gorm.DB
}

func NewStockRepository(db *gorm.DB) *StockRepository {
	return &StockRepository{db: db}
}

func (r *StockRepository) AddOrUpdate(ctx context.Context, symbol string, name string, currency string, exchange string, country string, stockType string) error {
	stock := models.Stock{Symbol: symbol, Name: name, Currency: currency, Exchange: exchange, Country: country, Type: stockType}
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "symbol"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"name",
				"currency",
				"exchange",
				"country",
				"type",
			}),
		}).
		Create(&stock).Error

	if err != nil {
		return fmt.Errorf("add or update stock %s: %w", stock.Symbol, err)
	}

	return nil
}

func (r *StockRepository) List(ctx context.Context) ([]models.Stock, error) {
	var stocks []models.Stock
	if err := r.db.WithContext(ctx).
		Order("symbol ASC").
		Find(&stocks).Error; err != nil {
		return nil, fmt.Errorf("list stocks: %w", err)
	}
	return stocks, nil
}

func (r *StockRepository) ListByName(ctx context.Context, name string) ([]models.Stock, error) {
	var stocks []models.Stock
	if err := r.db.WithContext(ctx).
		Where("name ILIKE ?", "%"+name+"%").
		Order("symbol ASC").
		Find(&stocks).Error; err != nil {
		return nil, fmt.Errorf("list stocks by name: %w", err)
	}
	return stocks, nil
}

func (r *StockRepository) Get(ctx context.Context, symbol string) (*models.Stock, error) {
	var stock models.Stock
	if err := r.db.WithContext(ctx).
		Where("symbol = ?", symbol).
		First(&stock).Error; err != nil {
		return nil, fmt.Errorf("get stock: %w", err)
	}
	return &stock, nil
}
