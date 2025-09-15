package main

import (
	"encoding/json"
	"fmt"
	"haydenmarshall65/budgeter/models"
	"os"
)

func main() {
	filepath := "bills.json"
	billsByteData, err := os.ReadFile(filepath)

	if err != nil {
		panic(err)
	}

	var bills models.MonthlyBills
	json.Unmarshal(billsByteData, &bills)

	incomesFirstHalf := GetMonthlyHalfIncome("first")
	incomesSecondHalf := GetMonthlyHalfIncome("second")

	incomesFirstHalfTotal := GetIncomeHalfTotal(incomesFirstHalf)
	incomesSecondHalfTotal := GetIncomeHalfTotal(incomesSecondHalf)
	billsFirstHalfTotal := GetBillsHalfTotal("first", bills)
	billsSecondHalfTotal := GetBillsHalfTotal("second", bills)

	fmt.Printf("Income in first half: $%.2f. Bills in first half: $%.2f.\n", incomesFirstHalfTotal, billsFirstHalfTotal)
	fmt.Printf("Income in second half: $%.2f. Bills in second half: $%.2f.\n", incomesSecondHalfTotal, billsSecondHalfTotal)

	var incomes models.MonthlyIncomes
	incomes.FirstHalf = incomesFirstHalf
	incomes.SecondHalf = incomesSecondHalf

	PrintReceipt(incomes, bills)
}
