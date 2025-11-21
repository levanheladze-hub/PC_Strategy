package service

import (
	"context"

	"strategy/internal/domain"
	"strategy/internal/utils"

	"go.uber.org/zap"
)

type StrategyService struct {
	log *utils.Logger
}

func NewStrategyService(log *utils.Logger) *StrategyService {
	return &StrategyService{log: log}
}

func (s *StrategyService) Calculate(ctx context.Context, req domain.StrategyRequest) (map[string]interface{}, error) {
	s.log.Info("Service.Calculate started")

	// 1. лог входных данных
	s.log.Info("Incoming request parsed", zap.Any("application", req.Application))

	// 2. вызовы внешних сервисов (пока заглушка)
	s.log.Info("Calling IncomeService (stub)")
	s.log.Info("Calling FeatureStore (stub)")
	s.log.Info("Calling BKI Service (stub)")

	// 3. расчёт DTI/PTI (заглушка)
	s.log.Info("Performing DTI/PTI calculation")

	// 4. расчёт скоринга (заглушка)
	s.log.Info("Performing scoring calculation")

	// 5. формирование ответа
	s.log.Info("Forming response")

	res := map[string]interface{}{
		"status":  "ok",
		"message": "calculation skeleton ready",
	}

	s.log.Info("Service.Calculate finished")
	return res, nil
}
