package models

import "testing"

func TestGetCNY(t *testing.T){
	res, err := GetCNY(t.Context())
	if err != nil{
		t.Errorf("Проблемы с получением цены валюты %v", err)
	}

	if res <= 5{
		t.Errorf("Что-то не то со значением %f", res)
	}
}