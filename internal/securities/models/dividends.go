package models

import (
	"io"
	"net/http"

	"github.com/tidwall/gjson"
)

type Dividend struct{
	Ticker string
	Code string
	Date string
	Amount float64
	Currency string
}

func GetDividends(ticker string) []Dividend{
	url := "https://iss.moex.com/iss/securities/"+ticker+"/dividends.json"

	res, err := http.Get(url)
	if err != nil{
		panic(err)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil{
		panic(err)
	}

	result := gjson.Get(string(body), "dividends.data")

	var dividends []Dividend

	for _, div := range result.Array(){
		dividends = append(dividends, Dividend{
			Ticker: div.Get("0").Str,
			Code: div.Get("1").Str,
			Date: div.Get("2").Str,
			Amount: div.Get("3").Float(),
			Currency: div.Get("4").Str,
		})
	}

	return dividends	
}