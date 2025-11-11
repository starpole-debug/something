package config

import (
    "fmt"
    "os"
    "strconv"
    "strings"
)

type Config struct {
    AppName          string
    HTTPHost         string
    HTTPPort         int
    PostgresURL      string
    RedisURL         string
    FrontendURL      string
    EmbeddingModel   string
    EnablePayments   bool
    EnableChallenges bool
    EnableMultiAgent bool
    EnableModeration bool
    EnableInvite     bool
    AllowedOrigins   []string
}

func Load() (*Config, error) {
    port, err := strconv.Atoi(getEnv("API_PORT", "8080"))
    if err != nil {
        return nil, fmt.Errorf("invalid API_PORT: %w", err)
    }

    cfg := &Config{
        AppName:          getEnv("APP_NAME", "{{APP_NAME}}"),
        HTTPHost:         getEnv("API_HOST", "0.0.0.0"),
        HTTPPort:         port,
        PostgresURL:      getEnv("POSTGRES_URL", "postgres://postgres:postgres@localhost:5432/sillytavern?sslmode=disable"),
        RedisURL:         getEnv("REDIS_URL", "redis://localhost:6379/0"),
        FrontendURL:      getEnv("FRONTEND_URL", "http://localhost:3000"),
        EmbeddingModel:   getEnv("EMBEDDING_MODEL", "text-embedding-3-small"),
        EnablePayments:   getEnvBool("ENABLE_PAYMENTS", false),
        EnableChallenges: getEnvBool("ENABLE_CHALLENGES", true),
        EnableMultiAgent: getEnvBool("ENABLE_MULTI_AGENT", true),
        EnableModeration: getEnvBool("ENABLE_MODERATION", true),
        EnableInvite:     getEnvBool("ENABLE_INVITE", false),
        AllowedOrigins:   strings.Split(getEnv("ALLOWED_ORIGINS", "http://localhost:3000"), ","),
    }

    return cfg, nil
}

func (c *Config) HTTPAddress() string {
    return fmt.Sprintf("%s:%d", c.HTTPHost, c.HTTPPort)
}

func getEnv(key, fallback string) string {
    if value, ok := os.LookupEnv(key); ok && value != "" {
        return value
    }
    return fallback
}

func getEnvBool(key string, fallback bool) bool {
    if value, ok := os.LookupEnv(key); ok {
        parsed, err := strconv.ParseBool(value)
        if err == nil {
            return parsed
        }
    }
    return fallback
}
