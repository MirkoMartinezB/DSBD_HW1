package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrNotFound = errors.New("stock not found")

// StockRepository contiene le query GORM
type StockRepository struct {
	db *gorm.DB
}

func NewStockRepository(db *gorm.DB) *StockRepository {
	return &StockRepository{db: db}
}

// List restituisce l'elenco completo delle stock
func (r *StockRepository) List(ctx context.Context) ([]models.Stock, error) {
	var stocks []models.Stock
	if err := r.db.WithContext(ctx).
		Order("symbol ASC").
		Find(&stocks).Error; err != nil {
		return nil, fmt.Errorf("list stocks: %w", err)
	}
	return stocks, nil
}

// ListByName restituisce le stocks per contenuto di nome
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

// Get restituisce la singola stock ricercata per simbolo
func (r *StockRepository) Get(ctx context.Context, symbol string) (*models.Stock, error) {
	var stock models.Stock

	err := r.db.WithContext(ctx).
		Where("symbol = ?", symbol).
		First(&stock).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get stock: %w", err)
	}
	return &stock, nil
}

// UpsertMany salva il catalogo in batch. Il chiamante deve passare simboli senza duplicati
func (r *StockRepository) UpsertMany(ctx context.Context, stocks []models.Stock) error {
	if len(stocks) == 0 {
		return nil
	}
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "symbol"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"name", "currency", "exchange", "country", "type",
			}),
		}).
		CreateInBatches(stocks, 500).Error
	if err != nil {
		return fmt.Errorf("upsert %d stocks: %w", len(stocks), err)
	}
	return nil
}

// Count restituisce il numero di stocks presenti nel db, viene utilizzato per
// popolare la tabella fuori dalle schedulazioni pianificate
func (r *StockRepository) Count(ctx context.Context) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&models.Stock{}).Count(&total).Error; err != nil {
		return 0, fmt.Errorf("count stocks: %w", err)
	}
	return total, nil
}
