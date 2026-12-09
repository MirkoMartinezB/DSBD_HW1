package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	ApiKeyTwelveData   string
	StockExchange      string
	StockType          string
	Interval           string
	DatabaseDSN        string
	HTTPAddr           string
	GRPCAddr           string
	IdentityGRPCTarget string
	JWTKey             string
	JWTIssuer          string
	JWTAudience        string
}

// Load applica i valori predefiniti e interrompe l'avvio se manca una variabile obbligatoria
func Load() (Config, error) {
	cfg := Config{
		ApiKeyTwelveData:   valueOrDefault("APIKEY_TWELVE_DATA", ""),
		StockExchange:      valueOrDefault("STOCK_EXCHANGE", "NASDAQ"),
		StockType:          valueOrDefault("STOCK_TYPE", "common stock"),
		Interval:           valueOrDefault("TIME_SERIES_SAMPLING_INTERVAL", "1day"),
		DatabaseDSN:        strings.TrimSpace(os.Getenv("MARKETDATA_DATABASE_DSN")),
		IdentityGRPCTarget: valueOrDefault("IDENTITY_GRPC_TARGET", "identity:9090"),
		HTTPAddr:           valueOrDefault("MARKETDATA_HTTP_ADDR", ":8080"),
		GRPCAddr:           valueOrDefault("MARKETDATA_GRPC_ADDR", ":9091"),
		JWTKey:             os.Getenv("JWT_KEY"),
		JWTIssuer:          valueOrDefault("JWT_ISSUER", "hw1-identity"),
		JWTAudience:        valueOrDefault("JWT_AUDIENCE", "hw1-services"),
	}

	if cfg.ApiKeyTwelveData == "" {
		return Config{}, errors.New("APIKEY_TWELVE_DATA is required")
	}
	if cfg.DatabaseDSN == "" {
		return Config{}, errors.New("MARKETDATA_DATABASE_DSN is required")
	}
	if len(cfg.JWTKey) < 32 {
		return Config{}, errors.New("JWT_KEY must contain at least 32 bytes")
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
