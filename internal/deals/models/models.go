package models

import "time"

type Deal struct {
	ID int
	Date time.Time
	AccountID int
	SecurityID int
	IsBuy bool
	Quantity float64
	Price float64
	Amount float64
	CurrencyID int
	TotalPrice float64
}