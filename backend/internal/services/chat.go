package services

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/go-chi/chi/v5/middleware"
    "github.com/google/uuid"
    "github.com/redis/go-redis/v9"

    "github.com/example/sillytavern-lite/backend/internal/db"
    "github.com/example/sillytavern-lite/backend/internal/models"
)

type ChatService struct {
    pg    *db.Postgres
    redis *redis.Client
}

func NewChatService(pg *db.Postgres, redisClient *redis.Client) *ChatService {
    return &ChatService{pg: pg, redis: redisClient}
}

func (s *ChatService) cacheKey(sessionID string) string {
    return fmt.Sprintf("chat:session:%s", sessionID)
}

func (s *ChatService) CreateSession(ctx context.Context, role models.Role, prompt string) (*models.ChatSession, error) {
    session := &models.ChatSession{
        ID:          uuid.NewString(),
        RoleID:      role.ID,
        RoleName:    role.Name,
        Mode:        "balanced",
        Messages:    []models.ChatMessage{},
        NextActions: defaultNextActions(),
        Attachments: []models.Attachment{},
        Capsules:    []models.MemoryCapsule{},
        Created:     time.Now().UTC(),
    }

    if prompt != "" {
        session.Messages = append(session.Messages, models.ChatMessage{
            ID:          uuid.NewString(),
            SessionID:   session.ID,
            Author:      "user",
            AuthorLabel: "你",
            HTML:        fmt.Sprintf("<p>%s</p>", prompt),
            Timestamp:   time.Now().UTC(),
            Mode:        session.Mode,
        })
    }

    data, _ := json.Marshal(session)
    if err := s.redis.Set(ctx, s.cacheKey(session.ID), data, 24*time.Hour).Err(); err != nil {
        return nil, err
    }

    return session, nil
}

func (s *ChatService) GetSession(ctx context.Context, sessionID string) (*models.ChatSession, error) {
    payload, err := s.redis.Get(ctx, s.cacheKey(sessionID)).Bytes()
    if err == nil {
        var session models.ChatSession
        if jsonErr := json.Unmarshal(payload, &session); jsonErr == nil {
            return &session, nil
        }
    }

    session := mockSession(sessionID)
    data, _ := json.Marshal(session)
    _ = s.redis.Set(ctx, s.cacheKey(sessionID), data, 12*time.Hour).Err()
    return session, nil
}

func (s *ChatService) AppendMessage(ctx context.Context, sessionID string, msg models.ChatMessage) (*models.ChatMessage, error) {
    session, err := s.GetSession(ctx, sessionID)
    if err != nil {
        return nil, err
    }

    msg.ID = uuid.NewString()
    msg.SessionID = sessionID
    msg.Timestamp = time.Now().UTC()
    session.Messages = append(session.Messages, msg)
    msg.AuthorLabel = map[string]string{"user": "你", "assistant": session.RoleName}[msg.Author]

    data, _ := json.Marshal(session)
    if err := s.redis.Set(ctx, s.cacheKey(sessionID), data, 24*time.Hour).Err(); err != nil {
        middleware.GetLogEntry(ctx).Error(err)
    }

    return &msg, nil
}

func defaultNextActions() []models.NextAction {
    return []models.NextAction{
        {ID: "summarize", Label: "总结成要点", Prefill: "请把刚才的内容整理成三个要点"},
        {ID: "convert", Label: "转成表格", Prefill: "请把讨论转换成 markdown 表格"},
    }
}

func mockSession(id string) *models.ChatSession {
    return &models.ChatSession{
        ID:          id,
        RoleID:      "mentor-01",
        RoleName:    "{{APP_NAME}} 学习导师",
        Mode:        "balanced",
        Messages:    []models.ChatMessage{},
        NextActions: defaultNextActions(),
        Attachments: []models.Attachment{},
        Capsules:    []models.MemoryCapsule{},
        Created:     time.Now().UTC(),
    }
}
