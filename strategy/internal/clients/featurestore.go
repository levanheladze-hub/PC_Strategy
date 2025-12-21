package clients

import (
	"context"
	"strategy/internal/utils"

	"go.uber.org/zap"
)

type FeatureStoreClient interface {
	GetFeatures(ctx context.Context, entityID string) (map[string]float64, error)
}

type StubFeatureStoreClient struct {
	log *utils.Logger
}

func NewStubFeatureStoreClient(log *utils.Logger) *StubFeatureStoreClient {
	return &StubFeatureStoreClient{log: log}
}

func (c *StubFeatureStoreClient) GetFeatures(ctx context.Context, entityID string) (map[string]float64, error) {
	c.log.Info("calling FeatureStore stub", zap.String("entityID", entityID))
	// Просто вернём набор признаков-заглушек
	return map[string]float64{
		"score_dti": 0.3,
		"score_pti": 0.25,
	}, nil
}
