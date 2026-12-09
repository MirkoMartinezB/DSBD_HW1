package database

import (
	"context"
	"fmt"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Open crea la connessione GORM a PostgreSQL e controlla subito che sia raggiungibile
// ctx è il context standard Go: qui porta il timeout del tentativo di connessione.
func Open(ctx context.Context, dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true,
		// Disabilitiamo il ping automatico di GORM per utilizzare quello della libreria context di Go
		DisableAutomaticPing: true,
	})
	if err != nil {

		return nil, fmt.Errorf("open trading database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get trading sql database: %w", err)
	}

	// Configurazione dei pool di connessioni e del lifetime massimo
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	// Ping del db per vedere se otteniamo risposta
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping trading database: %w", err)
	}

	return db, nil
}

// AutoMigrate permette di creare / aggiornare la struttura delle tabelle nel db
// a partire dalle struct presenti nei package models
// ovvero è come se lanciassimo CREATE / ALTER TABLE ...
func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&models.Causale{}, &models.Balance{}, &models.Order{}, &models.Position{}); err != nil {
		return fmt.Errorf("auto-migrate trading schema: %w", err)
	}
	return nil
}

// SeedCausali inserisce le causali predefinite. È idempotente: se ci sono già
// (riavvio del servizio) non fa nulla.
func SeedCausali(db *gorm.DB) error {
	err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.Causali).Error
	if err != nil {
		return fmt.Errorf("seed causali: %w", err)
	}
	return nil
}

// Ping verifica la connessione
func Ping(ctx context.Context, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get trading sql database: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("ping trading database: %w", err)
	}
	return nil
}

// Close rilascia il pool SQL quando il processo trading sta terminando
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get trading sql database: %w", err)
	}
	return sqlDB.Close()
}
