package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrInsufficientQuantity = errors.New("cannot procede: insufficient quantity")
var ErrSymbolNotFound = errors.New("symbol not found")

// PositionRepository contiene le query GORM per i simboli presenti nel "portafoglio" degli utenti
type PositionRepository struct {
	db *gorm.DB
}

func NewPositionRepository(db *gorm.DB) *PositionRepository {
	return &PositionRepository{db: db}
}

// Increase aggiunge quantity alla posizione, creandola se non esiste (upsert)
func (r *PositionRepository) Increase(ctx context.Context, userID int64, symbol string, quantity int64) error {
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "user_id"}, {Name: "symbol"}},
			DoUpdates: clause.Assignments(map[string]any{
				"quantity": gorm.Expr("positions.quantity + ?", quantity),
			}),
		}).
		Create(&models.Position{UserID: userID, Symbol: symbol, Quantity: quantity}).Error
	if err != nil {
		return fmt.Errorf("increase position: %w", err)
	}
	return nil
}

// Decrease sottrae quantity dalla posizione, L'UPDATE è atomico e il CHECK (quantity >= 0)
// rifiuta di vendere più di quanto posseduto, anche con richieste concorrenti.
// Se la posizione non esiste non c'è nulla da vendere
func (r *PositionRepository) Decrease(ctx context.Context, userID int64, symbol string, quantity int64) error {
	res := r.db.WithContext(ctx).Model(&models.Position{}).
		Where("user_id = ? AND symbol = ?", userID, symbol).
		UpdateColumn("quantity", gorm.Expr("quantity - ?", quantity))
	if errors.Is(res.Error, gorm.ErrCheckConstraintViolated) {
		return ErrInsufficientQuantity
	}
	if res.Error != nil {
		return fmt.Errorf("decrease position: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrInsufficientQuantity
	}
	return nil
}

// Get restituisce la posizione dell'utente su un simbolo;
// quantità 0 se non ne possiede
func (r *PositionRepository) Get(ctx context.Context, userID int64, symbol string) (*models.Position, error) {
	var position models.Position
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND symbol = ?", userID, symbol).
		First(&position).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSymbolNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get position: %w", err)
	}
	return &position, nil
}

// List restituisce i titoli posseduti dall'utente con quantità > 0
func (r *PositionRepository) List(ctx context.Context, userID int64) ([]models.Position, error) {
	var positions []models.Position
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND quantity > 0", userID).
		Order("symbol ASC").
		Find(&positions).Error; err != nil {
		return nil, fmt.Errorf("list positions: %w", err)
	}
	return positions, nil
}
