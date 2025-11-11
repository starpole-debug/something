package handlers

import (
    "net/http"

    "github.com/go-chi/chi/v5"

    "github.com/example/sillytavern-lite/backend/internal/services"
)

func BindCommunityRoutes(r chi.Router, svc *services.CommunityService) {
    r.Get("/community/feed", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        data, err := svc.Feed(ctx)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusOK, data)
    })
}
