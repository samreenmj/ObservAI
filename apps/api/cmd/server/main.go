package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ASPCODES/ObservAI/apps/api/internal/config"
	"github.com/ASPCODES/ObservAI/apps/api/internal/database"
	"github.com/ASPCODES/ObservAI/apps/api/internal/handlers"
	"github.com/ASPCODES/ObservAI/apps/api/internal/logger"
	"github.com/ASPCODES/ObservAI/apps/api/internal/repositories"
	"github.com/ASPCODES/ObservAI/apps/api/internal/routes"
	"github.com/ASPCODES/ObservAI/apps/api/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load config
	cfg := config.LoadConfig()

	// Initialize logger
	logger.InitLogger(cfg.Env)
	log := logger.Log

	// Initialize Database
	db := database.InitDB(cfg.DatabaseURL)

	// Initialize Repositories
	userRepo := repositories.NewUserRepository(db)
	projectRepo := repositories.NewProjectRepository(db)
	tokenRepo := repositories.NewRefreshTokenRepository(db)

	// Initialize Services
	authService := services.NewAuthService(userRepo, tokenRepo, cfg)
	projectService := services.NewProjectService(projectRepo)

	// Initialize Handlers
	authHandler := handlers.NewAuthHandler(authService)
	projectHandler := handlers.NewProjectHandler(projectService)

	log.Info("Starting ObservAI API", "port", cfg.Port, "env", cfg.Env)

	// Set Gin mode
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "timestamp": time.Now()})
	})

	// Setup routes
	routes.SetupRoutes(r, cfg, authHandler, projectHandler)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("Failed to start server", "error", err)
			os.Exit(1)
		}
	}()

	fmt.Printf("Server is running on port %s\n", cfg.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
	}

	log.Info("Server exiting")
}
