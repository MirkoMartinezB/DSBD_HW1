package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/shared/marketdataclient"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/models"
	"github.com/MirkoMartinezB/DSBD_HW1/internal/trading/repository"
	"github.com/shopspring/decimal"
)

type PositionValue struct {
	Symbol   string
	Quantity int64
	Price    decimal.Decimal
	PriceAt  time.Time
	Value    decimal.Decimal
}

// ListPositionsWithValue restituisce la situazione delle posizioni possedute dall'utente
// con gli ultimi prezzi utili presenti in marketdata, la chiamata avviene tramite gRPC
// in caso di fallimento viene restituito l'errore adeguato
func (s *TradingService) ListPositionsWithValue(ctx context.Context, userID int64) ([]PositionValue, error) {
	positions, err := s.positions.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	positionValues := make([]PositionValue, 0, len(positions))
	for _, position := range positions {
		symbol := position.Symbol
		last, err := s.lastPrice(ctx, symbol)
		if err != nil {
			return nil, err
		}

		positionValues = append(positionValues, PositionValue{
			Symbol:   symbol,
			Quantity: position.Quantity,
			Price:    last.Close,
			PriceAt:  last.At,
			Value:    last.Close.Mul(decimal.NewFromInt(position.Quantity)).Round(4),
		})
	}
	return positionValues, nil
}

// Get restituisce la situazione della posizione riguardante un simbolo posseduto dall'utente
// gli ultimi prezzi vengono caricati tramite la chiamata gRPC
// in caso di fallimento viene restituito l'errore adeguato
func (s *TradingService) Get(ctx context.Context, userID int64, symbol string) (*PositionValue, error) {
	position, err := s.positions.Get(ctx, userID, symbol)
	if errors.Is(err, repository.ErrSymbolNotFound) {
		position = &models.Position{UserID: userID, Symbol: symbol} // Non possiede il simbolo
	} else if err != nil {
		return nil, err
	}
	last, err := s.lastPrice(ctx, symbol)
	if err != nil {
		return nil, err
	}
	positionValue := PositionValue{
		Symbol:   symbol,
		Quantity: position.Quantity,
		Price:    last.Close,
		PriceAt:  last.At,
		Value:    last.Close.Mul(decimal.NewFromInt(position.Quantity)).Round(4),
	}

	return &positionValue, nil
}

// lastPrice traduce gli errori del client in errori del service
func (s *TradingService) lastPrice(ctx context.Context, symbol string) (marketdataclient.LastPrice, error) {
	last, err := s.market.GetLastPrice(ctx, symbol)
	if errors.Is(err, marketdataclient.ErrPriceNotFound) {
		return marketdataclient.LastPrice{}, ErrPriceUnavailable
	}
	if err != nil {
		return marketdataclient.LastPrice{}, fmt.Errorf("%w: %v", ErrMarketdataUnavailable, err)
	}
	return last, nil
}
