package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	ApiKeyTwelveData string
	StockExchange    string
	StockType        string
	Interval         string
	DatabaseDSN      string
	IdentityGRPCAddr string
}

// Load applica i valori predefiniti e interrompe l'avvio se manca una variabile obbligatoria
func Load() (Config, error) {
	cfg := Config{
		ApiKeyTwelveData: valueOrDefault("APIKEY_TWELVE_DATA", ""),
		StockExchange:    valueOrDefault("STOCK_EXCHANGE", "NASDAQ"),
		StockType:        valueOrDefault("STOCK_TYPE", "common stock"),
		Interval:         valueOrDefault("TIME_SERIES_SAMPLING_INTERVAL", "1day"),
		DatabaseDSN:      strings.TrimSpace(os.Getenv("MARKETDATA_DATABASE_DSN")),
		IdentityGRPCAddr: valueOrDefault("IDENTITY_GRPC_ADDR", "identity:9090"),
	}

	if cfg.ApiKeyTwelveData == "" {
		return Config{}, errors.New("APIKEY_TWELVE_DATA is required")
	}
	if cfg.DatabaseDSN == "" {
		return Config{}, errors.New("DATABASE_DSN is required")
	}
	return cfg, nil
}

// valueOrDefault restituisce il valore non vuoto della variabile o un valore default indicato
func valueOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
