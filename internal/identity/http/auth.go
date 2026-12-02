package http

import (
	"errors"
	stdhttp "net/http"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/service"
	"github.com/gin-gonic/gin"
)

// AuthHandler traduce richieste/risposte HTTP e delega la logica al service
type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{service: authService}
}

// Indichiamo quindi la forma che le richieste devono avere per ottenere successo
// Come visto a lezione con gli schemas (BookingIn/BookingOut ed EventIn/EventOut)
type registerRequest struct {
	// json indica il nome del campo nel body; binding applica validazioni prima del service
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	FullName string `json:"full_name" binding:"required"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type userResponse struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

// Register è un handler Gin c'è il contesto HTTP di Gin con body, header, parametri e risposta
func (handler *AuthHandler) Register(context *gin.Context) {
	var req registerRequest
	err := context.ShouldBindJSON(&req)
	if err != nil {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// c.Request.Context() è il context standard Go, lo passiamo giù fino al database
	// per interrompere le query se il client chiude la richiesta o scade il timeout
	// quindi andiamo a mappare i codici http di risposta corretti in base a ciò che avviene
	user, err := handler.service.Register(context.Request.Context(), req.Email, req.Password, req.FullName)
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "invalid registration data"})
	case errors.Is(err, service.ErrEmailInUse):
		context.JSON(stdhttp.StatusConflict, gin.H{"error": "email already registered"})
	case err != nil:
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not create user"})
	default:
		context.JSON(stdhttp.StatusCreated, gin.H{"user": toUserResponse(user)})
	}
}

// Login valida le credenziali e restituisce il JWT creato dal service
// questo poi verrà utilizzato per validare le operazioni negli altri microservizi
func (handler *AuthHandler) Login(context *gin.Context) {
	var req loginRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(stdhttp.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	user, accessToken, err := handler.service.Login(context.Request.Context(), req.Email, req.Password)
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		context.JSON(stdhttp.StatusUnauthorized, gin.H{"error": "invalid email or password"})
	case err != nil:
		context.JSON(stdhttp.StatusInternalServerError, gin.H{"error": "could not authenticate user"})
	default:
		context.JSON(stdhttp.StatusOK, gin.H{
			"user":         toUserResponse(user),
			"access_token": accessToken,
			"token_type":   "Bearer",
		})
	}
}

// toUserResponse viene utilizzata per generare la risposta nel formato corretto
func toUserResponse(user *models.User) userResponse {
	return userResponse{ID: user.ID, Email: user.Email, FullName: user.FullName}
}
