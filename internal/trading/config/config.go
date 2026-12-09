package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	DatabaseDSN          string
	HTTPAddr             string
	MarketDataGRPCTarget string
	JWTKey               string
	JWTIssuer            string
	JWTAudience          string
}

// Load applica i valori predefiniti e interrompe l'avvio se manca una variabile obbligatoria
func Load() (Config, error) {
	cfg := Config{
		DatabaseDSN:          strings.TrimSpace(os.Getenv("TRADING_DATABASE_DSN")),
		MarketDataGRPCTarget: valueOrDefault("MARKETDATA_GRPC_TARGET", "marketdata:9091"),
		HTTPAddr:             valueOrDefault("TRADING_HTTP_ADDR", ":8080"),
		JWTKey:               os.Getenv("JWT_KEY"),
		JWTIssuer:            valueOrDefault("JWT_ISSUER", "hw1-identity"),
		JWTAudience:          valueOrDefault("JWT_AUDIENCE", "hw1-services"),
	}

	if cfg.DatabaseDSN == "" {
		return Config{}, errors.New("TRADING_DATABASE_DSN is required")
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
