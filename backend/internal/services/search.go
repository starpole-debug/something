package services

import (
    "context"

    "github.com/example/sillytavern-lite/backend/internal/db"
    "github.com/example/sillytavern-lite/backend/internal/models"
)

type SearchService struct {
    pg *db.Postgres
}

func NewSearchService(pg *db.Postgres) *SearchService {
    return &SearchService{pg: pg}
}

func (s *SearchService) Search(ctx context.Context, keyword string, filters map[string]string) (map[string][]models.Role, error) {
    roles, _ := NewRoleService(s.pg).List(ctx, "search", filters)
    authors := []models.Role{}
    topics := []models.Role{}
    return map[string][]models.Role{
        "roles": roles,
        "authors": authors,
        "topics": topics,
    }, nil
}
