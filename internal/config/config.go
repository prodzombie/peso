package config

import (
	"errors"
	"os"
	"strings"
)

type OIDC struct {
	Issuer, ClientID, ClientSecret, RedirectURL string
}

type Config struct {
	OIDC        *OIDC
	BindAddress string
	Port        string
	DBPath      string
	LogLevel    string
}

func Load() (*Config, error) {
	cfg := &Config{
		BindAddress: os.Getenv("BIND_ADDRESS"),
		Port:        getEnv("PORT", "8080"),
		DBPath:      getEnv("DB_PATH", "./peso.db"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}
	provider := OIDC{
		Issuer:      os.Getenv("OIDC_ISSUER"),
		ClientID:    os.Getenv("OIDC_CLIENT_ID"),
		RedirectURL: os.Getenv("OIDC_REDIRECT_URL"),
	}
	file := os.Getenv("OIDC_CLIENT_SECRET_FILE")
	if provider == (OIDC{}) && file == "" {
		return cfg, nil
	}
	if provider.Issuer == "" || provider.ClientID == "" || provider.RedirectURL == "" || file == "" {
		return nil, errors.New("incomplete OIDC configuration")
	}
	secret, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	provider.ClientSecret = strings.TrimSpace(string(secret))
	if provider.ClientSecret == "" {
		return nil, errors.New("empty OIDC client secret")
	}
	cfg.OIDC = &provider
	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
