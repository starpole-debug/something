package services

import (
    "github.com/example/sillytavern-lite/backend/internal/config"
    "github.com/example/sillytavern-lite/backend/internal/models"
)

type UIConfigService struct {
    cfg *config.Config
}

func NewUIConfigService(cfg *config.Config) *UIConfigService {
    return &UIConfigService{cfg: cfg}
}

func (s *UIConfigService) Get() *models.UIConfig {
    placeholders := map[string]string{
        "APP_NAME": s.cfg.AppName,
        "BRAND_COLOR": "{{BRAND_COLOR}}",
        "HOMEPAGE_BANNER_TITLE": "{{HOMEPAGE_BANNER_TITLE}}",
        "HOMEPAGE_BANNER_SUBTITLE": "{{HOMEPAGE_BANNER_SUBTITLE}}",
        "HOMEPAGE_CTA": "{{HOMEPAGE_CTA}}",
        "CHANNEL_RECOMMENDED": "{{CHANNEL_RECOMMENDED}}",
        "CHANNEL_TRENDING": "{{CHANNEL_TRENDING}}",
        "CHANNEL_EDITOR_PICK": "{{CHANNEL_EDITOR_PICK}}",
        "CHANNEL_FOLLOWING": "{{CHANNEL_FOLLOWING}}",
        "CHANNEL_ALL": "{{CHANNEL_ALL}}",
        "CHANNEL_EVENTS": "{{CHANNEL_EVENTS}}",
        "PREFILL_1": "{{PREFILL_1}}",
        "PREFILL_2": "{{PREFILL_2}}",
        "PREFILL_3": "{{PREFILL_3}}",
        "BADGE_RAG": "{{BADGE_RAG}}",
        "BADGE_WEB": "{{BADGE_WEB}}",
        "BADGE_VISION": "{{BADGE_VISION}}",
        "BADGE_MULTIAGENT": "{{BADGE_MULTIAGENT}}",
        "PLAN_NAME_FREE": "{{PLAN_NAME_FREE}}",
        "PLAN_NAME_STANDARD": "{{PLAN_NAME_STANDARD}}",
        "PLAN_NAME_PREMIUM": "{{PLAN_NAME_PREMIUM}}",
        "TOKEN_PACK_LABELS": "{{TOKEN_PACK_LABELS}}",
        "EMPTY_DISCOVER_HINT": "{{EMPTY_DISCOVER_HINT}}",
        "EMPTY_CHAT_EXAMPLES": "{{EMPTY_CHAT_EXAMPLES}}",
        "LOGIN_WITH_EMAIL": "{{LOGIN_WITH_EMAIL}}",
        "LOGIN_WITH_GOOGLE": "{{LOGIN_WITH_GOOGLE}}",
        "FALLBACK_COPY": "{{FALLBACK_COPY}}",
    }

    toggles := map[string]bool{
        "enablePayments": s.cfg.EnablePayments,
        "enableChallenges": s.cfg.EnableChallenges,
        "enableMultiAgent": s.cfg.EnableMultiAgent,
        "enableModeration": s.cfg.EnableModeration,
        "enableInvite": s.cfg.EnableInvite,
    }

    return &models.UIConfig{Placeholders: placeholders, Toggles: toggles}
}
