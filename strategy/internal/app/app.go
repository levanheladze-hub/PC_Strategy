package app

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"

	"strategy/internal/clients"
	"strategy/internal/config"
	"strategy/internal/handler"
	"strategy/internal/repo"
	"strategy/internal/server"
	"strategy/internal/service"
	"strategy/internal/utils"
)

type App struct {
	server *server.HTTPServer
}

func NewApp() (*App, error) {
	// root context — ТОЛЬКО для инициализации
	ctx := context.Background()

	// config
	cfg, err := config.Load()
	if err != nil {
		log.Printf("failed to load config: %v", err)
		return nil, err
	}

	// logger
	logger := utils.NewLogger()

	// clients (пока stub)
	incomeClient := clients.NewStubIncomeClient(logger)
	fsClient := clients.NewStubFeatureStoreClient(logger)
	bkiClient := clients.NewStubBKIClient(logger)

	// ===== REPOSITORY =====
	var calculationRepo repo.CalculationRepository

	if cfg.Postgres.Enabled {
		pool, err := pgxpool.New(ctx, cfg.Postgres.DSN)
		if err != nil {
			return nil, err
		}
		calculationRepo = repo.NewPostgresCalculationRepository(pool)
	} else {
		calculationRepo = repo.NewStubCalculationRepository()
	}

	// ===== SERVICE =====
	strategyService := service.NewStrategyService(
		logger,
		incomeClient,
		fsClient,
		bkiClient,
		calculationRepo,
	)

	// ===== HANDLER =====
	h := handler.NewStrategyHandler(strategyService, logger)

	// ===== HTTP SERVER =====
	httpServer := server.NewHTTPServer(cfg, h, logger)

	return &App{server: httpServer}, nil
}

func (a *App) Run() error {
	return a.server.Start()
}
