package config

import (
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
	JwtSecret   string
}

func Load() *Config {
	c := &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:password@localhost:5432/urbanreport?sslmode=disable"),
		JwtSecret:   getEnv("JWT_SECRET", "secret"),
	}
	return c
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
