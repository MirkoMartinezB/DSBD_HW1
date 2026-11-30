package models

import "time"

// User è il modello persistito da GORM nella tabella users.
// PasswordHash non deve essere mai serializzato nelle risposte JSON.
type User struct {
	ID           int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	Email        string     `gorm:"size:255;not null;uniqueIndex:idx_users_email" json:"email"` // Indice univoco: un account per email.
	PasswordHash string     `gorm:"not null" json:"-"`
	FullName     string     `gorm:"size:255;not null" json:"full_name"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
}
