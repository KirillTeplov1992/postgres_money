package models

import "context"

type Security interface{
	GetSecurityPrice(ctx context.Context) error
	GetTicker() string
	GetName() string
	GetQuantity() int
	GetPrice() float64
	GetTotalPrice() float64
}