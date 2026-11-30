package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/repository"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/security"
	"gorm.io/gorm"
)

var (
	ErrEmailInUse         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidInput       = errors.New("invalid registration data")
)

// userStore descrive solo le operazioni sui dati necessarie al service.
// L'interfaccia tiene le regole di business indipendenti dall'implementazione GORM.
type userStore interface {
	Create(context.Context, *models.User) error
	FindByEmail(context.Context, string) (*models.User, error)
	UpdateLastLogin(context.Context, int64, time.Time) error
}

// tokenIssuer permette al service di creare un token senza dipendere dai dettagli JWT.
type tokenIssuer interface {
	Generate(userID int64, email string) (string, error)
}

type AuthService struct {
	users  userStore
	tokens tokenIssuer
}

func NewAuthService(users userStore, tokens tokenIssuer) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

// Register normalizza e valida i dati, calcola l'hash e chiede al repository di salvarli.
func (s *AuthService) Register(ctx context.Context, email, password, fullName string) (*models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	if _, err := mail.ParseAddress(email); err != nil || fullName == "" || len(password) < 8 || len([]byte(password)) > 72 {
		return nil, ErrInvalidInput
	}

	// Bcrypt lavora al massimo sui primi 72 byte: il controllo sopra rifiuta input più lunghi.
	hash, err := security.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{Email: email, PasswordHash: hash, FullName: fullName}
	if err := s.users.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ErrEmailInUse
		}
		return nil, err
	}
	return user, nil
}

// Login usa lo stesso errore per email inesistente e password errata, senza rivelare quale fallisce.
func (s *AuthService) Login(ctx context.Context, email, password string) (*models.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", err
	}
	if !security.CheckPassword(password, user.PasswordHash) {
		return nil, "", ErrInvalidCredentials
	}

	if err := s.users.UpdateLastLogin(ctx, user.ID, time.Now().UTC()); err != nil {
		return nil, "", err
	}
	token, err := s.tokens.Generate(user.ID, user.Email)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}
