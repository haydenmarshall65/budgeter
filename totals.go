package main

import (
	"haydenmarshall65/budgeter/models"
	"strings"
)

func GetBillsHalfTotal(half string, bills models.MonthlyBills) float64 {
	var total float64
	var halfMonthBills models.HalfMonthlyBills
	if strings.ToUpper(half) == "FIRST" {
		halfMonthBills = bills.FirstHalf
	} else if strings.ToUpper(half) == "SECOND" {
		halfMonthBills = bills.SecondHalf
	}

	for _, bill := range halfMonthBills.Bills {
		total += bill.Cost
	}
	return total
}

func GetIncomeHalfTotal(incomes []float64) float64 {
	var total float64

	for _, income := range incomes {
		total += income
	}

	return total
}
