package repository

import (
	"context"

	"gorm.io/gorm"
)

// Tx raccoglie i repository legati alla stessa transazione
type Tx struct {
	Balances  *BalanceRepository
	Positions *PositionRepository
	Orders    *OrderRepository
}

// Store apre le transazioni, il service le usa per eseguire più operazioni in modo atomico
type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

// Transaction esegue atomicOperation in una transazione fra diversi repository,
// se non vi è alcun errore (nil) viene effettuato il commit, altrimenti il rollback
func (s *Store) Transaction(ctx context.Context, atomicOperation func(*Tx) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return atomicOperation(&Tx{
			Balances:  &BalanceRepository{db: tx},
			Positions: &PositionRepository{db: tx},
			Orders:    &OrderRepository{db: tx},
		})
	})
}
