package marketdataclient

import (
	"context"
	"fmt"
	"time"

	marketdatav1 "github.com/MirkoMartinezB/DSBD_HW1/gen/marketdata/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// una chiamata a Marketdata non resta bloccata più di 2 secondi
const callTimeout = 2 * time.Second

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

// Close rilascia la connessione quando Marketdata si arresta.
func (c *Client) Close() error {
	return c.connection.Close()
}
