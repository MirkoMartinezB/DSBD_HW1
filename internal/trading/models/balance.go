package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Balance struct {
	UserID    int64           `gorm:"primaryKey;autoIncrement:false"`
	Saldo     decimal.Decimal `gorm:"type:numeric(18,4);not null;check:chk_balance_saldo,saldo >= 0"`
	CreatedAt time.Time
}
