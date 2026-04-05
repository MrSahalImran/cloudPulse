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
	"github.com/MrSahalImran/cloudpulse/internal/simulator"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/MrSahalImran/cloudpulse/internal/services/ai"
	alertService "github.com/MrSahalImran/cloudpulse/internal/services/alert"
	authService "github.com/MrSahalImran/cloudpulse/internal/services/auth"
	"github.com/MrSahalImran/cloudpulse/internal/services/correlation"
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
	serviceRepo := repository.NewServiceRepository(database)
	alertRepo := repository.NewAlertRepository(database)
	incidentRepo := repository.NewIncidentRepository(database)

	// AI Provider — swap between mock and real with AI_PROVIDER env var
	var aiProvider ai.Provider
	if cfg.AI.Provider == "gemini" && cfg.AI.GeminiKey != "" {
		aiProvider = ai.NewGeminiProvider(cfg.AI.GeminiKey)
		fmt.Println("Using Gemini AI provider")
	} else {
		aiProvider = ai.NewMockProvider()
		fmt.Println("Using Mock AI provider")
	}

	rcaService := ai.NewRCAService(aiProvider, database)

	// services
	tokenSvc := authService.NewTokenService(
		cfg.App.Secret,
		cfg.JWT.AccessTTLMinutes,
		cfg.JWT.RefreshTTLDays,
	)
	authSvc := authService.NewService(authRepo, tokenSvc)

	// corelation engine initaied before alert service
	correlationEngine := correlation.NewEngine(incidentRepo, alertRepo)

	alertSvc := alertService.NewService(alertRepo, serviceRepo, correlationEngine)

	// handlers
	authHandler := handlers.NewAuthHandler(authSvc)
	serviceHandler := handlers.NewServiceHandler(alertSvc)
	alertHandler := handlers.NewAlertHandler(alertSvc)
	incidentHandler := handlers.NewIncidentHandler(incidentRepo, rcaService)

	// router
	router := api.SetupRouter(authHandler, tokenSvc, alertHandler, (*handlers.ServiceHandler)(serviceHandler), incidentHandler)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.App.Port),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// stops cleanlly
	ctx, cancel := context.WithCancel(context.Background())

	go func() {

		fmt.Printf("CloudPulse starting on port %s (env: %s)\n", cfg.App.Port, cfg.App.Env)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Server error: %v\n", err)
			os.Exit(1)
		}
	}()

	// corelation engine runs in background
	go correlationEngine.Run(ctx)

	simulatorOrgID := os.Getenv("SIMULATOR_ORG_ID")
	if simulatorOrgID != "" {
		orgID, err := parseUUID(simulatorOrgID)
		if err != nil {
			sim := simulator.New(alertSvc, orgID)

			go sim.Run(ctx)
		} else {
			fmt.Printf("SIMULATOR_ORG_ID not set — simulator disabled. Set it to start firing fake alerts.")
		}
	}

	// graceful shutdown and in-flight request handling before procss exits

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	// stops simulator
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	}

	fmt.Println("CloudPulse stopped gracefully")

}

func parseUUID(s string) ([16]byte, error) {
	// Import uuid at the top
	return uuid.Parse(s)
}
