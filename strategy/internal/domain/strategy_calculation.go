package domain

import "time"

// StrategyCalculation — доменная модель для сохранения результата расчёта стратегии.
// Это НЕ бизнес-результат, а аудит / история / outbox.
type StrategyCalculation struct {
	GlobalID  string
	AppNumber string
	IdEPK     string

	CalculatedAt time.Time

	RequestJSON  []byte
	ResponseJSON []byte
}
