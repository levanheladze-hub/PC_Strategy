package app

import (
	"log"
	"strategy/internal/clients"
	"strategy/internal/config"
	"strategy/internal/handler"
	"strategy/internal/repo"
	"strategy/internal/server"
	"strategy/internal/service"
	"strategy/internal/utils"
)

// App — это корневая структура приложения.
// В ней мы храним то, что нужно для запуска микросервиса.
// Сейчас это только HTTP сервер.
type App struct {
	server *server.HTTPServer
}

// NewApp — фабрика, создающая приложение со всеми зависимостями.
// Это главный «конструктор» микросервиса, который:
//   - загружает конфиг
//   - создаёт логгер
//   - создаёт сервис (бизнес-логику)
//   - создаёт handler (API-слой)
//   - создаёт HTTP сервер с маршрутизатором
func NewApp() (*App, error) {
	// config
	cfg, err := config.Load()
	if err != nil {
		log.Printf("failed to load config: %v", err)
		return nil, err
	}

	// logger
	logger := utils.NewLogger()

	// stub clients
	incomeClient := clients.NewStubIncomeClient(logger)
	fsClient := clients.NewStubFeatureStoreClient(logger)
	bkiClient := clients.NewStubBKIClient(logger)

	// пока репозитория нет — пробрасываем nil
	var calculationRepo repo.CalculationRepository

	// service
	strategyService := service.NewStrategyService(logger, incomeClient, fsClient, bkiClient, calculationRepo)

	// handler
	h := handler.NewStrategyHandler(strategyService, logger)

	// http server
	httpServer := server.NewHTTPServer(cfg, h, logger)

	return &App{server: httpServer}, nil
}

// Run — запуск приложения
// Вызывает Start() у HTTP сервера.
// Start:
//   - регистрирует middleware
//   - регистрирует маршруты
//   - блокирует поток, слушая порт
func (a *App) Run() error {
	return a.server.Start()
}
