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

type GovBond struct{
	Name string
	Ticker string
	Industry string
	Price float64
	Quantity int
	TotalPrice float64
}

func (b *GovBond) GetSecurityPrice(ctx context.Context) error{
	client := &http.Client{
		Timeout: 5*time.Second,
	}

	endPoint := "https://iss.moex.com/iss/engines/stock/markets/bonds/boards/TQOB/securities.json"
	q := url.Values{}
	q.Set("iss.meta", "off")
	q.Set("securities", b.Ticker)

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

	cols := gjson.GetBytes(body, "securities.columns").Array()
	idx := -1
	for i, c := range cols {
    	if c.String() == "FACEVALUE"{
			idx = i; break
		}
	}

	// idx_n - индекс номинала облигации
	idx_n := strconv.Itoa(idx)
	
	// Номинал облигации
	FaceValue := gjson.GetBytes(body, "securities.data.0."+idx_n)
	if !FaceValue.Exists(){
		return fmt.Errorf("moex: no face value for %q", b.Ticker)
	}

	if FaceValue.Num == 0{
		return fmt.Errorf("moex: empty FACEVALUE for %q", b.Ticker)
	}

	cols = gjson.GetBytes(body, "marketdata.columns").Array()
	idx = -1
	for i, c := range cols {
    	if c.String() == "LAST"{
			idx = i; break
		}
	}

	// idx_p - индекс последней цены облигации
	idx_p := strconv.Itoa(idx)

	percent := gjson.GetBytes(body, "marketdata.data.0."+idx_p)
	if !percent.Exists(){
		return fmt.Errorf("moex: no percent for %q", b.Ticker)
	}

	if FaceValue.Num == 0{
		return fmt.Errorf("moex: empty LAST for %q", b.Ticker)
	}

	cols = gjson.GetBytes(body, "securities.columns").Array()
	idx = -1
	for i, c := range cols {
    	if c.String() == "ACCRUEDINT"{
			idx = i; break
		}
	}

	// idx_nkd - индекс купонного дохода
	idx_nkd := strconv.Itoa(idx)

	accuruedint := gjson.GetBytes(body, "securities.data.0."+idx_nkd)
	
	price := FaceValue.Num*percent.Num*0.01 + accuruedint.Num

	totalPrice := float64(b.Quantity)*price

	b.Price = price
	b.TotalPrice = totalPrice
		
	return nil
}

func(g GovBond) GetName() string{
	return g.Name
}

func(g GovBond) GetQuantity() int{
	return g.Quantity
}

func(g GovBond) GetPrice() float64{
	return g.Price
}

func(g GovBond) GetTotalPrice() float64{
	return g.TotalPrice
}

func(gb GovBond) GetTicker() string{
	return gb.Ticker
}