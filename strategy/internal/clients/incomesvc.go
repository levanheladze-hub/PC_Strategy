package clients

import (
	"context"
	"strategy/internal/utils"

	"go.uber.org/zap"
)

// IncomeClient возвращает данные о доходах клиента.
type IncomeClient interface {
	GetIncome(ctx context.Context, entityID string) (float64, error)
}

// StubIncomeClient — простая заглушка: всегда возвращает фиксированный доход.
type StubIncomeClient struct {
	log *utils.Logger
}

func NewStubIncomeClient(log *utils.Logger) *StubIncomeClient {
	return &StubIncomeClient{log: log}
}

func (c *StubIncomeClient) GetIncome(ctx context.Context, entityID string) (float64, error) {
	c.log.Info("calling IncomeService stub", zap.String("entityID", entityID))
	// Допустим, всегда 120000
	return 120000, nil
}
