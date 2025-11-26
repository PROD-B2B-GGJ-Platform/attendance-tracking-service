package config

import "os"

type Config struct {
	ServerAddress string
	DatabaseURL   string
	RedisURL      string
	BatchSize     int
	BufferSize    int
}

func Load() *Config {
	return &Config{
		ServerAddress: getEnv("SERVER_ADDRESS", ":8105"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://user:pass@localhost/attendance?sslmode=disable"),
		RedisURL:      getEnv("REDIS_URL", "redis://localhost:6379"),
		BatchSize:     1000,
		BufferSize:    10000,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

