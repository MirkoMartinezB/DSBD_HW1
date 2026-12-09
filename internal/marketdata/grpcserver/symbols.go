package grpcserver

import (
	"context"
	"errors"
	"log"
	"time"

	marketdatav1 "github.com/MirkoMartinezB/DSBD_HW1/gen/marketdata/v1"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// stockReader contiene solo ciò che serve al server,
// L'implementazione si trova dentro service.StockService
type stockReader interface {
	Get(context.Context, string) (*models.Stock, error)
	Count(context.Context) (int64, error)
}
type priceReader interface {
	ListLast(context.Context, []string) ([]models.StockPrice, error)
}

type StockCatalogServer struct {
	marketdatav1.UnimplementedStockCatalogServer
	stocks stockReader
	prices priceReader
}

func NewStockCatalogServer(stocks stockReader, prices priceReader) *StockCatalogServer {
	return &StockCatalogServer{stocks: stocks, prices: prices}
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

func (s *StockCatalogServer) GetLastPrice(ctx context.Context, req *marketdatav1.GetLastPriceRequest) (*marketdatav1.GetLastPriceResponse, error) {
	prices, err := s.prices.ListLast(ctx, []string{req.GetSymbol()})
	switch {
	case errors.Is(err, service.ErrInvalidSymbol):
		return nil, status.Error(codes.InvalidArgument, "invalid symbol")
	case err != nil:
		log.Printf("get last price: %v", err)
		return nil, status.Error(codes.Internal, "could not get the price")
	case len(prices) == 0:
		return nil, status.Error(codes.NotFound, "no price available")
	}
	price := prices[0]
	return &marketdatav1.GetLastPriceResponse{
		Symbol:   price.Symbol,
		Close:    price.Close.String(),
		Datetime: price.Datetime.Format(time.RFC3339),
	}, nil
}
