package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNoBalance         = errors.New("balance not opened")
	ErrInsufficientFunds = errors.New("insufficient funds")
)

// BalanceRepository contiene le query GORM per il balance (saldo) degli utenti
type BalanceRepository struct {
	db *gorm.DB
}

func NewBalanceRepository(db *gorm.DB) *BalanceRepository {
	return &BalanceRepository{db: db}
}

// Create apre il saldo a zero, se esiste già non fa nulla
func (r *BalanceRepository) Create(ctx context.Context, userID int64) error {
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.Balance{UserID: userID}).Error; err != nil {
		return fmt.Errorf("create balance: %w", err)
	}
	return nil
}

// Get restituisce il balance di un utente
func (r *BalanceRepository) Get(ctx context.Context, userID int64) (*models.Balance, error) {
	var balance models.Balance
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&balance).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNoBalance
	}
	if err != nil {
		return nil, fmt.Errorf("get balance: %w", err)
	}
	return &balance, nil
}

// Apply viene utilizzato per sommare un delta (positivo o negativo) al saldo corrente.
// L'Update è atomico ed CHECK (saldo >= 0) rifiuta l'eventuale scoperto anche con richieste concorrenti
func (r *BalanceRepository) Apply(ctx context.Context, userID int64, delta decimal.Decimal) error {
	res := r.db.WithContext(ctx).Model(&models.Balance{}).
		Where("user_id = ?", userID).
		UpdateColumn("saldo", gorm.Expr("saldo + ?", delta))
	if errors.Is(res.Error, gorm.ErrCheckConstraintViolated) {
		return ErrInsufficientFunds
	}
	if res.Error != nil {
		return fmt.Errorf("update balance: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNoBalance
	}
	return nil
}
