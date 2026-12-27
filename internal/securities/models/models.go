package models

type SecurityStruct struct{
	ID int
	Name string
	Ticker string
	TypeOfSecurity string
	Industry string
	Quantity int
	Price float64
	TotalPrice float64
	InPortfolio bool
}
