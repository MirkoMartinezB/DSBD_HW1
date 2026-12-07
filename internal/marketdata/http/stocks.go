package http

import (
	stdhttp "net/http"
	"strings"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/service"
	"github.com/gin-gonic/gin"
)

// StockHandler gestisce gli endpoint HTTP delle stocks
type StockHandler struct {
	service *service.StockService
}

func NewStockHandler(stockService *service.StockService) *StockHandler {
	return &StockHandler{service: stockService}
}

// List restituisce tutti i simboli o con l'uso del query parameter 'name'
// dell'elemento di tutti i simboli che contengono quel nome
func (handler *StockHandler) List(context *gin.Context) {
	name := context.Query("name")
	var (
		stocks []models.Stock
		err    error
	)
	if strings.TrimSpace(name) != "" {
		stocks, err = handler.service.ListByName(context, name)
	} else {
		stocks, err = handler.service.List(context)
	}

	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not list stocks"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"stocks": stocks})
}

// Get restituisce la singola stock ricercata per simbolo
func (handler *StockHandler) Get(context *gin.Context) {
	symbol := context.Param("symbol")
	stock, err := handler.service.Get(context.Request.Context(), symbol)
	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could find the stock"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"stock": stock})
}
