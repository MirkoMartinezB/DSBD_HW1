package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/repository"
)

var (
	ErrInvalidSymbol      = errors.New("invalid symbol")
	ErrUnknownSymbol      = errors.New("unknown symbol")
	ErrCatalogUnavailable = errors.New("symbol catalog unavailable")
	symbolPattern         = regexp.MustCompile(`^[A-Z0-9][A-Z0-9.-]{0,15}$`)
)

// favoriteStore espone al service solo le operazioni di persistenza necessarie
// il servizio dipenderà quindi da questa interfaccia permettendo di garantire
// alta coesione e basso accoppiamento con il repo concreto in modo da facilitarne sostituzioni o modifiche
type favoriteStore interface {
	Add(context.Context, int64, string) error
	Remove(context.Context, int64, string) error
	List(context.Context, int64) ([]models.Favorite, error)
	ListPopularSymbols(ctx context.Context) ([]models.PopularSymbol, error)
}

type symbolValidator interface {
	ValidateSymbol(context.Context, string) (bool, error)
}
type FavoriteService struct {
	favorites favoriteStore
	catalog   symbolValidator
}

func NewFavoriteService(favorites favoriteStore, catalog symbolValidator) *FavoriteService {
	return &FavoriteService{favorites: favorites, catalog: catalog}
}

type PopularSymbol = models.PopularSymbol

// Add è un'operazione resa idempotente tramite l'uso dei vincoli del db,
// le operazioni Remove e List sono naturalmente idempotenti
func (s *FavoriteService) Add(ctx context.Context, userID int64, symbol string) error {
	symbol = normalizeSymbol(symbol)
	if !symbolPattern.MatchString(symbol) {
		return ErrInvalidSymbol
	}
	exists, err := s.catalog.ValidateSymbol(ctx, symbol)
	if err != nil {
		// Marketdata non risponde o il catalogo è ancora vuoto
		return fmt.Errorf("%w: %v", ErrCatalogUnavailable, err)
	}
	if !exists {
		return ErrUnknownSymbol
	}
	err = s.favorites.Add(ctx, userID, symbol)
	if errors.Is(err, repository.ErrDuplicate) {
		return nil // Operazioni ripetute sono safe
	}
	return err
}

func (s *FavoriteService) Remove(ctx context.Context, userID int64, symbol string) error {
	symbol = normalizeSymbol(symbol)
	if !symbolPattern.MatchString(symbol) {
		return ErrInvalidSymbol
	}
	return s.favorites.Remove(ctx, userID, symbol)
}

func (s *FavoriteService) List(ctx context.Context, userID int64) ([]models.Favorite, error) {
	return s.favorites.List(ctx, userID)
}

func (s *FavoriteService) ListPopularSymbols(ctx context.Context) ([]models.PopularSymbol, error) {
	return s.favorites.ListPopularSymbols(ctx)
}

func normalizeSymbol(symbol string) string {
	return strings.ToUpper(strings.TrimSpace(symbol))
}
