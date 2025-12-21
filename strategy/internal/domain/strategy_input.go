package domain

type StrategyInput struct {
	GlobalID       string
	Application    Application
	Participants   []Participant
	Expense        float64
	ProductCatalog []CatalogItem
}
