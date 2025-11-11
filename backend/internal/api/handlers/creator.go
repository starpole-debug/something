package handlers

import (
    "encoding/json"
    "net/http"

    "github.com/go-chi/chi/v5"

    "github.com/example/sillytavern-lite/backend/internal/models"
    "github.com/example/sillytavern-lite/backend/internal/services"
)

func BindCreatorRoutes(r chi.Router, svc *services.CreatorService) {
    r.Get("/creator/roles", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        roles, err := svc.List(ctx, "demo-user")
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusOK, map[string]any{"items": roles})
    })

    r.Post("/creator/roles", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        var payload models.Role
        if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
            respondError(w, http.StatusBadRequest, err)
            return
        }
        role, err := svc.Create(ctx, payload)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusCreated, role)
    })

    r.Put("/creator/roles/{id}", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        id := chi.URLParam(req, "id")
        var payload models.Role
        if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
            respondError(w, http.StatusBadRequest, err)
            return
        }
        role, err := svc.Update(ctx, id, payload)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusOK, role)
    })
}
