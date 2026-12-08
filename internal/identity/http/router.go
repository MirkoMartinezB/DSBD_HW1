package http

import (
	"context"
	stdhttp "net/http"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/database"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/shared/token"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NewRouter crea l'engine Gin e registra tutte le rotte HTTP di Identity
// iniettiamo in ingresso i vari handler
func NewRouter(db *gorm.DB, auth *AuthHandler, favorites *FavoriteHandler, tokens *token.Manager) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// healthz verifica che il processo HTTP risponda; readyz controlla anche PostgreSQL.
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(stdhttp.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/readyz", func(c *gin.Context) {
		// Il timeout limita il ping; ctx è context.Context standard, c è gin.Context.
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := database.Ping(ctx, db); err != nil {
			c.JSON(stdhttp.StatusServiceUnavailable, gin.H{"status": "not_ready"})
			return
		}
		c.JSON(stdhttp.StatusOK, gin.H{"status": "ready"})
	})

	// Questi end-point non richiedono alcun tipo di autenticazioni per essere utilizzati
	router.POST("/auth/register", auth.Register)
	router.POST("/auth/login", auth.Login)

	// In questo contesto solo favorites richiede autenticazione tramite JWT
	protected := router.Group("")
	protected.Use(token.RequireJWT(tokens))
	protected.GET("/favorites", favorites.List)
	protected.POST("/favorites", favorites.Add)
	protected.DELETE("/favorites/:symbol", favorites.Remove)

	return router
}
