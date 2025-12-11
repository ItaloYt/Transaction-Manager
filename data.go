package main

import "time"

type Transaction struct {
	Id string `json:"id" gorm:"column:id;primaryKey"`
	Amount float64 `json:"amount" gorm:"column:amount"`
	Category string `json:"category" gorm:"column:category"`
	Description string `json:"description" gorm:"column:description"`
	Date time.Time `json:"date" gorm:"column:date"`
	Type string `json:"type" gorm:"column:type"` // income or expense
	Tags []string `json:"tags" gorm:"column:tags;serializer:json"`
}

type Category struct {
	Name string `json:"name"`
	Color string `json:"color"`
	Icon string `json:"icon"`
}

type MonthData struct {
	Month string `json:"month"`
	Income float64 `json:"income"`
	Expenses float64 `json:"expenses"`
}

type Summary struct {
	TotalIncome float64 `json:"total_income"`
	TotalExpenses float64 `json:"total_expenses"`
	Balance float64 `json:"balance"`
	ByCategory map[string]float64 `json:"by_category"`
	MonthlyTrend []MonthData `json:"monthly_trend"`
}
