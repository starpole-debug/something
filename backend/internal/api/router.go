package api

import (
    "net/http"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/cors"
    "github.com/redis/go-redis/v9"

    "github.com/example/sillytavern-lite/backend/internal/api/handlers"
    "github.com/example/sillytavern-lite/backend/internal/config"
    "github.com/example/sillytavern-lite/backend/internal/db"
    "github.com/example/sillytavern-lite/backend/internal/services"
)

func NewRouter(cfg *config.Config, pg *db.Postgres, redisClient *redis.Client) (http.Handler, error) {
    roleService := services.NewRoleService(pg)
    chatService := services.NewChatService(pg, redisClient)
    searchService := services.NewSearchService(pg)
    creatorService := services.NewCreatorService(pg)
    communityService := services.NewCommunityService(pg)
    storeService := services.NewStoreService(pg)
    notificationService := services.NewNotificationService(pg)
    adminService := services.NewAdminService(pg)
    configService := services.NewUIConfigService(cfg)

    r := chi.NewRouter()
    r.Use(cors.Handler(cors.Options{
        AllowedOrigins:   cfg.AllowedOrigins,
        AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Brand-Color"},
        AllowCredentials: true,
    }))

    r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte("ok"))
    })

    r.Route("/api", func(api chi.Router) {
        handlers.BindConfigRoutes(api, configService)
        handlers.BindRoleRoutes(api, roleService, creatorService)
        handlers.BindSearchRoutes(api, searchService)
        handlers.BindChatRoutes(api, chatService, roleService)
        handlers.BindCreatorRoutes(api, creatorService)
        handlers.BindCommunityRoutes(api, communityService)
        handlers.BindStoreRoutes(api, storeService, cfg)
        handlers.BindNotificationRoutes(api, notificationService)
        handlers.BindAdminRoutes(api, adminService)
    })

    return r, nil
}
