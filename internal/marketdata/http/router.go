package http

import (
	"context"
	stdhttp "net/http"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/database"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/shared/token"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NewRouter crea l'engine Gin e registra tutte le rotte HTTP di MarketData
// iniettiamo in ingresso i vari handler, non abbiamo bisogno di middlerware
// in quanto le informazioni sono in sola lettura quindi non c'è bisogno di passare un JWT
func NewRouter(db *gorm.DB, stocks *StockHandler, stockPrices *StockPriceHandler, tokens *token.Manager) *gin.Engine {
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
	protected.Use(token.RequireJWT(tokens))
	protected.GET("/stocks", stocks.List)
	protected.GET("/stocks/:symbol", stocks.Get)
	protected.GET("/prices", stockPrices.ListDaily)
	protected.GET("/prices/latest", stockPrices.ListLast)
	protected.GET("/prices/period", stockPrices.ListPeriod)

	return router
}
