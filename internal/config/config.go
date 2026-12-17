package config

import "os"

type Config struct {
	BindAddress string
	Port        string
	DBPath      string
	LogLevel    string
}

func Load() *Config {
	return &Config{
		BindAddress: os.Getenv("BIND_ADDRESS"),
		Port:        getEnv("PORT", "8080"),
		DBPath:      getEnv("DB_PATH", "./peso.db"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
