package http

import (
	"errors"
	stdhttp "net/http"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// PositionHandler gestisce i metodi che verranno chiamati dagli end-point per quel che riguarda le Positions
type PositionHandler struct {
	service *service.TradingService
}

func NewPositionHandler(positionService *service.TradingService) *PositionHandler {
	return &PositionHandler{service: positionService}
}

type positionResponse struct {
	Symbol   string          `json:"symbol"`
	Quantity int64           `json:"quantity"`
	Price    decimal.Decimal `json:"price"`
	PriceAt  time.Time       `json:"price_at"`
	Value    decimal.Decimal `json:"value"`
}

func (handler *PositionHandler) List(context *gin.Context) {
	userID := context.GetInt64("userID")
	positions, err := handler.service.ListPositionsWithValue(context.Request.Context(), userID)
	if err != nil {
		positionError(context, err)
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"positions": toPositionResponses(positions)})
}

func (handler *PositionHandler) ListSymbol(context *gin.Context) {
	userID := context.GetInt64("userID")
	symbol := context.Param("symbol")
	position, err := handler.service.Get(context, userID, symbol)
	if err != nil {
		positionError(context, err)
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"position": toPositionResponse(*position)})
}

func positionError(context *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidSymbol):
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "invalid symbol"})
	case errors.Is(err, service.ErrPriceUnavailable):
		context.JSON(stdhttp.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrMarketdataUnavailable):
		context.JSON(stdhttp.StatusServiceUnavailable, gin.H{"error": "market data temporarily unavailable"})
	default:
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not load positions"})
	}
}

func toPositionResponse(position service.PositionValue) positionResponse {
	response := positionResponse{
		Symbol:   position.Symbol,
		Quantity: position.Quantity,
		Price:    position.Price,
		PriceAt:  position.PriceAt,
		Value:    position.Value,
	}
	return response
}

func toPositionResponses(positions []service.PositionValue) []positionResponse {
	response := make([]positionResponse, 0, len(positions))
	for _, position := range positions {
		response = append(response, toPositionResponse(position))
	}
	return response
}
