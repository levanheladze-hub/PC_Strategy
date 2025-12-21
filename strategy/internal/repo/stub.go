package repo

import (
	"context"
	"strategy/internal/domain"
)

type StubCalculationRepository struct{}

func NewStubCalculationRepository() *StubCalculationRepository {
	return &StubCalculationRepository{}
}

func (r *StubCalculationRepository) SaveCalculation(
	ctx context.Context,
	calc domain.StrategyCalculation,
) error {
	return nil
}
