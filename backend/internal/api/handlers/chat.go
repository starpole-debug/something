package handlers

import (
    "encoding/json"
    "net/http"

    "github.com/go-chi/chi/v5"

    "github.com/example/sillytavern-lite/backend/internal/models"
    "github.com/example/sillytavern-lite/backend/internal/services"
)

type createSessionRequest struct {
    RoleID string `json:"roleId"`
    Prompt string `json:"prompt"`
}

type messageRequest struct {
    Content string `json:"content"`
    Mode    string `json:"mode"`
}

func BindChatRoutes(r chi.Router, chatSvc *services.ChatService, roleSvc *services.RoleService) {
    r.Post("/chat/sessions", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        var payload createSessionRequest
        if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
            respondError(w, http.StatusBadRequest, err)
            return
        }
        role, err := roleSvc.Get(ctx, payload.RoleID)
        if err != nil {
            respondError(w, http.StatusBadRequest, err)
            return
        }
        session, err := chatSvc.CreateSession(ctx, *role, payload.Prompt)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusCreated, session)
    })

    r.Get("/chat/sessions/{id}", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        id := chi.URLParam(req, "id")
        session, err := chatSvc.GetSession(ctx, id)
        if err != nil {
            respondError(w, http.StatusNotFound, err)
            return
        }
        respondJSON(w, http.StatusOK, session)
    })

    r.Post("/chat/sessions/{id}/messages", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        id := chi.URLParam(req, "id")
        var payload messageRequest
        if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
            respondError(w, http.StatusBadRequest, err)
            return
        }
        msg := models.ChatMessage{Author: "user", HTML: "<p>" + payload.Content + "</p>", Mode: payload.Mode}
        saved, err := chatSvc.AppendMessage(ctx, id, msg)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusCreated, saved)
    })
}
