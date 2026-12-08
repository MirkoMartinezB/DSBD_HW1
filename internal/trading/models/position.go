package models

type Position struct {
	UserID   int64  `gorm:"primaryKey;autoIncrement:false"`
	Symbol   string `gorm:"primaryKey;size:16"`
	Quantity int64  `gorm:"not null;check:chk_position_quantity,quantity >= 0"`
}
