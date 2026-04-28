package config

import "os"

type Config struct {
	AppEnv     string
	Port       string
	AIProvider string
}

func Load() Config {
	return Config{
		AppEnv:     getEnv("APP_ENV", "local"),
		Port:       getEnv("PORT", "8080"),
		AIProvider: getEnv("AI_PROVIDER", "mock"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
