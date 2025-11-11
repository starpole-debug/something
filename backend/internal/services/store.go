package services

import (
    "context"

    "github.com/example/sillytavern-lite/backend/internal/config"
    "github.com/example/sillytavern-lite/backend/internal/db"
)

type StoreService struct {
    pg  *db.Postgres
}

type Plan struct {
    ID          string   `json:"id"`
    Name        string   `json:"name"`
    Description string   `json:"description"`
    Perks       []string `json:"perks"`
    CTA         string   `json:"cta"`
}

type PlansResponse struct {
    Plans []Plan `json:"plans"`
}

func NewStoreService(pg *db.Postgres) *StoreService {
    return &StoreService{pg: pg}
}

func (s *StoreService) Plans(ctx context.Context, cfg *config.Config) (*PlansResponse, error) {
    return &PlansResponse{
        Plans: []Plan{
            {ID: "free", Name: "{{PLAN_NAME_FREE}}", Description: "基础配额，包含 {{TOKEN_PACK_LABELS}}", Perks: []string{"每日 10 次开聊", "RAG 上传 3 篇"}, CTA: "保持免费"},
            {ID: "standard", Name: "{{PLAN_NAME_STANDARD}}", Description: "更长会话、更快响应", Perks: []string{"优先排队", "多模型切换"}, CTA: "升级"},
            {ID: "premium", Name: "{{PLAN_NAME_PREMIUM}}", Description: "旗舰体验，附赠 {{TOKEN_PACK_LABELS}}", Perks: []string{"多角色协作", "高级图像理解"}, CTA: "立即解锁"},
        },
    }, nil
}

func (s *StoreService) Checkout(ctx context.Context, planID string, userID string) error {
    // TODO: integrate with payment provider
    return nil
}
