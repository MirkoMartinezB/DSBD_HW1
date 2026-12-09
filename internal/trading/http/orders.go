package http

import (
	"errors"
	stdhttp "net/http"
	"strings"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

const (
	dateLayout = "2006-01-02"
)

// OrderHandler gestisce i metodi che verranno chiamati dagli end-point per quel che riguarda gli Orders
type OrderHandler struct {
	service *service.TradingService
}

func NewOrderHandler(orderService *service.TradingService) *OrderHandler {
	return &OrderHandler{service: orderService}
}

type placeOrderRequest struct {
	Symbol   string `json:"symbol"   binding:"required"`
	Side     string `json:"side"     binding:"required"`
	Quantity int64  `json:"quantity" binding:"required,gt=0"`
}
type orderResponse struct {
	ID             int64           `json:"id"`
	IdempotencyKey string          `json:"idempotency_key"`
	Symbol         string          `json:"symbol"`
	Side           string          `json:"side"`
	Quantity       int64           `json:"quantity"`
	Price          decimal.Decimal `json:"price"`
	Total          decimal.Decimal `json:"total"`
	CreatedAt      time.Time       `json:"created_at"`
}

func (handler *OrderHandler) CreateOrder(context *gin.Context) {
	userID := context.GetInt64("userID")
	var req placeOrderRequest
	err := context.ShouldBindJSON(&req)
	if err != nil {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "symbol, side and positive quantity must be provided"})
		return
	}
	key := strings.TrimSpace(context.GetHeader("Idempotency-Key"))
	if key == "" {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "Idempotency-Key header is required"})
		return
	}
	orderRequest := service.PlaceOrderRequest{
		UserID:         userID,
		IdempotencyKey: key,
		Side:           req.Side,
		Symbol:         req.Symbol,
		Quantity:       req.Quantity,
	}
	// PlaceOrder restituisce l'ordine, mentre il campo replayed verifica se è un ordine ripetuto
	order, replayed, err := handler.service.PlaceOrder(context.Request.Context(), orderRequest)
	createOrderErrors(context, order, replayed, err)
}

// createOrderErrors gestisce i possibili errori che possono essere restituiti a seguito
// delle chiamate dal servizio fino al modello (Handler --> Servizio --> Repository --> Model)
func createOrderErrors(context *gin.Context, order models.Order, replayed bool, err error) {
	switch {
	case err == nil && replayed:
		context.JSON(stdhttp.StatusOK, gin.H{"order": toOrderResponse(order), "replayed": true})
	case err == nil:
		context.JSON(stdhttp.StatusCreated, gin.H{"order": toOrderResponse(order)})
	case errors.Is(err, service.ErrInvalidSymbol),
		errors.Is(err, service.ErrInvalidSide),
		errors.Is(err, service.ErrInvalidQuantity),
		errors.Is(err, service.ErrInvalidIdempotencyKey):
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrUnknownSymbol):
		context.JSON(stdhttp.StatusNotFound, gin.H{"error": "unknown symbol"})
	case errors.Is(err, service.ErrIdempotencyConflict):
		context.JSON(stdhttp.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrInsufficientFunds),
		errors.Is(err, service.ErrInsufficientQuantity),
		errors.Is(err, service.ErrPriceUnavailable):
		context.JSON(stdhttp.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrMarketdataUnavailable):
		context.JSON(stdhttp.StatusServiceUnavailable, gin.H{"error": "market data temporarily unavailable"})
	default:
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not place order"})
	}
}

// List restituisce TUTTI gli ordini dell'utente, l'userID è estratto dal JWT
func (handler *OrderHandler) List(context *gin.Context) {
	userID := context.GetInt64("userID")
	orders, err := handler.service.List(context.Request.Context(), userID)
	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could find the orders"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"orders": toOrderResponses(orders)})
}

func (handler *OrderHandler) ListPeriod(context *gin.Context) {
	userID := context.GetInt64("userID")
	begin, end, err := handler.checkPeriod(context)
	if err != nil {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	orders, err := handler.service.ListPeriod(context.Request.Context(), userID, begin, end)
	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could find the orders"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"orders": toOrderResponses(orders)})
}

func (handler *OrderHandler) ListSymbolAndPeriod(context *gin.Context) {
	userID := context.GetInt64("userID")
	symbol := context.Param("symbol")
	if strings.TrimSpace(symbol) == "" {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "symbol must be specified"})
		return
	}
	begin, end, err := handler.checkPeriod(context)
	if err != nil {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	orders, err := handler.service.ListSymbolAndPeriod(context.Request.Context(), userID, symbol, begin, end)
	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could find the orders"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"orders": toOrderResponses(orders)})
}

func (handler *OrderHandler) ListSymbol(context *gin.Context) {
	userID := context.GetInt64("userID")
	symbol := context.Param("symbol")
	if strings.TrimSpace(symbol) == "" {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "symbol must be specified"})
		return
	}
	orders, err := handler.service.ListSymbol(context.Request.Context(), userID, symbol)
	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could find the orders"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"orders": toOrderResponses(orders)})
}

func toOrderResponse(order models.Order) orderResponse {
	return orderResponse{
		ID:             order.ID,
		IdempotencyKey: order.IdempotencyKey,
		Symbol:         order.Symbol,
		Side:           sideName(order.CausaleID),
		Quantity:       order.Quantity,
		Price:          order.Price,
		Total:          order.Total,
		CreatedAt:      order.CreatedAt,
	}
}

func toOrderResponses(orders []models.Order) []orderResponse {
	out := make([]orderResponse, 0, len(orders))
	for _, order := range orders {
		out = append(out, toOrderResponse(order))
	}
	return out
}

func sideName(causaleID int64) string {
	switch causaleID {
	case models.CausaleBuy:
		return "BUY"
	case models.CausaleSell:
		return "SELL"
	case models.CausaleSigningBonus:
		return "SIGNING_BONUS"
	case models.CausaleRettificaBuy:
		return "RETTIFICA_BUY"
	case models.CausaleRettificaSell:
		return "RETTIFICA_SELL"
	default:
		return "UNKNOWN"
	}
}

// checkPeriod funzione di utility per validare il periodo quando presente
func (handler *OrderHandler) checkPeriod(context *gin.Context) (time.Time, time.Time, error) {
	begin, err := time.Parse(dateLayout, context.Query("begin"))
	if err != nil {
		//context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "begin date must be YYYY-MM-DD"})
		return time.Time{}, time.Time{}, errors.New("begin date must be YYYY-MM-DD")
	}
	end, err := time.Parse(dateLayout, context.Query("end"))
	if err != nil {
		//context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "end date must be YYYY-MM-DD"})
		return time.Time{}, time.Time{}, errors.New("end date must be YYYY-MM-DD")
	}
	if end.Before(begin) {
		//context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "end date must be after before date"})
		return time.Time{}, time.Time{}, errors.New("end date must be after before date")
	}
	return begin, end, nil
}
