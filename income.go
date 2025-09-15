package main

import (
	"fmt"
	"haydenmarshall65/budgeter/models"
	"strconv"
	"strings"
)

func GetMonthlyHalfIncome(half string) models.HalfMonthlyIncomes {
	incomesHalf := make([]float64, 15)
	fmt.Printf("Please enter all the income you expect in the %v half of the month.\nWhen you are done, enter a blank row:\n$", half)
	for {
		var income string

		fmt.Scanln(&income)

		if strings.ToLower(income) == "" {
			break
		}
		incomeFloat, err := strconv.ParseFloat(income, 64)

		if err != nil {
			fmt.Println("Please enter a valid income, such as \"100.15\"")
		} else {
			incomesHalf = append(incomesHalf, incomeFloat)
		}
		fmt.Print("$")
	}

	return incomesHalf
}
