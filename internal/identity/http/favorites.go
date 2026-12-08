package http

import (
	"errors"
	stdhttp "net/http"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/service"
	"github.com/gin-gonic/gin"
)

// FavoriteHandler gestisce gli endpoint HTTP dei favorites
// l'ID utente arriva dal middleware JWT garantendo così maggiore sicurezza
// ed evitando che un utente terzo possa fare operazioni malevoli al posto di quell'utente
type FavoriteHandler struct {
	service *service.FavoriteService
}

func NewFavoriteHandler(favoriteService *service.FavoriteService) *FavoriteHandler {
	return &FavoriteHandler{service: favoriteService}
}

// addFavoriteRequest deescrive il json atteso nella richiesta (vedi BookingIn/BookingOut)
type addFavoriteRequest struct {
	Symbol string `json:"symbol" binding:"required"`
}

// Add legge il simbolo dal JSON e non accetta user_id dal client per ragioni di sicurezza
func (handler *FavoriteHandler) Add(context *gin.Context) {
	var req addFavoriteRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}
	userID := context.GetInt64("userID")
	err := handler.service.Add(context.Request.Context(), userID, req.Symbol)
	switch {
	case err == nil:
		context.Status(stdhttp.StatusNoContent)
	case errors.Is(err, service.ErrInvalidSymbol):
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "invalid symbol"})
	case errors.Is(err, service.ErrUnknownSymbol):
		context.JSON(stdhttp.StatusNotFound, gin.H{"error": "unknown symbol"})
	case errors.Is(err, service.ErrCatalogUnavailable):
		context.JSON(stdhttp.StatusServiceUnavailable, gin.H{"error": "symbol catalog temporarily unavailable"})
	default:
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not add favorite"})
	}
}

// Remove usa l'ID autenticato e il simbolo presente
func (handler *FavoriteHandler) Remove(context *gin.Context) {
	err := handler.service.Remove(context.Request.Context(),
		context.GetInt64("userID"),
		context.Param("symbol"))
	if err != nil {
		if errors.Is(err, service.ErrInvalidSymbol) {
			context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "invalid symbol"})
			return
		}
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not remove favorite"})
		return
	}
	context.Status(stdhttp.StatusNoContent)
}

// List restituisce tutti i simboli dell'utente autenticato
func (handler *FavoriteHandler) List(context *gin.Context) {
	favorites, err := handler.service.List(context.Request.Context(), context.GetInt64("userID"))
	if err != nil {
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not list favorites"})
		return
	}
	context.JSON(stdhttp.StatusOK, gin.H{"favorites": favorites})
}
