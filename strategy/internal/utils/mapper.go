package utils

import (
	"strategy/internal/domain"
	"strategy/internal/dto"
)

func StrategyInputFromDTO(
	req dto.StrategyRequestDTO,
	uuid string, // из HTTP header
) domain.StrategyInput {

	body := req.Request

	input := domain.StrategyInput{
		GlobalID: uuid,
		Expense:  body.Expense,
	}

	// ===== APPLICATION =====
	input.Application = domain.Application{
		AppNumber:      body.Application.AppNumber,
		EntityID:       body.Application.EntityID,
		FlagSpecApp:    body.Application.FlagSpecApp,
		Amount:         body.Application.Amount,
		Currency:       body.Application.Currency,
		AskProductCode: body.Application.AskRequirements.AskProduct.AskProductCode,
		AskProductType: body.Application.AskRequirements.AskProduct.AskProductType,
		AskCreditTerm:  body.Application.AskRequirements.AskCreditPeriod,
	}

	// ===== PARTICIPANTS =====
	for _, p := range body.Participants.Participant {
		input.Participants = append(input.Participants, domain.Participant{
			IDEPK:  p.IDEPK,
			Income: p.Income,
		})
	}

	// ===== CATALOG =====
	for _, c := range body.ProductCatalog {
		input.ProductCatalog = append(input.ProductCatalog, domain.CatalogItem{
			ProductCode: c.ProductCode,
			ProductType: c.ProductType,
			MinTerm:     c.MinTerm,
			MaxTerm:     c.MaxTerm,
		})
	}

	return input
}

// маппим DOMAIN → DTO (ответ)
func StrategyOutputToDTO(out domain.StrategyOutput) dto.StrategyResponseDTO {
	return dto.StrategyResponseDTO{
		AppNumber: out.AppNumber,
		Decisions: mapDecisions(out.Decisions),
	}
}

// вспомогательная функция
func mapDecisions(decisions []domain.ProductDecision) []dto.ProductDecisionDTO {
	result := make([]dto.ProductDecisionDTO, 0, len(decisions))
	for _, d := range decisions {
		result = append(result, dto.ProductDecisionDTO{
			ProductCode: d.ProductCode,
			Approved:    d.Approved,
			DTI:         d.DTI,
			PTI:         d.PTI,
			Reason:      d.Reason,
		})
	}
	return result
}
