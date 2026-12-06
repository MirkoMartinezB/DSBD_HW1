package identityclient

import (
	"context"
	"fmt"
	"time"

	identityv1 "github.com/MirkoMartinezB/DSBD_HW1/gen/identity/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

// Ogni chiamata ha al massimo 3 secondi: un Identity bloccato non ferma il ciclo di sync.
const callTimeout = 3 * time.Second

// Client mantiene una connessione riutilizzabile verso Identity.
type Client struct {
	connection *grpc.ClientConn
	api        identityv1.FavoriteSymbolsClient
}

// New crea il client gRPC. Non effettua ancora la chiamata:
// grpc.NewClient prepara la connessione, che verrà usata alla prima RPC
func New(target string) (*Client, error) {
	connection, err := grpc.NewClient(
		target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("create Identity gRPC client: %w", err)
	}

	return &Client{
		connection: connection,
		api:        identityv1.NewFavoriteSymbolsClient(connection),
	}, nil
}

// ListPopularSymbols chiede a Identity i simboli seguiti dagli utenti e li restituisce
// come []string. Non c'è retry: il sync richiama questa funzione ogni 15 secondi.
func (c *Client) ListPopularSymbols(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	response, err := c.api.ListPopularFavoriteSymbols(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, fmt.Errorf("request popular symbols from Identity: %w", err)
	}

	symbols := make([]string, 0, len(response.GetSymbols()))
	for _, item := range response.GetSymbols() {
		symbols = append(symbols, item.GetSymbol())
	}
	return symbols, nil
}

// Close rilascia la connessione quando Marketdata si arresta.
func (c *Client) Close() error {
	return c.connection.Close()
}
