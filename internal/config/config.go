package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port             string
	RedisAddr        string
	RedisPassword    string
	RedisDB          int
	BlipHostTemplate string
	BlipDefaultOrg   string
	CacheTTL         time.Duration
	LockTTL          time.Duration
	HTTPTimeout      time.Duration
	BlipMaxRetries   int
	BlipRetryBackoff time.Duration
	RateLimitRPS     float64
	RateLimitBurst   int
}

func Load() Config {
	return Config{
		Port:             getenv("PORT", "8080"),
		RedisAddr:        getenv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:    getenv("REDIS_PASSWORD", ""),
		RedisDB:          getenvInt("REDIS_DB", 0),
		BlipHostTemplate: getenv("BLIP_HOST_TEMPLATE", "https://%s.http.msging.net/commands"),
		BlipDefaultOrg:   getenv("BLIP_DEFAULT_ORG", ""),
		CacheTTL:         getenvDuration("CACHE_TTL", 30*time.Second),
		LockTTL:          getenvDuration("LOCK_TTL", 5*time.Second),
		HTTPTimeout:      getenvDuration("HTTP_TIMEOUT", 10*time.Second),
		BlipMaxRetries:   getenvInt("BLIP_MAX_RETRIES", 2),
		BlipRetryBackoff: getenvDuration("BLIP_RETRY_BACKOFF", 200*time.Millisecond),
		RateLimitRPS:     getenvFloat("RATE_LIMIT_RPS", 20),
		RateLimitBurst:   getenvInt("RATE_LIMIT_BURST", 40),
	}
}

func (c Config) BlipURL(org string) (string, error) {
	if org == "" {
		org = c.BlipDefaultOrg
	}
	if org == "" {
		return "", fmt.Errorf("organization id is required")
	}
	return fmt.Sprintf(c.BlipHostTemplate, org), nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getenvFloat(key string, fallback float64) float64 {
	if v, ok := os.LookupEnv(key); ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
