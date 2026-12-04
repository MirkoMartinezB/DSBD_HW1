package identityclient

import (
	"context"
	"fmt"

	identityv1 "github.com/MirkoMartinezB/DSBD_HW1/gen/identity/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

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

// ListPopularSymbols chiede a Identity i simboli seguiti dagli utenti
// La richiesta è vuota: i dati arrivano nella risposta protobuf
func (c *Client) ListPopularSymbols(ctx context.Context) ([]*identityv1.PopularSymbol, error) {
	response, err := c.api.ListPopularFavoriteSymbols(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, fmt.Errorf("request popular symbols from Identity: %w", err)
	}

	return response.GetSymbols(), nil
}

// Close rilascia la connessione quando Marketdata si arresta.
func (c *Client) Close() error {
	return c.connection.Close()
}
