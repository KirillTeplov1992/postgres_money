package models

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/tidwall/gjson"
)

type Fond struct{
	Name string
	Ticker string
	Industry string
	Price float64
	Quantity int
	TotalPrice float64
}

func (f *Fond) GetSecurityPrice(ctx context.Context) error{
	client := &http.Client{
		Timeout: 5*time.Second,
	}

	endPoint := "https://iss.moex.com/iss/engines/stock/markets/shares/securities/"+f.Ticker+".json"

	/*q := url.Values{}
	q.Set("iss.meta", "off")
	q.Set("securities", f.Ticker)*/

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endPoint, nil)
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
    	if c.String() == "MARKETPRICE"{
			idx = i; break
		}
	}

	idx_s := strconv.Itoa(idx)
	
	price := gjson.GetBytes(body, "marketdata.data.0."+idx_s)
	if !price.Exists(){
		return fmt.Errorf("moex: no price for %q", f.Ticker)
	}

	if price.Num == 0{
		return fmt.Errorf("moex: empty MARKETPRICE for %q", f.Ticker)
	}

	totalPrice := float64(f.Quantity)*price.Num

	f.Price = price.Num
	f.TotalPrice = totalPrice

	return nil
}

func(f *Fond) GetName() string{
	return f.Name
}

func(f *Fond) GetQuantity() int{
	return f.Quantity
}

func(f *Fond) GetPrice() float64{
	return f.Price
}

func(f *Fond) GetTotalPrice() float64{
	return f.TotalPrice
}

func(f *Fond) GetTicker() string{
	return f.Ticker
}