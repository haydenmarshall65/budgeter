package models

type HalfMonthlyIncomes []float64

type MonthlyIncomes struct {
	FirstHalf  HalfMonthlyIncomes
	SecondHalf HalfMonthlyIncomes
}
