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

	identityv1 "github.com/MirkoMartinezB/DSBD_HW1/gen/identity/v1"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/config"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/database"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/grpcserver"
	identityhttp "github.com/MirkoMartinezB/DSBD_HW1/internal/identity/http"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/marketdataclient"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/repository"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/service"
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
			log.Printf("close identity database: %v", err)
		}
	}()

	// GORM crea le tabelle mancanti dai modelli.
	if err := database.AutoMigrate(db); err != nil {
		return err
	}

	// client che effettuerà le chiamate gRPC verso marketdata
	marketdataClient, err := marketdataclient.New(cfg.GRPCAddrMarketData)
	if err != nil {
		return err
	}
	defer marketdataClient.Close()

	// Qui si compongono le dipendenze: gli handler chiamano i service, che usano i repository.
	// questo permette di ottenere alta coesione tramite DI ma basso accoppiamento fra servizio e repository
	userRepository := repository.NewUserRepository(db)
	favoriteRepository := repository.NewFavoriteRepository(db)
	// Le richieste vengono protette tramite un JWT che viene rilasciato durante il login
	// tutto questo viene orchstrato da un token manager
	tokenManager := token.NewManager(cfg.JWTKey, cfg.JWTIssuer, cfg.JWTAudience, cfg.JWTTTL)
	authService := service.NewAuthService(userRepository, tokenManager)
	favoriteService := service.NewFavoriteService(favoriteRepository, marketdataClient)

	router := identityhttp.NewRouter(
		db,
		identityhttp.NewAuthHandler(authService),
		identityhttp.NewFavoriteHandler(favoriteService),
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
	// viene creaato prima di avviare HTTP: se non riusciamo ad aprire la porta,
	// il programma termina senza lasciare l'altro server attivo
	grpcListener, err := net.Listen("tcp", cfg.GRPCAddrIdentity)
	if err != nil {
		return fmt.Errorf("listen for gRPC on %s: %w", cfg.GRPCAddrIdentity, err)
	}
	defer grpcListener.Close()

	// grpc.NewServer crea l'infrastruttura del server gRPC
	grpcServer := grpc.NewServer()

	// Registra il servizio generato da Protobuf e la sua implementazione
	// L'implementazione delega le operazioni al FavoriteService
	identityv1.RegisterFavoriteSymbolsServer(
		grpcServer,
		grpcserver.NewFavoriteSymbolsServer(favoriteService),
	)

	// Il sistema operativo invia SIGTERM quando il container viene fermato
	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Entrambi i metodi Serve sono bloccanti, quindi ciascun server viene
	// avviato in una goroutine. Il buffer da 2 permette a entrambi di inviare
	// un eventuale errore senza restare bloccati sul canale
	serverErrors := make(chan error, 2)
	go func() {
		log.Printf("identity HTTP listening on %s", cfg.HTTPAddr)
		serverErrors <- httpServer.ListenAndServe()
	}()

	go func() {
		log.Printf("identity gRPC listening on %s", cfg.GRPCAddrIdentity)
		serverErrors <- grpcServer.Serve(grpcListener)
	}()

	select {
	case serveErr := <-serverErrors:
		// Se uno dei server termina, fermiamo anche l'altro
		grpcServer.Stop()

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		// Shutdown HTTP attende la fine delle richieste HTTP in corso
		_ = httpServer.Shutdown(shutdownCtx)

		// Questi errori indicano che il server è stato chiuso normalmente
		if serveErr != nil &&
			!errors.Is(serveErr, http.ErrServerClosed) &&
			!errors.Is(serveErr, grpc.ErrServerStopped) {
			return fmt.Errorf("identity server stopped unexpectedly: %w", serveErr)
		}

	case <-signalCtx.Done():
		// Diamo fino a 10 secondi alle richieste HTTP già iniziate per terminare
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			grpcServer.Stop()
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}

		// GracefulStop aspetta che le RPC già in corso terminino
		// Se superano il timeout, Stop interrompe il server gRPC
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
	}

	return nil
}
