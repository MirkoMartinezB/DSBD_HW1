package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // fuso di New York incorporato nel binario

	marketdatav1 "github.com/MirkoMartinezB/DSBD_HW1/gen/marketdata/v1"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/config"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/database"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/grpcserver"
	markethttp "github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/http"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/identityclient"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/provider"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/repository"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/service"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/shared/token"
	"google.golang.org/grpc"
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
	// caricamento delle configurazioni: API_Key, GrpcAddr, ...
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
			log.Printf("close marketdata database: %v", err)
		}
	}()
	// GORM crea le tabelle (e/o colonne) mancanti dai modelli
	if err := database.AutoMigrate(db); err != nil {
		return err
	}
	// configurazione del servizio esterno da chiamare per ottenere i dati
	twelveData, err := provider.NewTwelveDataClient(cfg)
	if err != nil {
		return err
	}
	// client che effettuerà le chiamate gRPC verso identity
	identityClient, err := identityclient.New(cfg.IdentityGRPCTarget)
	if err != nil {
		return err
	}
	defer identityClient.Close()

	// Qui si compongono le dipendenze: gli handler chiamano i service, che usano i repository.
	// questo permette di ottenere alta coesione tramite DI ma basso accoppiamento fra servizio e repository
	stockService := service.NewStockService(repository.NewStockRepository(db))
	priceService := service.NewStockPriceService(repository.NewStockPriceRepository(db))
	//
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

	// Marketdata utilizza JWT per verificare la validità dell'utente
	// come per Identity il tutto è orchestrato da un tokenManager
	tokenManager := token.NewManager(cfg.JWTKey, cfg.JWTIssuer, cfg.JWTAudience, 0)
	router := markethttp.NewRouter(
		db,
		markethttp.NewStockHandler(stockService),
		markethttp.NewStockPriceHandler(priceService),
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

	// Il listener apre la porta TCP su cui arriveranno le chiamate gRPC
	// viene creato prima di avviare HTTP: se non riusciamo ad aprire la porta,
	// il programma termina senza lasciare l'altro server attivo
	grpcListener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return fmt.Errorf("listen for gRPC on %s: %w", cfg.GRPCAddr, err)
	}
	defer grpcListener.Close()

	// grpc.NewServer crea l'infrastruttura del server gRPC
	grpcServer := grpc.NewServer()
	// Registra il servizio generato da Protobuf e la sua implementazione
	// L'implementazione delega le operazioni al StockService
	marketdatav1.RegisterStockCatalogServer(grpcServer, grpcserver.NewStockCatalogServer(stockService, priceService))

	// SIGTERM arriva quando il container viene fermato
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// HTTP e gRPC sono bloccanti: ognuno gira in una goroutine e segnala l'eventuale errore.
	// Il buffer da 2 evita che una goroutine resti bloccata sul canale
	serverErrors := make(chan error, 2)
	go func() {
		log.Printf("marketdata HTTP listening on %s", cfg.HTTPAddr)
		serverErrors <- httpServer.ListenAndServe()
	}()
	go func() {
		log.Printf("marketdata gRPC listening on %s", cfg.GRPCAddr)
		serverErrors <- grpcServer.Serve(grpcListener)
	}()

	// Il sync si ferma quando signalCtx termina
	syncDone := make(chan struct{})
	go func() {
		defer close(syncDone)
		syncService.Run(signalCtx)
	}()

	var runErr error
	select {
	case serveErr := <-serverErrors:
		if serveErr != nil &&
			!errors.Is(serveErr, http.ErrServerClosed) &&
			!errors.Is(serveErr, grpc.ErrServerStopped) {
			runErr = fmt.Errorf("marketdata server stopped unexpectedly: %w", serveErr)
		}
	case <-signalCtx.Done():
	}

	// Chiusura ordinata: prima si ferma il sync, poi i due server
	stop()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_ = httpServer.Shutdown(shutdownCtx)

	grpcStopped := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(grpcStopped)
	}()
	select {
	case <-grpcStopped:
	case <-shutdownCtx.Done():
		grpcServer.Stop()
	}

	<-syncDone
	return runErr
}
