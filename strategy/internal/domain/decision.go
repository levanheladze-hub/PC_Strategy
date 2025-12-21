package domain

type ProductDecision struct {
	ProductCode string
	Approved    bool
	DTI         float64
	PTI         float64
	Reason      string
}
