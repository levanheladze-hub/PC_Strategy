package service

// CalcDTI считает DTI = (текущие расходы + платёж по новому кредиту) / доход
func CalcDTI(income, currentExpenses, newPayment float64) float64 {
	if income <= 0 {
		return 1 // считаем, что клиент перегружен
	}
	return (currentExpenses + newPayment) / income
}

// CalcPTI считает PTI = платёж по новому кредиту / доход
func CalcPTI(income, newPayment float64) float64 {
	if income <= 0 {
		return 1
	}
	return newPayment / income
}
