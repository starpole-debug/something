package services

import (
    "context"
    "time"

    "github.com/google/uuid"

    "github.com/example/sillytavern-lite/backend/internal/db"
    "github.com/example/sillytavern-lite/backend/internal/models"
)

type CreatorService struct {
    pg *db.Postgres
}

func NewCreatorService(pg *db.Postgres) *CreatorService {
    return &CreatorService{pg: pg}
}

func (s *CreatorService) List(ctx context.Context, userID string) ([]models.Role, error) {
    roles := seedRoles()
    for i := range roles {
        roles[i].Stats.Trending = "草稿"
    }
    return roles, nil
}

func (s *CreatorService) Create(ctx context.Context, payload models.Role) (*models.Role, error) {
    payload.ID = uuid.NewString()
    payload.Stats = models.RoleStats{Sessions: "0", Rating: "0", Trending: "草稿"}
    payload.Changelog = []models.Change{{ID: uuid.NewString(), Version: "v0.1", Summary: "新建草稿", Date: time.Now()}}
    return &payload, nil
}

func (s *CreatorService) Update(ctx context.Context, roleID string, payload models.Role) (*models.Role, error) {
    payload.ID = roleID
    payload.Changelog = append(payload.Changelog, models.Change{ID: uuid.NewString(), Version: "v0.2", Summary: "完善设定", Date: time.Now()})
    return &payload, nil
}

func (s *CreatorService) Clone(ctx context.Context, roleID string) (*models.Role, error) {
    role, _ := s.Get(ctx, roleID)
    role.ID = uuid.NewString()
    role.Name = role.Name + " 克隆"
    return role, nil
}

func (s *CreatorService) Get(ctx context.Context, roleID string) (*models.Role, error) {
    roles := seedRoles()
    if len(roles) > 0 {
        roles[0].ID = roleID
        return &roles[0], nil
    }
    return &models.Role{ID: roleID, Name: "未命名角色"}, nil
}
