package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"strategy/internal/clients"
	"strategy/internal/domain"
	"strategy/internal/repo"
	"strategy/internal/utils"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type StrategyService struct {
	log                *utils.Logger
	incomeClient       clients.IncomeClient
	featureStoreClient clients.FeatureStoreClient
	bkiClient          clients.BKIClient
	repo               repo.CalculationRepository
}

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

// Calculate — основной метод стратегии
func (s *StrategyService) Calculate(
	ctx context.Context,
	input domain.StrategyInput,
	rawRequest []byte,
) (*domain.StrategyOutput, error) {

	reqUUID := utils.UUIDFromContext(ctx)

	// === UUID GUARANTEE ===
	if input.GlobalID == "" {
		input.GlobalID = uuid.NewString()
		reqUUID = input.GlobalID
		ctx = utils.WithUUID(ctx, reqUUID)

		s.log.Info("UUID generated",
			zap.String("uuid", reqUUID),
		)
	}

	s.log.Info("StrategyService.Calculate started",
		zap.String("uuid", reqUUID),
		zap.String("appNumber", input.Application.AppNumber),
	)

	entityID := input.Application.EntityID

	// === external data ===
	income, err := s.incomeClient.GetIncome(ctx, entityID)
	if err != nil {
		s.log.Error("income client failed",
			zap.String("uuid", reqUUID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("income client: %w", err)
	}

	features, err := s.featureStoreClient.GetFeatures(ctx, entityID)
	if err != nil {
		s.log.Error("feature store client failed",
			zap.String("uuid", reqUUID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("feature store client: %w", err)
	}

	score, err := s.bkiClient.GetScore(ctx, entityID)
	if err != nil {
		s.log.Error("bki client failed",
			zap.String("uuid", reqUUID),
			zap.Error(err),
		)
		return nil, fmt.Errorf("bki client: %w", err)
	}

	s.log.Info("external data loaded",
		zap.String("uuid", reqUUID),
		zap.Float64("income", income),
		zap.Int("bkiScore", score),
		zap.Any("features", features),
	)

	// === result ===
	result := &domain.StrategyOutput{
		GlobalID:  reqUUID,
		AppNumber: input.Application.AppNumber,
	}

	// === decisions ===
	if input.Application.FlagSpecApp {
		result.Decisions = append(
			result.Decisions,
			s.evaluateMainProduct(input, income),
		)
	} else {
		for _, item := range input.ProductCatalog {
			result.Decisions = append(
				result.Decisions,
				s.evaluateCatalogProduct(input, income, item),
			)
		}
	}

	s.log.Info("StrategyService.Calculate finished",
		zap.String("uuid", reqUUID),
		zap.Int("decisionsCount", len(result.Decisions)),
	)

	// === save result (optional) ===
	if err := s.saveResult(ctx, input, *result, rawRequest); err != nil {
		s.log.Error("failed to save result",
			zap.String("uuid", reqUUID),
			zap.Error(err),
		)
	}

	return result, nil
}

// =====================
// PRODUCT CALCULATIONS
// =====================

// evaluateMainProduct — расчёт для главного продукта из заявки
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

// =====================
// SAVE RESULT
// =====================

func (s *StrategyService) saveResult(
	ctx context.Context,
	input domain.StrategyInput,
	output domain.StrategyOutput,
	rawRequest []byte,
) error {

	if s.repo == nil {
		s.log.Info("repo is nil, skip saving result",
			zap.String("uuid", input.GlobalID),
		)
		return nil
	}

	respJSON, err := json.Marshal(output)
	if err != nil {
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
		zap.String("uuid", input.GlobalID),
		zap.String("appNumber", calc.AppNumber),
	)

	return s.repo.SaveCalculation(ctx, calc)
}
