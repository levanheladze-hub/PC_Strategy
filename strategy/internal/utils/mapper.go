package utils

import (
	"strategy/internal/domain"
	"strategy/internal/dto"
)

// маппим DTO → DOMAIN, используется в хэндлере
func StrategyInputFromDTO(req dto.StrategyRequestDTO) domain.StrategyInput {
	body := req.Body

	return domain.StrategyInput{
		GlobalID: req.Header.UUID,
		Application: domain.Application{
			AppNumber:      body.Application.AppNumber,
			EntityID:       body.Application.EntityId,
			FlagSpecApp:    body.Application.FlagSpecApp,
			Amount:         body.Application.Amount,
			Currency:       body.Application.Currency,
			AskProductCode: body.Application.AskRequirements.AskProduct.AskProductCode,
			AskProductType: body.Application.AskRequirements.AskProduct.AskProductType,
			AskCreditTerm:  body.Application.AskRequirements.AskCreditPeriod,
		},
		Participants:   mapParticipants(body.Participants),
		Expense:        body.Expense,
		ProductCatalog: mapCatalog(body.ProductCatalog),
	}
}

// Вспомогательные функции для маппинга DTO → DOMAIN
func mapParticipants(p dto.Participants) []domain.Participant {
	result := make([]domain.Participant, 0, len(p.Participant))
	for _, part := range p.Participant {
		result = append(result, domain.Participant{
			IDEPK:  part.IDEPK,
			Income: part.Income,
		})
	}
	return result
}

func mapCatalog(items []dto.CatalogItem) []domain.CatalogItem {
	result := make([]domain.CatalogItem, 0, len(items))
	for _, item := range items {
		result = append(result, domain.CatalogItem{
			ProductCode: item.ProductCode,
			ProductType: item.ProductType,
			MinTerm:     item.MinTerm,
			MaxTerm:     item.MaxTerm,
		})
	}
	return result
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
