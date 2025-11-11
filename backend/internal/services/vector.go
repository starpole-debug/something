package services

import (
    "context"
    "errors"
    "math/rand"

    vector "github.com/pgvector/pgvector-go"

    "github.com/example/sillytavern-lite/backend/internal/db"
)

type VectorService struct {
    pg *db.Postgres
}

func NewVectorService(pg *db.Postgres) *VectorService {
    return &VectorService{pg: pg}
}

func (s *VectorService) UpsertEmbedding(ctx context.Context, docID string, embedding []float32) error {
    if len(embedding) == 0 {
        return errors.New("embedding required")
    }
    _, err := s.pg.Pool().Exec(ctx, `
        INSERT INTO knowledge_base (doc_id, embedding)
        VALUES ($1, $2)
        ON CONFLICT (doc_id)
        DO UPDATE SET embedding = EXCLUDED.embedding
    `, docID, vector.NewVector(embedding))
    return err
}

func (s *VectorService) RandomEmbedding(dim int) []float32 {
    embedding := make([]float32, dim)
    for i := 0; i < dim; i++ {
        embedding[i] = rand.Float32()
    }
    return embedding
}
