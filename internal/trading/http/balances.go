package http

import (
	stdhttp "net/http"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// BalanceHandler gestisce i metodi che verranno chiamati dagli end-point per quel che riguarda il Balance
type BalanceHandler struct {
	service *service.TradingService
}

type balanceResponse struct {
	Balance   decimal.Decimal `json:"balance"`
	CreatedAt time.Time       `json:"created_at"`
}

func NewBalanceHandler(balanceService *service.TradingService) *BalanceHandler {
	return &BalanceHandler{service: balanceService}
}

// Get restituisce il balance dell'utente, l'userID è estratto dal JWT
func (handler *BalanceHandler) Get(context *gin.Context) {
	userID := context.GetInt64("userID")
	balance, err := handler.service.GetBalance(context.Request.Context(), userID)
	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could find the balance"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"balance": toBalanceResponse(balance)})
}

func toBalanceResponse(balance *models.Balance) balanceResponse {
	return balanceResponse{Balance: balance.Saldo, CreatedAt: balance.CreatedAt}
}
