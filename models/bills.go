package models

type Bill struct {
	Cost float64 `json:"cost"`
	Name string  `json:"name"`
}

type HalfMonthlyBills struct {
	Bills []Bill `json:"bills"`
}

type MonthlyBills struct {
	FirstHalf  HalfMonthlyBills `json:"first_half"`
	SecondHalf HalfMonthlyBills `json:"second_half"`
}
