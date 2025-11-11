package db

import (
    "context"
    "fmt"

    "github.com/redis/go-redis/v9"

    "github.com/example/sillytavern-lite/backend/internal/config"
)

func NewRedis(ctx context.Context, cfg *config.Config) (*redis.Client, error) {
    options, err := redis.ParseURL(cfg.RedisURL)
    if err != nil {
        return nil, fmt.Errorf("parse redis url: %w", err)
    }

    client := redis.NewClient(options)
    if err := client.Ping(ctx).Err(); err != nil {
        return nil, fmt.Errorf("redis ping: %w", err)
    }

    return client, nil
}
