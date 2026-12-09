package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/shared/marketdataclient"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/shared/token"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/config"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/database"
	tradinghttp "github.com/MirkoMartinezB/DSBD_HW1/internal/trading/http"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/repository"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/service"
)

// main è il punto di ingresso del progetto, run restituisce gli errori
// al chiamante, così il processo termina con un messaggio chiaro in caso di errore
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run collega i componenti dell'applicazione e gestisce l'avvio e lo stop del server
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Il timeout evita che l'avvio resti bloccato troppo a lungo se PostgreSQL non risponde
	openCtx, cancelOpen := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := database.Open(openCtx, cfg.DatabaseDSN)
	cancelOpen()
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("close trading database: %v", err)
		}
	}()

	// GORM crea le tabelle mancanti dai modelli, poi si caricano le causali (FK degli ordini)
	if err := database.AutoMigrate(db); err != nil {
		return err
	}
	if err := database.SeedCausali(db); err != nil {
		return err
	}

	// client gRPC verso Marketdata: valida i simboli e fornisce l'ultimo prezzo
	marketdataClient, err := marketdataclient.New(cfg.MarketDataGRPCTarget)
	if err != nil {
		return err
	}
	defer marketdataClient.Close()

	// Dipendenze: handler -> service -> repository. Il Store apre le transazioni
	// che coinvolgono saldo, posizioni e ordini
	atomicRunner := repository.NewStore(db)
	balanceRepository := repository.NewBalanceRepository(db)
	positionRepository := repository.NewPositionRepository(db)
	orderRepository := repository.NewOrderRepository(db)
	tradingService := service.NewTradingService(
		atomicRunner,
		balanceRepository,
		positionRepository,
		orderRepository,
		marketdataClient,
	)

	// Trading non emette token, li verifica soltanto: il TTL non viene usato
	tokenManager := token.NewManager(cfg.JWTKey, cfg.JWTIssuer, cfg.JWTAudience, 0)

	router := tradinghttp.NewRouter(
		db,
		tradingService,
		tradinghttp.NewBalanceHandler(tradingService),
		tradinghttp.NewOrderHandler(tradingService),
		tradinghttp.NewPositionHandler(tradingService),
		tokenManager,
	)

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// SIGTERM arriva quando il container viene fermato
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ListenAndServe è bloccante: gira in una goroutine e segnala l'eventuale errore
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("trading HTTP listening on %s", cfg.HTTPAddr)
		serverErrors <- httpServer.ListenAndServe()
	}()

	select {
	case serveErr := <-serverErrors:
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			return fmt.Errorf("trading server stopped unexpectedly: %w", serveErr)
		}
	case <-signalCtx.Done():
		// Diamo fino a 10 secondi alle richieste già iniziate per terminare
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
	}
	return nil
}
