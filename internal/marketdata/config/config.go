package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	ApiKeyTwelveData           string
	HTTPSymbol                 string
	SymbolFilter               string
	HTTPTimeSeries             string
	TimeSeriesSamplingInterval string
}

// Load applica i valori predefiniti e interrompe l'avvio se manca una variabile obbligatoria
func Load() (Config, error) {
	cfg := Config{
		ApiKeyTwelveData:           valueOrDefault("APIKEY_TWELVE_DATA", "demo"),
		HTTPSymbol:                 valueOrDefault("HTTP_SYMBOL", "https://api.twelvedata.com/stocks"),
		SymbolFilter:               valueOrDefault("SYMBOL_FILTER", "exchange=NASDAQ&type=common%20stock"),
		HTTPTimeSeries:             valueOrDefault("HTTP_TIME_SERIES", "https://api.twelvedata.com/time_series"),
		TimeSeriesSamplingInterval: valueOrDefault("TIME_SERIES_SAMPLING_INTERVAL", "5min"),
	}

	if cfg.ApiKeyTwelveData == "" {
		return Config{}, errors.New("APIKEY_TWELVE_DATA is required")
	}
	if cfg.HTTPSymbol == "" {
		return Config{}, errors.New("HTTPSymbol is required")
	}
	if cfg.HTTPTimeSeries == "" {
		return Config{}, errors.New("HTTPTimeSeries is required")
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
