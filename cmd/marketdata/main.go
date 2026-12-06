package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	_ "time/tzdata" // fuso di New York incorporato nel binario

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/config"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/database"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/identityclient"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/provider"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/repository"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/service"
	"os"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Il timeout evita che l'avvio resti bloccato se PostgreSQL non risponde
	openCtx, cancelOpen := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := database.Open(openCtx, cfg.DatabaseDSN)
	cancelOpen()
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("close marketdata database: %v", err)
		}
	}()

	if err := database.AutoMigrate(db); err != nil {
		return err
	}

	twelveData, err := provider.NewTwelveDataClient(cfg)
	if err != nil {
		return err
	}

	identityClient, err := identityclient.New(cfg.IdentityGRPCAddr)
	if err != nil {
		return err
	}
	defer identityClient.Close()

	// Composizione delle dipendenze: repository -> service -> sync
	stockService := service.NewStockService(repository.NewStockRepository(db))
	priceService := service.NewStockPriceService(repository.NewStockPriceRepository(db))

	syncService, err := service.NewSyncService(service.SyncDeps{
		Symbols:  identityClient,
		Tracked:  repository.NewTrackedSymbolRepository(db),
		Catalog:  stockService,
		Prices:   priceService,
		Provider: twelveData,
	}, service.SyncConfig{})
	if err != nil {
		return err
	}

	// SIGTERM arriva quando il container viene fermato
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("marketdata sync started")
	syncService.Run(signalCtx) // bloccante: ritorna quando il context termina
	log.Println("marketdata stopped")
	return nil
}
