package api

import (
	"github.com/MrSahalImran/cloudpulse/internal/api/handlers"
	"github.com/MrSahalImran/cloudpulse/internal/api/middleware"
	"github.com/MrSahalImran/cloudpulse/internal/services/auth"
	"github.com/gin-gonic/gin"
)

func SetupRouter(
	authHandler *handlers.AuthHandler,
	tokenService *auth.TokenService,
) *gin.Engine {
	router := gin.Default()

	// all routes versioned with /api/v1
	v1 := router.Group("/api/v1")

	// public routes
	authRoutes := v1.Group("/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/refresh", authHandler.Refresh)
		authRoutes.POST("/logout", authHandler.Logout)
		authRoutes.POST("/login", authHandler.Login)
	}

	// routes that require JWT auth
	protected := v1.Group("")
	protected.Use(middleware.RequireAuth(tokenService))
	{
		protected.GET("/auth/me", authHandler.Me)
	}

	// health route for load balancer
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "version": "0.1.0"})
	})

	return router

}
