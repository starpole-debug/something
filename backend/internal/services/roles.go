package services

import (
    "context"
    "time"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"

    "github.com/example/sillytavern-lite/backend/internal/db"
    "github.com/example/sillytavern-lite/backend/internal/models"
)

type RoleService struct {
    pg *db.Postgres
}

func NewRoleService(pg *db.Postgres) *RoleService {
    return &RoleService{pg: pg}
}

func (s *RoleService) List(ctx context.Context, channel string, filters map[string]string) ([]models.Role, error) {
    rows, err := s.pg.Pool().Query(ctx, "SELECT id, name, subtitle, avatar, description, badges, sessions, rating, trending FROM roles LIMIT 20")
    if err != nil {
        if err == pgx.ErrNoRows {
            return seedRoles(), nil
        }
        return seedRoles(), nil
    }
    defer rows.Close()

    roles := make([]models.Role, 0)
    for rows.Next() {
        var r models.Role
        var badges []string
        if err := rows.Scan(&r.ID, &r.Name, &r.Subtitle, &r.Avatar, &r.Description, &badges, &r.Stats.Sessions, &r.Stats.Rating, &r.Stats.Trending); err != nil {
            continue
        }
        r.Badges = badges
        roles = append(roles, r)
    }

    if len(roles) == 0 {
        return seedRoles(), nil
    }
    return roles, nil
}

func (s *RoleService) Get(ctx context.Context, id string) (*models.Role, error) {
    row := s.pg.Pool().QueryRow(ctx, `
        SELECT id, name, subtitle, avatar, description, badges, profile, examples
        FROM roles WHERE id = $1
    `, id)

    var r models.Role
    var badges []string
    if err := row.Scan(&r.ID, &r.Name, &r.Subtitle, &r.Avatar, &r.Description, &badges, &r.Profile, &r.Examples); err != nil {
        r = seedRoles()[0]
        r.ID = id
    } else {
        r.Badges = badges
    }

    r.Changelog = []models.Change{
        {ID: uuid.NewString(), Version: "v1.1", Summary: "优化了记忆胶囊策略", Date: time.Now().Add(-24 * time.Hour)},
        {ID: uuid.NewString(), Version: "v1.0", Summary: "初始发布", Date: time.Now().Add(-72 * time.Hour)},
    }
    r.Reviews = []models.Review{
        {ID: uuid.NewString(), Author: "Alice", Rating: 4.8, Comment: "非常懂学习流程，引用精准", Created: time.Now().Add(-3 * time.Hour)},
        {ID: uuid.NewString(), Author: "Bob", Rating: 4.5, Comment: "希望再多一些示例", Created: time.Now().Add(-18 * time.Hour)},
    }

    return &r, nil
}

func (s *RoleService) Favorite(ctx context.Context, roleID, userID string) error {
    _, _ = s.pg.Pool().Exec(ctx, "INSERT INTO favorite_roles(role_id, user_id) VALUES($1,$2) ON CONFLICT DO NOTHING", roleID, userID)
    return nil
}

func seedRoles() []models.Role {
    return []models.Role{
        {
            ID:       "mentor-01",
            Name:     "{{APP_NAME}} 学习导师",
            Subtitle: "陪你掌握新知识的智能顾问",
            Avatar:   "https://placehold.co/96x96",
            Description: "擅长拆解复杂主题，支持 {{BADGE_RAG}} 与 {{BADGE_MULTIAGENT}} 模式，自动生成下一步建议。",
            Badges: []string{"{{BADGE_RAG}}", "{{BADGE_MULTIAGENT}}"},
            Stats: models.RoleStats{Sessions: "2.4K", Rating: "4.9", Trending: "+12%"},
        },
        {
            ID:       "writer-02",
            Name:     "灵感共创者",
            Subtitle: "24 小时在线的写作搭档",
            Avatar:   "https://placehold.co/96x96",
            Description: "输入提纲即可产出多稿创意，支持 {{BADGE_WEB}} 实时检索热点。",
            Badges:   []string{"{{BADGE_WEB}}"},
            Stats:    models.RoleStats{Sessions: "1.1K", Rating: "4.7", Trending: "+6%"},
        },
    }
}
