package models

import (
	"testing"
)

func TestGetSecurityPrice(t *testing.T){
	bond := &CNYBond{
		Name: "Роснефть",
		Ticker: "ru000a1057s2",
		Industry: "Нефть",
		Quantity: 1,
	}

	err := bond.GetSecurityPrice(t.Context())
	if err != nil{
		t.Errorf("Ошибка при получении цены облигации %v", err)
	}

	res := bond.GetTotalPrice()
	if res <= 900{
		t.Errorf("%f", res)
	}
}