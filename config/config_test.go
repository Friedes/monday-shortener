package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("BASE_URL", "")
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("REDIS_DB", "")
	t.Setenv("REDIS_PASSWORD", "")
	cfg := Load()
	if cfg.Port != "8080" || cfg.BaseURL != "http://localhost:8080" || cfg.RedisAddr != "localhost:6379" || cfg.RedisDB != 0 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("PORT", "9000")
	t.Setenv("BASE_URL", "https://short.ly")
	t.Setenv("REDIS_ADDR", "redis:6379")
	t.Setenv("REDIS_DB", "2")
	t.Setenv("REDIS_PASSWORD", "pass")
	cfg := Load()
	if cfg.Port != "9000" || cfg.BaseURL != "https://short.ly" || cfg.RedisAddr != "redis:6379" || cfg.RedisDB != 2 || cfg.RedisPassword != "pass" {
		t.Fatalf("unexpected overrides: %+v", cfg)
	}
}
