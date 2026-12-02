package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type StockPrice struct {
	ID        int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	Symbol    string          `gorm:"size:16;not null;uniqueIndex:uidx_stock_price_symbol_datetime" json:"symbol"`
	Stock     Stock           `gorm:"foreignKey:Symbol;references:Symbol;constraint:OnDelete:CASCADE" json:"-"`
	Datetime  time.Time       `gorm:"type:timestamp;not null;uniqueIndex:uidx_stock_price_symbol_datetime" json:"datetime"`
	Open      decimal.Decimal `gorm:"type:numeric(20,11);not null" json:"open"`
	High      decimal.Decimal `gorm:"type:numeric(20,11);not null" json:"high"`
	Low       decimal.Decimal `gorm:"type:numeric(20,11);not null" json:"low"`
	Close     decimal.Decimal `gorm:"type:numeric(20,11);not null" json:"close"`
	Volume    int64           `gorm:"not null" json:"volume"`
	FetchedAt time.Time       `gorm:"type:timestamp;not null" json:"fetched_at"`
}
