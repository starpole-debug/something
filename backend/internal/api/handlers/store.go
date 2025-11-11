package handlers

import (
    "encoding/json"
    "net/http"

    "github.com/go-chi/chi/v5"

    "github.com/example/sillytavern-lite/backend/internal/config"
    "github.com/example/sillytavern-lite/backend/internal/services"
)

type checkoutRequest struct {
    PlanID string `json:"planId"`
}

func BindStoreRoutes(r chi.Router, svc *services.StoreService, cfg *config.Config) {
    r.Get("/store/plans", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        result, err := svc.Plans(ctx, cfg)
        if err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusOK, result)
    })

    r.Post("/store/checkout", func(w http.ResponseWriter, req *http.Request) {
        ctx := req.Context()
        var payload checkoutRequest
        if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
            respondError(w, http.StatusBadRequest, err)
            return
        }
        if err := svc.Checkout(ctx, payload.PlanID, "demo-user"); err != nil {
            respondError(w, http.StatusInternalServerError, err)
            return
        }
        respondJSON(w, http.StatusAccepted, map[string]string{"status": "processing"})
    })
}
