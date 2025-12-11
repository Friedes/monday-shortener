package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port          string
	BaseURL       string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	JWTSecret     string
}

func Load() Config {
	return Config{
		Port:          envOrDefault("PORT", "8080"),
		BaseURL:       strings.TrimRight(envOrDefault("BASE_URL", "http://localhost:8080"), "/"),
		RedisAddr:     envOrDefault("REDIS_ADDR", "localhost:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       envIntOrDefault("REDIS_DB", 0),
		JWTSecret:     os.Getenv("JWT_SECRET"),
	}
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envIntOrDefault(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if iv, err := strconv.Atoi(v); err == nil {
			return iv
		}
	}
	return def
}
