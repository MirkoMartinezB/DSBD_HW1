package models

import "time"

// Favorite collega un utente a un simbolo seguito
// l'index composto impedisce doppioni
type Favorite struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"not null;uniqueIndex:idx_favorites_user_symbol" json:"user_id"`
	Symbol    string    `gorm:"size:16;not null;uniqueIndex:idx_favorites_user_symbol" json:"symbol"`
	CreatedAt time.Time `json:"created_at"`
	User      User      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

// Verrà utilizzato per recuperare unicamente i simboli realmente seguiti dagli utenti
// senza fare richieste duplicate che potrebbero sprecare le risorse limitate offerte dal provider
type PopularSymbol struct {
	Symbol        string `gorm:"column:symbol"`
	FavoriteCount int64  `gorm:"column:favorite_count"`
}
