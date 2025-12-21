package dto

type StrategyResponseDTO struct {
	AppNumber string               `json:"appNumber"`
	Decisions []ProductDecisionDTO `json:"decisions"`
}

type ProductDecisionDTO struct {
	ProductCode string  `json:"productCode"`
	Approved    bool    `json:"approved"`
	DTI         float64 `json:"dti"`
	PTI         float64 `json:"pti"`
	Reason      string  `json:"reason"`
}
