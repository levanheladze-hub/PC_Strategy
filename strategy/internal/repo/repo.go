package repo

import (
	"context"

	"strategy/internal/domain"
)

// CalculationRepository — контракт репо-слоя
// для сохранения результатов расчёта стратегии.
//
// Реализация может быть:
// - Postgres
// - Oracle
// - Kafka / Outbox
// - Stub (для тестов)
type CalculationRepository interface {
	SaveCalculation(ctx context.Context, calc domain.StrategyCalculation) error
}
