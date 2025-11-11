package jobs

import (
    "context"
    "log"
    "time"

    "github.com/redis/go-redis/v9"

    "github.com/example/sillytavern-lite/backend/internal/config"
    "github.com/example/sillytavern-lite/backend/internal/db"
    "github.com/example/sillytavern-lite/backend/internal/services"
)

type EmbeddingWorker struct {
    cfg     *config.Config
    vectors *services.VectorService
    redis   *redis.Client
}

func NewEmbeddingWorker(cfg *config.Config, pg *db.Postgres, redisClient *redis.Client) *EmbeddingWorker {
    return &EmbeddingWorker{
        cfg:     cfg,
        vectors: services.NewVectorService(pg),
        redis:   redisClient,
    }
}

func (w *EmbeddingWorker) Run(ctx context.Context) {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            log.Println("embedding worker stopped")
            return
        case <-ticker.C:
            // In a full implementation we would drain a Redis stream/queue of documents to embed
            log.Printf("[%s] embedding worker heartbeat", w.cfg.AppName)
        }
    }
}
