package domain

type Application struct {
	AppNumber   string
	EntityID    string
	FlagSpecApp bool
	Amount      float64
	Currency    string

	AskProductCode string
	AskProductType int
	AskCreditTerm  int
}
