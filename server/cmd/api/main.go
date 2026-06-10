package main

import (
	"log"

	"intern-energy-station/server/internal/config"
	"intern-energy-station/server/internal/db"
	"intern-energy-station/server/internal/handler"
	"intern-energy-station/server/internal/middleware"
	"intern-energy-station/server/internal/repository"
	"intern-energy-station/server/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	if err := db.Seed(database, cfg.SeedPath); err != nil {
		log.Fatalf("seed database: %v", err)
	}
	if err := db.SeedUsers(database); err != nil {
		log.Fatalf("seed demo users: %v", err)
	}

	repo := repository.New(database)
	userRepo := repository.NewUserRepository(database)
	authRepo := repository.NewAuthRepository(database)
	ai := service.NewAIService()
	appService := service.NewAppService(repo, ai, cfg.SeedPath)
	authService, err := service.NewAuthService(cfg, userRepo, authRepo)
	if err != nil {
		log.Fatalf("auth service: %v", err)
	}
	githubService := service.NewGitHubOAuthService(cfg)
	permissionService := service.NewPermissionService(repo)
	auditService := service.NewAuditService(authRepo)
	api := handler.New(appService, authService, githubService, permissionService, auditService)

	router := gin.Default()
	router.Use(middleware.CORS(cfg.AllowOrigin))
	api.Register(router)

	log.Printf("intern-energy-station-api listening on :%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("start server: %v", err)
	}
}
