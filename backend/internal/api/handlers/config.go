package handlers

import (
    "encoding/json"
    "net/http"

    "github.com/go-chi/chi/v5"

    "github.com/example/sillytavern-lite/backend/internal/services"
)

func BindConfigRoutes(r chi.Router, svc *services.UIConfigService) {
    r.Get("/config/ui", func(w http.ResponseWriter, _ *http.Request) {
        respondJSON(w, http.StatusOK, svc.Get())
    })
}
