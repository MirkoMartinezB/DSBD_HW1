package http

import (
	"fmt"
	stdhttp "net/http"
	"strings"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/service"
	"github.com/gin-gonic/gin"
)

const (
	maxSymbols = 50
	dateLayout = "2006-01-02"
)

// StockPriceHandler gestisce i metodi che verranno utilizzati come risposta alle chiamate HTTP delle stock prices
type StockPriceHandler struct {
	service *service.StockPriceService
}

func NewStockPriceHandler(stockPriceService *service.StockPriceService) *StockPriceHandler {
	return &StockPriceHandler{service: stockPriceService}
}

// ListDaily restituisce i prezzi di una lista di simboli per un determinato giorno
func (handler *StockPriceHandler) ListDaily(context *gin.Context) {
	symbols := handler.ParseSymbols(context)
	if len(symbols) == 0 {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "symbols is required"})
		return
	}
	if len(symbols) > maxSymbols {
		context.JSON(stdhttp.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("symbols max size %d)", maxSymbols),
		})
		return
	}
	date, err := time.Parse(dateLayout, context.Query("date"))
	if err != nil {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "date must be YYYY-MM-DD"})
		return
	}
	stockPrices, err := handler.service.ListDaily(context.Request.Context(), symbols, date)
	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not list stock prices"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"prices": stockPrices})
}

// ListLast restituisce i prezzi più recenti per una lista di simboli
func (handler *StockPriceHandler) ListLast(context *gin.Context) {
	symbols := handler.ParseSymbols(context)
	if len(symbols) == 0 {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "symbols is required"})
		return
	}
	if len(symbols) > maxSymbols {
		context.JSON(stdhttp.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("symbols max size %d)", maxSymbols),
		})
		return
	}

	stockPrices, err := handler.service.ListLast(context.Request.Context(), symbols)
	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not list stock prices"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"prices": stockPrices})
}

// ListPeriod restituisce i prezzi di una lista di simboli per un determinato periodo
func (handler *StockPriceHandler) ListPeriod(context *gin.Context) {
	symbols := handler.ParseSymbols(context)
	if len(symbols) == 0 {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "symbols is required"})
		return
	}
	if len(symbols) > maxSymbols {
		context.JSON(stdhttp.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("symbols max size %d)", maxSymbols),
		})
		return
	}
	begin, err := time.Parse(dateLayout, context.Query("begin"))
	if err != nil {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "begin date must be YYYY-MM-DD"})
		return
	}
	end, err := time.Parse(dateLayout, context.Query("end"))
	if err != nil {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "end date must be YYYY-MM-DD"})
		return
	}
	if end.Before(begin) {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "end date must be after before date"})
		return
	}
	stockPrices, err := handler.service.ListPeriod(context.Request.Context(), symbols, begin, end)
	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not list stock prices"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"prices": stockPrices})
}

// ParseSymbols permette di estrapolare i simboli dal query parameter sia se essi
// siano passati con la forma symbols=AAPL,MSFT che con la forma symbols=AAPL&symbols=MSFT
func (handler *StockPriceHandler) ParseSymbols(context *gin.Context) []string {
	var out []string
	for _, raw := range context.QueryArray("symbols") {
		for _, part := range strings.Split(raw, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}
	return out

}
