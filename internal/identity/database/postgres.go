package database

import (
	"context"
	"fmt"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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

		return nil, fmt.Errorf("open identity database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get identity sql database: %w", err)
	}

	// Configurazione dei pool di connessioni e del lifetime massimo
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	// Ping del db per vedere se otteniamo risposta
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping identity database: %w", err)
	}

	return db, nil
}

// AutoMigrate permette di creare / aggiornare la struttura delle tabelle nel db
// a partire dalle struct presenti nei package models
// ovvero è come se lanciassimo CREATE / ALTER TABLE ...
func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&models.User{}, &models.Favorite{}); err != nil {
		return fmt.Errorf("auto-migrate identity schema: %w", err)
	}
	return nil
}

// Ping verifica la connessione
func Ping(ctx context.Context, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get identity sql database: %w", err)
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("ping identity database: %w", err)
	}
	return nil
}

// Close rilascia il pool SQL quando il processo Identity sta terminando
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get identity sql database: %w", err)
	}
	return sqlDB.Close()
}
