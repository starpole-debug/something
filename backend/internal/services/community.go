package services

import (
    "context"
    "time"

    "github.com/google/uuid"

    "github.com/example/sillytavern-lite/backend/internal/db"
)

type CommunityService struct {
    pg *db.Postgres
}

func NewCommunityService(pg *db.Postgres) *CommunityService {
    return &CommunityService{pg: pg}
}

type CommunityFeed struct {
    Feed        []CommunityEvent `json:"feed"`
    Collections []CommunityCollection `json:"collections"`
}

type CommunityEvent struct {
    ID    string    `json:"id"`
    Actor string    `json:"actor"`
    Action string   `json:"action"`
    Time  time.Time `json:"time"`
}

type CommunityCollection struct {
    ID      string `json:"id"`
    Title   string `json:"title"`
    Summary string `json:"summary"`
}

func (s *CommunityService) Feed(ctx context.Context) (*CommunityFeed, error) {
    return &CommunityFeed{
        Feed: []CommunityEvent{
            {ID: uuid.NewString(), Actor: "@NeonWriter", Action: "发布了新角色《星际外交官》", Time: time.Now().Add(-10 * time.Minute)},
            {ID: uuid.NewString(), Actor: "@Ling", Action: "克隆了《{{APP_NAME}} 学习导师》并创建派生", Time: time.Now().Add(-2 * time.Hour)},
        },
        Collections: []CommunityCollection{
            {ID: uuid.NewString(), Title: "英语学习助手合集", Summary: "7 个角色帮助你系统备考"},
            {ID: uuid.NewString(), Title: "多角色辩论场", Summary: "体验多人卡协作与对抗"},
        },
    }, nil
}
