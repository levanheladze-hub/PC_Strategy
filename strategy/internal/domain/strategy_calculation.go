package domain

import "time"

// StrategyCalculation — доменная модель для сохранения результата расчёта стратегии.
// Это НЕ бизнес-результат, а аудит / история / outbox
type StrategyCalculation struct {
	GlobalID     string
	AppNumber    string
	CalculatedAt time.Time
	ValidTill    time.Time // нужны изменения
	RequestJSON  []byte
	ResponseJSON []byte
}
