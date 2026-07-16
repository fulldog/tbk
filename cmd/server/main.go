package main

import (
	"context"
	"flag"
	"log"

	"tbk/internal/config"
	"tbk/internal/database"
	"tbk/internal/http/handler"
	"tbk/internal/http/router"
	"tbk/internal/logger"
	"tbk/internal/platform"
	"tbk/internal/repository"
	"tbk/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logg, err := logger.New(cfg.Logger)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer func() { _ = logg.Sync() }()

	gin.SetMode(cfg.Server.Mode)
	db, err := database.Connect(cfg.Database)
	if err != nil {
		logg.Fatal("connect database", zap.Error(err))
	}

	userRepo := repository.NewUserRepository(db)
	commissionRepo := repository.NewCommissionRepository(db)
	platformRepo := repository.NewPlatformRepository(db)
	searchLogRepo := repository.NewSearchLogRepository(db)

	authSvc := service.NewAuthService(userRepo, cfg.Auth)
	if err := authSvc.BootstrapAdmin(context.Background(), cfg.Admin); err != nil {
		logg.Fatal("bootstrap admin", zap.Error(err))
	}
	adapters := platform.NewAdapters(cfg.Platforms, logg)
	searchSvc := service.NewSearchService(adapters, searchLogRepo, logg)

	r := router.New(router.Deps{
		Log:            logg,
		AuthService:    authSvc,
		SearchHandler:  handler.NewSearchHandler(searchSvc),
		AuthHandler:    handler.NewAuthHandler(authSvc),
		ProductHandler: handler.NewProductHandler(searchSvc),
		AdminHandler:   handler.NewAdminHandler(userRepo, commissionRepo, platformRepo),
	})

	logg.Info("server starting", zap.String("addr", cfg.Server.Addr))
	if err := r.Run(cfg.Server.Addr); err != nil {
		logg.Fatal("server stopped", zap.Error(err))
	}
}
