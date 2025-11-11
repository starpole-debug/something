package handlers

import (
    "encoding/json"
    "net/http"

    "github.com/go-chi/chi/v5"

    "github.com/example/sillytavern-lite/backend/internal/services"
)

func BindSearchRoutes(r chi.Router, svc *services.SearchService) {
    r.Get("/search", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        keyword := req.URL.Query().Get("q")
        filters := map[string]string{}
        results, err := svc.Search(ctx, keyword, filters)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusOK, results)
    })
}
