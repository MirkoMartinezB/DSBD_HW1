package repository

import (
	"gorm.io/gorm"
)

// OrderRepository contiene le query GORM per gli ordini degli utenti
type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}
