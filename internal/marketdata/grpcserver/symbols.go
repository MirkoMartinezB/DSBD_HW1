package grpcserver

import (
	"context"
	"errors"
	"log"

	marketdatav1 "github.com/MirkoMartinezB/DSBD_HW1/gen/marketdata/v1"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// stockReader contiene solo ciò che serve al server: lo implementa *service.StockService
type stockReader interface {
	Get(context.Context, string) (*models.Stock, error)
	Count(context.Context) (int64, error)
}

type StockCatalogServer struct {
	marketdatav1.UnimplementedStockCatalogServer
	stocks stockReader
}

func NewStockCatalogServer(stocks stockReader) *StockCatalogServer {
	return &StockCatalogServer{stocks: stocks}
}

// ValidateSymbol risponde se il simbolo esiste nel catalogo (stocks)
// Un simbolo sconosciuto non è un errore: è la risposta Exists=false.
// Gli errori gRPC sono riservati ai casi in cui non si può rispondere
func (s *StockCatalogServer) ValidateSymbol(ctx context.Context, req *marketdatav1.ValidateSymbolRequest) (*marketdatav1.ValidateSymbolResponse, error) {
	total, err := s.stocks.Count(ctx)
	if err != nil {
		log.Printf("count stocks: %v", err)
		return nil, status.Error(codes.Internal, "could not validate the symbol")
	}
	if total == 0 {
		// Catalogo ancora vuoto: non si può dire se il simbolo esiste
		return nil, status.Error(codes.Unavailable, "catalog not ready")
	}

	_, err = s.stocks.Get(ctx, req.GetSymbol())
	switch {
	case err == nil:
		return &marketdatav1.ValidateSymbolResponse{Exists: true}, nil
	case errors.Is(err, service.ErrInvalidSymbol), errors.Is(err, service.ErrStockNotFound):
		return &marketdatav1.ValidateSymbolResponse{Exists: false}, nil
	default:
		log.Printf("get stock: %v", err)
		return nil, status.Error(codes.Internal, "could not validate the symbol")
	}
}
