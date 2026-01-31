package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          int
	PGUser        string
	PGPassword    string
	PGHost        string
	PGDatabase    string
	PGPort        int
	PGMaxConn     int
	TeltonikaPort int
	APIKey        string
}

func LoadConfig() (*Config, error) {
	// Load .env file jika ada
	_ = godotenv.Load()

	port, _ := strconv.Atoi(getEnv("PORT", "8080"))
	pgPort, _ := strconv.Atoi(getEnv("PGPORT", "5432"))
	teltonikaPort, _ := strconv.Atoi(getEnv("TELTONIKA_PORT", "5027"))
	maxConn, _ := strconv.Atoi(getEnv("PG_POOL_MAX", "15"))

	return &Config{
		Port:          port,
		PGUser:        getEnv("PGUSER", "teltonika_user"),
		PGPassword:    getEnv("PGPASSWORD", "A8!qZr2@W9F#Lk0eXH$M"),
		PGHost:        getEnv("PGHOST", "127.0.0.1"),
		PGDatabase:    getEnv("PGDATABASE", "teltonika"),
		PGPort:        pgPort,
		PGMaxConn:     maxConn,
		TeltonikaPort: teltonikaPort,
		APIKey:        getEnv("API_KEY", "teltonika-secret-key"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
