package clients

import (
	"context"
	"strategy/internal/utils"

	"go.uber.org/zap"
)

type BKIClient interface {
	GetScore(ctx context.Context, entityID string) (int, error)
}

type StubBKIClient struct {
	log *utils.Logger
}

func NewStubBKIClient(log *utils.Logger) *StubBKIClient {
	return &StubBKIClient{log: log}
}

func (c *StubBKIClient) GetScore(ctx context.Context, entityID string) (int, error) {
	c.log.Info("calling BKI stub", zap.String("entityID", entityID))
	// Допустим, у клиента всегда хороший скоринг
	return 750, nil
}
