package models

import "time"

type GottenDeal struct{
	ID int
	Date time.Time
	SecurityID int
	Name string
	IsBuy bool
	Quantity int
	Price float64
}

type DealTable struct{
	ID int
	Date time.Time
	Name string
	IsBuy bool
	Quantity int
	Price float64
}