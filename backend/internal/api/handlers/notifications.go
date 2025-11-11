package handlers

import (
    "net/http"

    "github.com/go-chi/chi/v5"

    "github.com/example/sillytavern-lite/backend/internal/services"
)

func BindNotificationRoutes(r chi.Router, svc *services.NotificationService) {
    r.Get("/notifications", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        items, err := svc.List(ctx, "demo-user")
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusOK, map[string]any{"items": items})
    })
}
