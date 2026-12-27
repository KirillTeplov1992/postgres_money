package models

type SecurityIndustry struct{
	Industry string
	Amount float64
	Percent float64
}

type GreatTable struct{
	Name string
	Ticker string
	Invested float64
	CurrentValue float64
	Dividends float64
	Profit float64
	ReturnPCT float64
}