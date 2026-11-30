package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/config"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/database"
	identityhttp "github.com/MirkoMartinezB/DSBD_HW1/internal/identity/http"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/repository"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/service"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/token"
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

	// Qui si compongono le dipendenze: gli handler chiamano i service, che usano i repository.
	// Questo permette di ottenere alta coesione tramite DI ma basso accoppiamento fra servizio e repository
	userRepository := repository.NewUserRepository(db)
	favoriteRepository := repository.NewFavoriteRepository(db)
	// Le richieste vengono protette tramite un JWT che viene rilasciato durante il login
	// tutto questo viene orchstrato da un token manager
	tokenManager := token.NewManager(cfg.JWTKey, cfg.JWTIssuer, cfg.JWTAudience, cfg.JWTTTL)
	authService := service.NewAuthService(userRepository, tokenManager)
	favoriteService := service.NewFavoriteService(favoriteRepository)

	router := identityhttp.NewRouter(
		db,
		identityhttp.NewAuthHandler(authService),
		identityhttp.NewFavoriteHandler(favoriteService),
		tokenManager,
	)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// ListenAndServe è bloccante, quindi gira in una goroutine mentre attendiamo lo stop
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("identity listening on %s", cfg.HTTPAddr)
		serverErr <- server.ListenAndServe()
	}()

	// Container e sistema operativo chiedono lo stop tramite SIGTERM o Ctrl+C
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-signalCtx.Done():
		// Lo shutdown graduale dà alle richieste in corso fino a 10 secondi per terminare
		// questo permette di implementare il graceful shutdown visto a lezione
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
	}

	return nil
}
