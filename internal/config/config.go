package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPPort         int
	AdminToken       string
	PostgresDSN      string
	UploadDir        string
	CacheNumCounters int64
	CacheMaxCost     int64
	CacheTTL         time.Duration
	LogLevel         string
}

func Load() (*Config, error) {
	cfg := &Config{
		HTTPPort:         getEnvInt("HTTP_PORT", 8080),
		AdminToken:       getEnv("ADMIN_TOKEN", ""),
		PostgresDSN:      getEnv("POSTGRES_DSN", ""),
		UploadDir:        getEnv("UPLOAD_DIR", "./uploads"),
		CacheNumCounters: int64(getEnvInt("CACHE_NUM_COUNTERS", 1_000_000)),
		CacheMaxCost:     int64(getEnvInt("CACHE_MAX_COST", 1_000_000)),
		CacheTTL:         time.Duration(getEnvInt("CACHE_TTL", 300)),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
	}
	if cfg.AdminToken == "" {
		return nil, fmt.Errorf("config: ADMIN_TOKEN is required")
	}
	if cfg.PostgresDSN == "" {
		return nil, fmt.Errorf("config: POSTGRES_DSN is required")
	}
	if cfg.HTTPPort < 1 || cfg.HTTPPort > 65535 {
		return nil, fmt.Errorf("config: invalid HTTP_PORT %d", cfg.HTTPPort)
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
