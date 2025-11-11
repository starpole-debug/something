package db

import (
    "context"
    "fmt"

    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/example/sillytavern-lite/backend/internal/config"
)

type Postgres struct {
    pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, cfg *config.Config) (*Postgres, error) {
    pool, err := pgxpool.New(ctx, cfg.PostgresURL)
    if err != nil {
        return nil, fmt.Errorf("connect postgres: %w", err)
    }

    pg := &Postgres{pool: pool}
    if err := pg.ensureExtensions(ctx); err != nil {
        return nil, err
    }
    return pg, nil
}

func (p *Postgres) Pool() *pgxpool.Pool {
    return p.pool
}

func (p *Postgres) Close() {
    p.pool.Close()
}

func (p *Postgres) ensureExtensions(ctx context.Context) error {
    _, err := p.pool.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS vector")
    if err != nil {
        return fmt.Errorf("create vector extension: %w", err)
    }
    return nil
}
