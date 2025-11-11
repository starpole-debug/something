package handlers

import (
    "net/http"

    "github.com/go-chi/chi/v5"

    "github.com/example/sillytavern-lite/backend/internal/services"
)

func BindAdminRoutes(r chi.Router, svc *services.AdminService) {
    r.Get("/admin/overview", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        result, err := svc.Overview(ctx)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusOK, result)
    })

    r.Post("/admin/roles/{id}/approve", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        id := chi.URLParam(req, "id")
        if err := svc.Approve(ctx, id); err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusAccepted, map[string]string{"status": "approved"})
    })

    r.Post("/admin/roles/{id}/reject", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        id := chi.URLParam(req, "id")
        if err := svc.Reject(ctx, id); err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusAccepted, map[string]string{"status": "rejected"})
    })
}
