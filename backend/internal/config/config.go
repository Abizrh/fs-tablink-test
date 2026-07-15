package config

import "os"

type Config struct {
	HTTPPort    string
	GRPCAddr    string
	PostgresDSN string
}

func Load() Config {
	return Config{
		HTTPPort:    getEnv("HTTP_PORT", "3000"),
		GRPCAddr:    getEnv("GRPC_ADDR", "127.0.0.1:50051"),
		PostgresDSN: getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/tablelink?sslmode=disable"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
