package handlers

import (
    "encoding/json"
    "net/http"

    "github.com/go-chi/chi/v5"

    "github.com/example/sillytavern-lite/backend/internal/services"
)

func BindRoleRoutes(r chi.Router, roleSvc *services.RoleService, creatorSvc *services.CreatorService) {
    r.Get("/roles", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        channel := req.URL.Query().Get("channel")
        filters := map[string]string{}
        items, err := roleSvc.List(ctx, channel, filters)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusOK, map[string]any{"items": items})
    })

    r.Get("/roles/{id}", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        id := chi.URLParam(req, "id")
        role, err := roleSvc.Get(ctx, id)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusOK, role)
    })

    r.Post("/roles/{id}/favorite", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        id := chi.URLParam(req, "id")
        _ = roleSvc.Favorite(ctx, id, "demo-user")
        respondJSON(w, http.StatusAccepted, map[string]string{"status": "ok"})
    })

    r.Post("/roles/{id}/clone", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        id := chi.URLParam(req, "id")
        role, err := creatorSvc.Clone(ctx, id)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusOK, role)
    })
}
