package http

import (
	"context"
	stdhttp "net/http"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/shared/token"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/database"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NewRouter crea l'engine Gin e registra tutte le rotte HTTP di Trading
// iniettiamo in ingresso i vari handler, utilizzeremo i middleware sia per generare il primo saldo
// sia per verificare l'utente tramite l'uso di un JWT
func NewRouter(db *gorm.DB, trading balanceEnsurer, balance *BalanceHandler, orders *OrderHandler, positions *PositionHandler, tokens *token.Manager) *gin.Engine {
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

	protected := router.Group("")
	protected.Use(token.RequireJWT(tokens), EnsureBalance(trading))

	protected.GET("/balance", balance.Get)

	protected.GET("/positions", positions.List)
	protected.GET("/positions/:symbol", positions.ListSymbol)

	protected.POST("/orders", orders.CreateOrder) // richiede l'header Idempotency-Key
	protected.GET("/orders", orders.List)
	protected.GET("/orders/period", orders.ListPeriod) // ?begin=YYYY-MM-DD&end=YYYY-MM-DD
	protected.GET("/orders/symbols/:symbol", orders.ListSymbol)
	protected.GET("/orders/symbols/:symbol/period", orders.ListSymbolAndPeriod) // ?begin=&end=

	return router
}
