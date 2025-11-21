package app

import (
	"log"
	"strategy/internal/config"
	"strategy/internal/handler"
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

	// 1. Загружаем конфигурацию сервиса
	// Обычно здесь читается config.yaml, env-переменные и т.п.
	// В нашем случае Load просто возвращает порт ":8080".
	cfg, err := config.Load()
	if err != nil {
		// На этом этапе у нас ещё нет zap-логгера,
		// поэтому используем стандартный log.Printf,
		// чтобы не потерять информацию в логах.
		log.Printf("failed to load config: %v", err)

		// Если конфиг не загрузился → приложение не может стартовать.
		return nil, err
	}

	// 2. Инициализируем логгер (zap)
	// Логгер теперь можно передавать в сервисы, хендлеры, сервер.
	log := utils.NewLogger()

	// 3. Создаём слой бизнес-логики (сервис стратегии)
	// Он будет обрабатывать входные данные, вызывать внешние сервисы,
	// вычислять DTI/PTI, потенциал, правила и т.д.
	strategyService := service.NewStrategyService(log)

	// 4. Создаём API-слой — handler
	// Handler принимает HTTP запросы, парсит JSON и вызывает service.
	h := handler.NewStrategyHandler(strategyService, log)

	// 5. Создаём HTTP-сервер
	// Внутри него:
	//   - chi router
	//   - middleware
	//   - регистрация маршрутов
	httpServer := server.NewHTTPServer(cfg, h, log)

	// Возвращаем полностью собранное приложение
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
