package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/joho/godotenv"

    "github.com/example/sillytavern-lite/backend/internal/api"
    "github.com/example/sillytavern-lite/backend/internal/config"
    "github.com/example/sillytavern-lite/backend/internal/db"
    "github.com/example/sillytavern-lite/backend/internal/jobs"
)

func main() {
    _ = godotenv.Load()

    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("config error: %v", err)
    }

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    pg, err := db.NewPostgres(ctx, cfg)
    if err != nil {
        log.Fatalf("postgres error: %v", err)
    }
    defer pg.Close()

    redisClient, err := db.NewRedis(ctx, cfg)
    if err != nil {
        log.Fatalf("redis error: %v", err)
    }
    defer redisClient.Close()

    router, err := api.NewRouter(cfg, pg, redisClient)
    if err != nil {
        log.Fatalf("router error: %v", err)
    }

    worker := jobs.NewEmbeddingWorker(cfg, pg, redisClient)
    go worker.Run(ctx)

    srv := &http.Server{
        Addr:              cfg.HTTPAddress(),
        Handler:           router,
        ReadHeaderTimeout: 5 * time.Second,
    }

    go func() {
        log.Printf("api listening on %s", cfg.HTTPAddress())
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("server error: %v", err)
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer shutdownCancel()

    if err := srv.Shutdown(shutdownCtx); err != nil {
        log.Printf("graceful shutdown failed: %v", err)
    }

    log.Println("shutdown complete")
}
