package services

import (
    "context"
    "time"

    "github.com/google/uuid"

    "github.com/example/sillytavern-lite/backend/internal/db"
    "github.com/example/sillytavern-lite/backend/internal/models"
)

type AdminService struct {
    pg *db.Postgres
}

func NewAdminService(pg *db.Postgres) *AdminService {
    return &AdminService{pg: pg}
}

type AdminOverview struct {
    KPIs    []models.KPI `json:"kpis"`
    Pending []PendingRole `json:"pending"`
}

type PendingRole struct {
    ID     string `json:"id"`
    Role   string `json:"role"`
    Reason string `json:"reason"`
}

func (s *AdminService) Overview(ctx context.Context) (*AdminOverview, error) {
    return &AdminOverview{
        KPIs: []models.KPI{
            {Key: "discover_to_detail", Label: "发现→详情点击率", Value: "28%", Target: ">25%"},
            {Key: "detail_to_chat", Label: "详情→开聊转化", Value: "37%", Target: ">35%"},
            {Key: "rag_hit", Label: "引用命中率", Value: "62%", Target: ">60%"},
            {Key: "member_conversion", Label: "会员转化率", Value: "3.2%", Target: ">3%"},
        },
        Pending: []PendingRole{
            {ID: uuid.NewString(), Role: "星际外交官", Reason: "需补充边界描述"},
            {ID: uuid.NewString(), Role: "AI 剧本大师", Reason: "包含外链需审核"},
        },
    }, nil
}

func (s *AdminService) Approve(ctx context.Context, roleID string) error {
    _ = roleID
    return nil
}

func (s *AdminService) Reject(ctx context.Context, roleID string) error {
    _ = roleID
    return nil
}

func (s *AdminService) LogPlacement(ctx context.Context, slot string, roleID string) error {
    _ = slot
    _ = roleID
    return nil
}

func (s *AdminService) RecentPlacements(ctx context.Context) ([]string, error) {
    return []string{time.Now().Format(time.RFC3339)}, nil
}
