package domain

type StrategyOutput struct {
	GlobalID  string
	AppNumber string
	Decisions []ProductDecision
}
