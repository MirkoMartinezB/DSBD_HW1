package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

// Config raccoglie la configurazione letta dall'ambiente all'avvio del container
type Config struct {
	HTTPAddr           string
	DatabaseDSN        string
	JWTKey             string
	JWTIssuer          string
	JWTAudience        string
	GRPCAddrIdentity   string
	GRPCAddrMarketData string
	JWTTTL             time.Duration
}

// Load applica i valori predefiniti e interrompe l'avvio se manca una variabile obbligatoria
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:           valueOrDefault("IDENTITY_HTTP_ADDR", ":8080"),
		DatabaseDSN:        strings.TrimSpace(os.Getenv("IDENTITY_DATABASE_DSN")),
		JWTKey:             os.Getenv("JWT_KEY"),
		JWTIssuer:          valueOrDefault("JWT_ISSUER", "hw1-identity"),
		JWTAudience:        valueOrDefault("JWT_AUDIENCE", "hw1-services"),
		GRPCAddrIdentity:   valueOrDefault("IDENTITY_GRPC_ADDR", ":9090"),
		GRPCAddrMarketData: valueOrDefault("MARKETDATA_GRPC_TARGET", "marketdata:9091"),
	}

	if cfg.DatabaseDSN == "" {
		return Config{}, errors.New("IDENTITY_DATABASE_DSN is required")
	}
	if len(cfg.JWTKey) < 32 {
		return Config{}, errors.New("JWT_KEY must contain at least 32 bytes")
	}

	ttlValue := valueOrDefault("JWT_TTL", "2h")
	ttl, err := time.ParseDuration(ttlValue)
	if err != nil || ttl <= 0 {
		return Config{}, errors.New("JWT_TTL must be a positive duration, for example 2h")
	}
	cfg.JWTTTL = ttl

	return cfg, nil
}

// valueOrDefault restituisce il valore non vuoto della variabile o un valore default indicato
func valueOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
