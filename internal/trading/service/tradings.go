package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/shared/marketdataclient"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/repository"
)

// Errori che il service restituisce all'handler. Quelli del repository si riesportano con lo stesso
// valore, così l'handler importa solo il service e errors.Is continua a funzionare.
var (
	ErrInvalidSymbol         = errors.New("invalid symbol")
	ErrInvalidSide           = errors.New("side must be BUY or SELL")
	ErrInvalidQuantity       = errors.New("quantity must be a positive integer")
	ErrInvalidIdempotencyKey = errors.New("invalid idempotency key")
	ErrUnknownSymbol         = errors.New("unknown symbol")
	ErrPriceUnavailable      = errors.New("no price available for this symbol")
	ErrMarketdataUnavailable = errors.New("marketdata unavailable")

	ErrNoBalance            = repository.ErrNoBalance
	ErrInsufficientFunds    = repository.ErrInsufficientFunds
	ErrInsufficientQuantity = repository.ErrInsufficientQuantity
	ErrIdempotencyConflict  = errors.New("idempotency key reused with a different order")

	symbolPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9.-]{0,15}$`)
)

// Interfacce dichiarate dal consumer: il service chiede solo ciò che usa

// atomicRunner apre una transazione e consegna i repository legati a essa (repository.Store)
type atomicRunner interface {
	Transaction(ctx context.Context, atomicOperation func(*repository.Tx) error) error
}

type balanceReader interface {
	Get(ctx context.Context, userID int64) (*models.Balance, error)
}

type positionReader interface {
	List(ctx context.Context, userID int64) ([]models.Position, error)
	Get(ctx context.Context, userID int64, symbol string) (*models.Position, error)
}

type orderReader interface {
	List(ctx context.Context, userID int64) ([]models.Order, error)
	ListPeriod(ctx context.Context, userID int64, begin, end time.Time) ([]models.Order, error)
	ListSymbol(ctx context.Context, userID int64, symbol string) ([]models.Order, error)
	ListSymbolAndPeriod(ctx context.Context, userID int64, symbol string, begin, end time.Time) ([]models.Order, error)
}

// marketdata è il client gRPC verso Marketdata (shared/marketdataclient)
type marketdata interface {
	ValidateSymbol(ctx context.Context, symbol string) (bool, error)
	GetLastPrice(ctx context.Context, symbol string) (marketdataclient.LastPrice, error)
}

// TradingService coordina saldo, ordini e posizioni. I metodi sono divisi per modello
// in balance.go, order.go e position.go.
type TradingService struct {
	store     atomicRunner  // scritture atomiche su più tabelle
	balances  balanceReader // letture fuori transazione
	positions positionReader
	orders    orderReader
	market    marketdata
}

func NewTradingService(store atomicRunner, balances balanceReader, positions positionReader, orders orderReader, market marketdata) *TradingService {
	return &TradingService{
		store:     store,
		balances:  balances,
		positions: positions,
		orders:    orders,
		market:    market,
	}
}

func normalizeSymbol(symbol string) string {
	return strings.ToUpper(strings.TrimSpace(symbol))
}
