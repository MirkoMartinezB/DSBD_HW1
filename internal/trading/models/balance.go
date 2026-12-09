package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Balance struct {
	UserID    int64           `gorm:"primaryKey;autoIncrement:false" json:"user_id"`
	Saldo     decimal.Decimal `gorm:"type:numeric(18,4);not null;check:chk_balance_saldo,saldo >= 0" json:"saldo"`
	CreatedAt time.Time
}
