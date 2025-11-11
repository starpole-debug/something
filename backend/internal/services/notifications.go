package services

import (
    "context"
    "time"

    "github.com/google/uuid"

    "github.com/example/sillytavern-lite/backend/internal/db"
    "github.com/example/sillytavern-lite/backend/internal/models"
)

type NotificationService struct {
    pg *db.Postgres
}

func NewNotificationService(pg *db.Postgres) *NotificationService {
    return &NotificationService{pg: pg}
}

func (s *NotificationService) List(ctx context.Context, userID string) ([]models.Notification, error) {
    now := time.Now()
    return []models.Notification{
        {ID: uuid.NewString(), Title: "Digest 摘要", Body: "你关注的创作者 @NeonWriter 发布了新角色", Time: now.Add(-2 * time.Hour), Category: "system"},
        {ID: uuid.NewString(), Title: "评论回复", Body: "《灵感共创者》作者回复了你的评论", Time: now.Add(-30 * time.Minute), Category: "comments"},
        {ID: uuid.NewString(), Title: "挑战赛更新", Body: "有 5 位创作者引用了你的克隆树", Time: now.Add(-10 * time.Minute), Category: "events"},
    }, nil
}
