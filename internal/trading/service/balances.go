package service

import (
	"context"
	"errors"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/repository"
	"github.com/shopspring/decimal"
)

// OpenBalance apre il saldo dell'utente accreditando il capitale iniziale come Signing Bonus
// Saldo e bonus nascono nella stessa transazione. È ripetibile: la chiave fissa utilizzata come idempotencyKey
// del bonus fa si che una seconda chiamata non accrediti di nuovo e restituisca il saldo attuale
func (s *TradingService) OpenBalance(ctx context.Context, userID int64) error {
	bonus := decimal.NewFromFloat(models.SigningBonusCash)
	err := s.store.Transaction(ctx, func(tx *repository.Tx) error {
		if err := tx.Balances.Create(ctx, userID); err != nil {
			return err
		}
		_, _, err := s.applyOrder(ctx, tx, models.Order{
			UserID:         userID,
			IdempotencyKey: models.KeySigningBonus,
			Symbol:         models.SymbolCash,
			CausaleID:      models.CausaleSigningBonus,
			Quantity:       1,
			Price:          bonus,
			Total:          bonus,
		})
		return err
	})
	if err != nil {
		return err
	}
	return nil
}

// EnsureBalance garantisce che l'utente abbia un saldo, se non c'è lo apre con il bonus
// le chiamate ripetute sono idempotenti ed ogni caso il costo è molto ridotto (costa una sola lettura).
func (s *TradingService) EnsureBalance(ctx context.Context, userID int64) error {
	_, err := s.balances.Get(ctx, userID)
	if errors.Is(err, ErrNoBalance) {
		return s.OpenBalance(ctx, userID)
	}
	return err
}

// GetBalance restituisce il saldo dell'utente
func (s *TradingService) GetBalance(ctx context.Context, userID int64) (*models.Balance, error) {
	return s.balances.Get(ctx, userID)
}
