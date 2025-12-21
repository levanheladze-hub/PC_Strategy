package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strategy/internal/repo"
	"time"

	"strategy/internal/clients"
	"strategy/internal/domain"
	"strategy/internal/utils"

	"go.uber.org/zap"
)

type StrategyService struct {
	log                *utils.Logger
	incomeClient       clients.IncomeClient
	featureStoreClient clients.FeatureStoreClient
	bkiClient          clients.BKIClient
	repo               repo.CalculationRepository // может быть nil пока нет реализации
}

// NewStrategyService — конструктор с внедрением зависимостей.
// Для реального продакшена сюда будем передавать реальные клиенты и репо.
// Пока в app.go мы можем подложить заглушки.
func NewStrategyService(
	log *utils.Logger,
	income clients.IncomeClient,
	featureStoreClient clients.FeatureStoreClient,
	bki clients.BKIClient,
	r repo.CalculationRepository,
) *StrategyService {
	return &StrategyService{
		log:                log,
		incomeClient:       income,
		featureStoreClient: featureStoreClient,
		bkiClient:          bki,
		repo:               r,
	}
}

// Calculate — основной метод стратегии.
// 1. Получает внешние данные
// 2. Считает DTI/PTI
// 3. Формирует решение по продуктам
// 4. Отдаёт результат наверх и (опционально) сохраняет в репо
func (s *StrategyService) Calculate(
	ctx context.Context,
	input domain.StrategyInput,
	rawRequest []byte, // ⬅️ оригинальный JSON (понадобится дальше)
) (*domain.StrategyOutput, error) {

	s.log.Info("StrategyService.Calculate started",
		zap.String("appNumber", input.Application.AppNumber),
	)

	entityID := input.Application.EntityID

	// 1. Получаем данные из внешних систем
	income, err := s.incomeClient.GetIncome(ctx, entityID)
	if err != nil {
		s.log.Error("income client failed", zap.Error(err))
		return nil, fmt.Errorf("income client: %w", err)
	}

	features, err := s.featureStoreClient.GetFeatures(ctx, entityID)
	if err != nil {
		s.log.Error("feature store client failed", zap.Error(err))
		return nil, fmt.Errorf("feature store client: %w", err)
	}

	score, err := s.bkiClient.GetScore(ctx, entityID)
	if err != nil {
		s.log.Error("bki client failed", zap.Error(err))
		return nil, fmt.Errorf("bki client: %w", err)
	}

	s.log.Info("external data loaded",
		zap.Float64("income", income),
		zap.Int("bkiScore", score),
		zap.Any("features", features),
	)

	// 2. Формируем результат
	result := &domain.StrategyOutput{
		AppNumber: input.Application.AppNumber,
	}

	// 3. Считаем решения
	if input.Application.FlagSpecApp {
		decision := s.evaluateMainProduct(input, income)
		result.Decisions = append(result.Decisions, decision)
	} else {
		for _, item := range input.ProductCatalog {
			decision := s.evaluateCatalogProduct(input, income, item)
			result.Decisions = append(result.Decisions, decision)
		}
	}

	s.log.Info("StrategyService.Calculate finished",
		zap.Int("decisionsCount", len(result.Decisions)),
	)

	return result, nil
}

// evaluateProduct — расчёт для главного продукта из заявки
func (s *StrategyService) evaluateMainProduct(
	input domain.StrategyInput,
	income float64,
) domain.ProductDecision {

	newPayment := input.Application.Amount / float64(input.Application.AskCreditTerm)

	dti := CalcDTI(income, input.Expense, newPayment)
	pti := CalcPTI(income, newPayment)

	approved := dti < 0.6 && pti < 0.4
	reason := "approved by stub rule"
	if !approved {
		reason = "declined by stub rule (DTI/PTI)"
	}

	return domain.ProductDecision{
		ProductCode: input.Application.AskProductCode,
		Approved:    approved,
		DTI:         dti,
		PTI:         pti,
		Reason:      reason,
	}
}

// evaluateCatalogProduct — расчёт для продукта из каталога
func (s *StrategyService) evaluateCatalogProduct(
	input domain.StrategyInput,
	income float64,
	item domain.CatalogItem,
) domain.ProductDecision {

	newPayment := input.Application.Amount / float64(item.MaxTerm)

	dti := CalcDTI(income, input.Expense, newPayment)
	pti := CalcPTI(income, newPayment)

	approved := dti < 0.6 && pti < 0.4
	reason := "approved by stub rule"
	if !approved {
		reason = "declined by stub rule (DTI/PTI)"
	}

	return domain.ProductDecision{
		ProductCode: item.ProductCode,
		Approved:    approved,
		DTI:         dti,
		PTI:         pti,
		Reason:      reason,
	}
}

// saveResult — отдельный метод, который передаёт результат в репо-слой
func (s *StrategyService) saveResult(
	ctx context.Context,
	input domain.StrategyInput,
	output domain.StrategyOutput,
	rawRequest []byte,
) error {

	if s.repo == nil {
		s.log.Info("repo is nil, skip saving result")
		return nil
	}

	respJSON, err := json.Marshal(output)
	if err != nil {
		s.log.Error("failed to marshal response", zap.Error(err))
		return err
	}

	calc := domain.StrategyCalculation{
		GlobalID:     input.GlobalID,
		AppNumber:    input.Application.AppNumber,
		CalculatedAt: time.Now(),
		RequestJSON:  rawRequest,
		ResponseJSON: respJSON,
	}

	s.log.Info("saving calculation",
		zap.String("appNumber", calc.AppNumber),
	)

	return s.repo.SaveCalculation(ctx, calc)
}
