package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// OrderRepository contiene le query GORM per gli ordini degli utenti
type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// Add inserisce l'ordine, restituisce true se è stato inserito, false se esisteva già un ordine
// con la stessa (user_id, idempotency_key), in modo da rendere l'inserimento è idempotente e atomico
func (r *OrderRepository) Add(ctx context.Context, order *models.Order) (bool, error) {
	res := r.db.WithContext(ctx).
		Omit(clause.Associations).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "idempotency_key"}},
			DoNothing: true,
		}).
		Create(order)
	if res.Error != nil {
		return false, fmt.Errorf("add order: %w", res.Error)
	}
	return res.RowsAffected > 0, nil
}

// GetByKey restituisce l'ordine registrato con quella idempotencyKey
// viene usato per rispondere alle richieste ripetute
func (r *OrderRepository) GetByKey(ctx context.Context, userID int64, idempotencyKey string) (*models.Order, error) {
	var order models.Order
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND idempotency_key = ?", userID, idempotencyKey).
		First(&order).Error; err != nil {
		return nil, fmt.Errorf("get order by key: %w", err)
	}
	return &order, nil
}

// List restituisce gli ordini effettuati posseduti dall'utente
func (r *OrderRepository) List(ctx context.Context, userID int64) ([]models.Order, error) {
	var orders []models.Order
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC, symbol ASC").
		Find(&orders).Error; err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	return orders, nil
}

// ListPeriod restituisce gli ordini effettuati posseduti dall'utente e creati in un determinato periodo
func (r *OrderRepository) ListPeriod(ctx context.Context, userID int64, begin, end time.Time) ([]models.Order, error) {
	var orders []models.Order
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND created_at >= ? AND created_at <= ?", userID, begin, end).
		Order("created_at DESC, symbol ASC").
		Find(&orders).Error; err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	return orders, nil
}
func (r *OrderRepository) ListSymbol(ctx context.Context, userID int64, symbol string) ([]models.Order, error) {
	var orders []models.Order
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND symbol = ?", userID, symbol).
		Order("created_at DESC, symbol ASC").
		Find(&orders).Error; err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	return orders, nil
}

// ListSymbolAndPeriod restituisce gli ordini effettuati posseduti dall'utente di un simbolo in un determinato periodo
func (r *OrderRepository) ListSymbolAndPeriod(ctx context.Context, userID int64, symbol string, begin, end time.Time) ([]models.Order, error) {
	var orders []models.Order
	// Pulizia dell'intervallo
	begin = time.Date(begin.Year(), begin.Month(), begin.Day(), 0, 0, 0, 0, time.UTC)
	end = begin.AddDate(0, 0, 1).Add(-time.Nanosecond)

	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND created_at >= ? AND created_at <= ? and symbol = ?", userID, begin, end, symbol).
		Order("created_at DESC, symbol ASC").
		Find(&orders).Error; err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	return orders, nil
}
