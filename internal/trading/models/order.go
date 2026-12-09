package models

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	SymbolCash       = "$CASH"         // simbolo speciale del Signing Bonus
	KeySigningBonus  = "signing-bonus" // idempotency key fissa per il signing bonus
	SigningBonusCash = 10000.00        // 10k$ di bonus
)

type Order struct {
	ID             int64           `gorm:"primaryKey" json:"id"`
	UserID         int64           `gorm:"not null;uniqueIndex:ux_orders_user_key" json:"user_id"`
	IdempotencyKey string          `gorm:"size:64;not null;uniqueIndex:ux_orders_user_key" json:"idempotency_key"`
	Symbol         string          `gorm:"size:16;not null" json:"symbol"`
	CausaleID      int64           `gorm:"not null" json:"causale_id"`
	Causale        Causale         `gorm:"foreignKey:CausaleID;references:ID;constraint:OnDelete:RESTRICT" json:"-"`
	Quantity       int64           `gorm:"not null;check:chk_order_quantity,quantity > 0" json:"quantity"`
	Price          decimal.Decimal `gorm:"type:numeric(18,4);not null" json:"price"`
	Total          decimal.Decimal `gorm:"type:numeric(18,4);not null;check:chk_order_total,total > 0" json:"total"` // quantità × prezzo
	CreatedAt      time.Time
}
