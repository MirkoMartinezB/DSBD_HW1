package marketdataclient

import (
	"context"
	"errors"
	"fmt"
	"time"

	marketdatav1 "github.com/MirkoMartinezB/DSBD_HW1/gen/marketdata/v1"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// callTimeout permette ad una chiamata a Marketdata
// di non restare bloccata per più di 2 secondi
const callTimeout = 2 * time.Second

var ErrPriceNotFound = errors.New("no price available")

// Client mantiene una connessione riutilizzabile verso Marketdata
type Client struct {
	connection *grpc.ClientConn
	api        marketdatav1.StockCatalogClient
}

// New crea il client gRPC. Non effettua ancora la chiamata:
// grpc.NewClient prepara la connessione, che verrà usata alla prima RPC
func New(target string) (*Client, error) {
	connection, err := grpc.NewClient(
		target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("create MarketData gRPC client: %w", err)
	}

	return &Client{
		connection: connection,
		api:        marketdatav1.NewStockCatalogClient(connection),
	}, nil
}

// ValidateSymbol chiede a MarketData la validità di un simbolo, così da non permettere agli utenti di aggiungere
// simboli non esistenti, tipicamente questo viene chiamato dal servizio prima di effettuare ADD di un favorite
func (c *Client) ValidateSymbol(ctx context.Context, symbol string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	response, err := c.api.ValidateSymbol(ctx, &marketdatav1.ValidateSymbolRequest{Symbol: symbol})

	if err != nil {
		return false, err
	}

	return response.Exists, nil
}

type LastPrice struct {
	Symbol string
	Close  decimal.Decimal
	At     time.Time
}

// GetLastPrice chiede a MarketData il prezzo riguardante l'ultima chiusura di un simbolo
func (c *Client) GetLastPrice(ctx context.Context, symbol string) (LastPrice, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	response, err := c.api.GetLastPrice(ctx, &marketdatav1.GetLastPriceRequest{Symbol: symbol})
	if status.Code(err) == codes.NotFound {
		return LastPrice{}, ErrPriceNotFound
	}
	if err != nil {
		return LastPrice{}, err
	}
	closePrice, err := decimal.NewFromString(response.GetClose())
	if err != nil {
		return LastPrice{}, fmt.Errorf("parse price: %w", err)
	}
	at, err := time.Parse(time.RFC3339, response.GetDatetime())
	if err != nil {
		return LastPrice{}, fmt.Errorf("parse price date: %w", err)
	}
	return LastPrice{Symbol: response.GetSymbol(), Close: closePrice, At: at}, nil
}

// Close rilascia la connessione quando Marketdata si arresta.
func (c *Client) Close() error {
	return c.connection.Close()
}
