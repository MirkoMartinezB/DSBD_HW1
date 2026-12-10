package models

import "time"

type Stock struct {
	Symbol    string    `gorm:"size:16;not null;primaryKey" json:"symbol"`
	Name      string    `gorm:"size:255;not null" json:"name"`
	Currency  string    `gorm:"size:3;not null" json:"currency"`
	Exchange  string    `gorm:"size:255" json:"exchange"`
	Country   string    `gorm:"size:255" json:"country"`
	Type      string    `gorm:"size:255" json:"type"`
	CreatedAt time.Time `json:"created_at"`

	Prices  []StockPrice   `gorm:"foreignKey:Symbol;references:Symbol;constraint:OnDelete:CASCADE" json:"-"`
	Tracked *TrackedSymbol `gorm:"foreignKey:Symbol;references:Symbol;constraint:OnDelete:CASCADE" json:"-"`
}
