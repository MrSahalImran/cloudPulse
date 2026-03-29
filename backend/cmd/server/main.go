package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MrSahalImran/cloudpulse/internal/api"
	"github.com/MrSahalImran/cloudpulse/internal/api/handlers"
	"github.com/MrSahalImran/cloudpulse/internal/config"
	"github.com/MrSahalImran/cloudpulse/internal/db"
	"github.com/MrSahalImran/cloudpulse/internal/repository"
	"github.com/gin-gonic/gin"

	authService "github.com/MrSahalImran/cloudpulse/internal/services/auth"
)

func main() {
	// Load conf if anything is missing it will exist and pnic
	cfg := config.Load()

	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// runing migrations before acception any traffic
	databaseURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name, cfg.Database.SSLMode)

	if err := db.RunMigrations(databaseURL); err != nil {
		fmt.Printf("Migration error: %v\n", err)
		os.Exit(1)
	}

	// connect GORM

	database, err := db.Connect(cfg.Database)
	if err != nil {
		fmt.Printf("Database connection error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Database connected")
	_ = database

	// repositories
	authRepo := repository.NewAuthRepository(database)

	tokenSvc := authService.NewTokenService(
		cfg.App.Secret,
		cfg.JWT.AccessTTLMinutes,
		cfg.JWT.RefreshTTLDays,
	)
	authSvc := authService.NewService(authRepo, tokenSvc)

	// handlers
	authHandler := handlers.NewAuthHandler(authSvc)

	// router
	router := api.SetupRouter(authHandler, tokenSvc)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.App.Port),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {

		fmt.Printf("CloudPulse starting on port %s (env: %s)\n", cfg.App.Port, cfg.App.Env)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Server error: %v\n", err)
			os.Exit(1)
		}
	}()

	// graceful shutdown and in-flight request handling before procss exits

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	}

	fmt.Println("CloudPulse stopped gracefully")

}
