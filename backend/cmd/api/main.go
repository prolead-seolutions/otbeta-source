package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	httpadapter "github.com/otbeta/cdi-platform/internal/adapter/http"
	aiadapter "github.com/otbeta/cdi-platform/internal/infrastructure/ai"
	"github.com/otbeta/cdi-platform/internal/infrastructure/config"
	gormpersistence "github.com/otbeta/cdi-platform/internal/infrastructure/persistence/gorm"
	"github.com/otbeta/cdi-platform/internal/infrastructure/seed"
	"github.com/otbeta/cdi-platform/internal/usecase"
)

const defaultDevJWTSecret = "otbeta-dev-cdi-jwt-secret-change-in-prod"

func main() {
	cfg := config.Load()

	if strings.EqualFold(strings.TrimSpace(cfg.AuthMode), "enforced") {
		if strings.TrimSpace(cfg.JWTSecret) == "" || cfg.JWTSecret == defaultDevJWTSecret || len(cfg.JWTSecret) < 16 {
			log.Fatalf("refusing to start in enforced auth mode with default or weak CDI_JWT_SECRET")
		}
	}

	db, err := gormpersistence.OpenDatabase(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		log.Fatalf("failed to connect database (%s): %v", cfg.DBDriver, err)
	}

	auditRepo := gormpersistence.NewGormAuditRepository(db)
	ruleRepo := gormpersistence.NewGormRuleRepository(db)
	queryRepo := gormpersistence.NewGormQueryRepository(db)
	queryAuditRepo := gormpersistence.NewGormQueryAuditRepository(db)
	phiRepo := gormpersistence.NewGormPHIAccessRepository(db)
	guidelineRepo := gormpersistence.NewGormGuidelineRepository(db)
	userRepo := gormpersistence.NewGormUserRepository(db)
	revokedRepo := gormpersistence.NewGormRevokedTokenRepository(db)
	httpadapter.SetRevokedTokenRepository(revokedRepo)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := seed.SeedFY2027Data(ctx, auditRepo, ruleRepo, guidelineRepo); err != nil {
		log.Fatalf("failed to seed FY2027 CDI data: %v", err)
	}

	firewall := usecase.NewComplianceFirewall()
	engine := usecase.NewCDIEngine(firewall)
	validator := usecase.NewCodingValidator()
	aiProvider := aiadapter.NewMultiProviderAIAdapter(cfg.AIProvider, cfg.AIApiKey, cfg.AIModel, cfg.AIBaseURL)

	auditUC := usecase.NewAuditUsecase(auditRepo, ruleRepo, queryRepo, queryAuditRepo, engine, validator)
	queryUC := usecase.NewQueryUsecase(queryRepo, auditRepo, queryAuditRepo, firewall)
	ruleUC := usecase.NewRuleUsecase(ruleRepo)
	guidelineUC := usecase.NewGuidelineUsecase(guidelineRepo)
	aiUC := usecase.NewAIAnalysisUsecase(auditRepo, ruleRepo, queryRepo, queryAuditRepo, engine, validator, firewall, aiProvider)

	handler := httpadapter.NewHandler(auditUC, queryUC, ruleUC, guidelineUC, aiUC, phiRepo, cfg.AuthMode, cfg.JWTSecret)
	handler.SetOIDCConfig(cfg.OIDCIssuer, cfg.OIDCAudience)
	handler.SetUserRepository(userRepo)
	router := httpadapter.NewRouter(handler, cfg.AllowedOrigins)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("CDI Automation API listening on :%s (DB=%s)", cfg.Port, cfg.DBDriver)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
