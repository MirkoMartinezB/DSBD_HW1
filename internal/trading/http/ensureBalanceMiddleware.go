package http

import (
	"context"
	stdhttp "net/http"

	"github.com/gin-gonic/gin"
)

type balanceEnsurer interface {
	EnsureBalance(ctx context.Context, userID int64) error
}

// EnsureBalance va registrato dopo RequireJWT, garantendo così che il saldo del bonus iniziale sia presente
func EnsureBalance(trading balanceEnsurer) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := trading.EnsureBalance(c.Request.Context(), c.GetInt64("userID")); err != nil {
			c.AbortWithStatusJSON(stdhttp.StatusInternalServerError, gin.H{"error": "cannot open balance"})
			return
		}
		c.Next()
	}
}
