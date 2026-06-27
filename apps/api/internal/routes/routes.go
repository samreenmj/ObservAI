package routes

import (
	"github.com/ASPCODES/ObservAI/apps/api/internal/config"
	"github.com/ASPCODES/ObservAI/apps/api/internal/handlers"
	"github.com/ASPCODES/ObservAI/apps/api/internal/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, cfg *config.Config, ah *handlers.AuthHandler, ph *handlers.ProjectHandler) {
	v1 := r.Group("/api/v1")
	{
		// Public routes
		auth := v1.Group("/auth")
		{
			auth.POST("/signup", ah.Signup)
			auth.POST("/login", ah.Login)
			auth.POST("/refresh", ah.Refresh)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			protected.GET("/auth/me", ah.Me)
			// TODO: Add Logout and Change Password handlers if implemented

			projects := protected.Group("/projects")
			{
				projects.GET("", ph.List)
				projects.POST("", ph.Create)
				projects.GET("/:id", ph.Get)
				projects.PATCH("/:id", ph.Update)
				projects.DELETE("/:id", ph.Delete)
			}
		}
	}
}
