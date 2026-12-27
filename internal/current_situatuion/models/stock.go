package models

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/tidwall/gjson"
)

type Stock struct{
	Name string
	Ticker string
	Industry string
	Quantity int
	Price float64
	TotalPrice float64
}

func (s *Stock) GetSecurityPrice(ctx context.Context) error{
	client := &http.Client{
		Timeout: 5*time.Second,
	}

	endPoint := "https://iss.moex.com/iss/engines/stock/markets/shares/boards/TQBR/securities.json"

	q := url.Values{}
	q.Set("iss.meta", "off")
	q.Set("securities", s.Ticker)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endPoint+"?"+q.Encode(), nil)
	if err != nil{
		return fmt.Errorf("build request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil{
		return fmt.Errorf("moex: status %d", resp.StatusCode)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK{
		return fmt.Errorf("moex: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil{
		return fmt.Errorf("read body: %w", err)
	}

	cols := gjson.GetBytes(body, "marketdata.columns").Array()
	idx := -1
	for i, c := range cols {
    	if c.String() == "LAST"{
			idx = i; break
		}
	}

	idx_s := strconv.Itoa(idx)
	
	price := gjson.GetBytes(body, "marketdata.data.0."+idx_s)
	if !price.Exists(){
		return fmt.Errorf("moex: no price for %q", s.Ticker)
	}

	if price.Num == 0{
		return fmt.Errorf("moex: empty LAST for %q", s.Ticker)
	}

	totalPrice := float64(s.Quantity)*price.Num

	s.Price = price.Num
	s.TotalPrice = totalPrice

	return nil
}

func(s Stock) GetName() string{
	return s.Name
}

func(s Stock) GetQuantity() int{
	return s.Quantity
}

func(s Stock) GetPrice() float64{
	return s.Price
}

func(s Stock) GetTotalPrice() float64{
	return s.TotalPrice
}

func(s Stock) GetTicker() string{
	return s.Ticker
}