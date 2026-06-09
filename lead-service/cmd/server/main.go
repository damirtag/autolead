package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/damirtag/lead-service/internal/config"
	"github.com/damirtag/lead-service/internal/espocrm"
	"github.com/damirtag/lead-service/internal/handler"
	"github.com/damirtag/lead-service/internal/middleware"
	"github.com/damirtag/lead-service/internal/service"
)

func main() {
	cfg := config.Load()
	log := buildLogger(cfg.LogLevel)
	defer log.Sync() //nolint:errcheck

	if cfg.EspoURL == "" {
		log.Fatal("ESPO_URL is required")
	}
	if cfg.EspoAPIKey == "" && cfg.EspoBearerToken == "" {
		log.Fatal("ESPO_API_KEY or ESPO_BEARER_TOKEN must be set")
	}

	espoClient := espocrm.New(cfg.EspoURL, cfg.EspoAPIKey, cfg.EspoBearerToken, log)
	leadSvc := service.NewLeadService(espoClient, cfg.DefaultAssignedUserID, log)
	webhookHandler := handler.NewWhatsAppWebhook(leadSvc, log)

	if cfg.LogLevel != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", handler.Health)

	api := r.Group("/api")
	api.Use(middleware.RateLimit(10, 30))
	api.Use(middleware.WebhookAuth(cfg.EvolutionWebhookSecret, log))
	api.POST("/webhooks/whatsapp", webhookHandler.Handle)

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	go func() {
		log.Info("server starting", zap.String("port", cfg.ServerPort))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("forced shutdown", zap.Error(err))
	}
	log.Info("stopped")
}

func buildLogger(level string) *zap.Logger {
	var cfg zap.Config
	if level == "debug" {
		cfg = zap.NewDevelopmentConfig()
	} else {
		cfg = zap.NewProductionConfig()
	}
	log, err := cfg.Build()
	if err != nil {
		panic(err)
	}
	return log
}
