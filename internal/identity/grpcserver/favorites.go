package grpcserver

import (
	"context"
	"log"

	identityv1 "github.com/MirkoMartinezB/DSBD_HW1/gen/identity/v1"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// favoriteReader viene utilizzato per ottenere il basso accoppiamento
// fra l'interfaccia e implementazione
type favoriteReader interface {
	ListPopularSymbols(context.Context) ([]service.PopularSymbol, error)
}

type FavoriteSymbolsServer struct {
	identityv1.UnimplementedFavoriteSymbolsServer
	favorites favoriteReader
}

func NewFavoriteSymbolsServer(favorites favoriteReader) *FavoriteSymbolsServer {
	return &FavoriteSymbolsServer{favorites: favorites}
}

// La richiesta è senza parametri per cui bisogna utilizzare _ per evitare errori
// la signature del metodo è strettamente legato a quello automaticamente generato da protobuffer
func (s *FavoriteSymbolsServer) ListPopularFavoriteSymbols(ctx context.Context, _ *emptypb.Empty) (*identityv1.ListPopularFavoriteSymbolsResponse, error) {
	// il server FavoriteSymbolsServer delega il servizio il recupero dei simboli
	symbols, err := s.favorites.ListPopularSymbols(ctx)
	if err != nil {
		log.Printf("list popular favorite symbols: %v", err)
		return nil, status.Error(codes.Internal, "could not list popular symbols")
	}
	// Response che verrà utilizzata in protobuffer
	response := &identityv1.ListPopularFavoriteSymbolsResponse{
		Symbols: make([]*identityv1.PopularSymbol,
			0,
			len(symbols)),
	}
	// creazione dei messaggi seguendo la modalità proto
	for _, symbol := range symbols {
		response.Symbols = append(response.Symbols, &identityv1.PopularSymbol{
			Symbol:        symbol.Symbol,
			FavoriteCount: symbol.FavoriteCount,
		})
	}

	return response, nil
}
