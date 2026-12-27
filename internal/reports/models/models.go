package models

import (
	"time"
	"github.com/a-h/templ"
)


type Report struct{
	Month string`json:"month"`
	Incom float64`json:"incom"`
	Expense float64`json:"expense"`
	Profit float64`json:"profit"`
}


type FinalReport struct{
	Type string
	Amount float64
	Persent float64
}

type CategoryReport struct{
	Type string
	Amount float64
}

type RestMoney struct{
	Date time.Time`json:"date"`
	Amount float64 `json:"amount"`
}

type CategoryReportByMonth struct {
	Month string
	Incoms []CategoryReport
	Expenses []CategoryReport
}

type Dates struct{
	Title string
	Begin time.Time
	End time.Time
}

type TemplCategoryReport struct{
	Month string
	Incoms templ.Component
	Expenses templ.Component
}