package http

import (
	"strconv"
	"strings"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/token"
	"github.com/gin-gonic/gin"
)

// RequireJWT è middleware Gin: verifica il Bearer token prima di chiamare l'handler
func RequireJWT(tokens *token.Manager) gin.HandlerFunc {
	return func(context *gin.Context) {
		header := context.GetHeader("Authorization")
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			context.AbortWithStatusJSON(401, gin.H{"error": "bearer token required"})
			return
		}

		claims, err := tokens.Parse(parts[1])
		if err != nil {
			context.AbortWithStatusJSON(401, gin.H{"error": "invalid or expired token"})
			return
		}
		userID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil || userID <= 0 {
			context.AbortWithStatusJSON(401, gin.H{"error": "invalid token subject"})
			return
		}
		// Set/Get appartengono al gin.Context e condividono dati tra middleware e handler
		context.Set("userID", userID)
		// Se la verifica riesce, c.Next() prosegue con l'handler della rotta
		context.Next()
	}
}
