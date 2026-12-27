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

func GetCNY(ctx context.Context) (float64, error){
	client := &http.Client{
		Timeout: 5*time.Second,
	}

	endPoint := "https://iss.moex.com/iss/statistics/engines/currency/markets/selt/rates.json"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endPoint, nil)
	if err != nil{
		return 0, fmt.Errorf("build request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil{
		return 0, fmt.Errorf("moex: status %d", resp.StatusCode)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK{
		return 0, fmt.Errorf("moex: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil{
		return 0, fmt.Errorf("read body: %w", err)
	}

	cols := gjson.GetBytes(body, "wap_rates.columns").Array()
	idx := -1
	for i, c := range cols {
    	if c.String() == "price"{
			idx = i; break
		}
	}

	// idx_p - индекс цены валюты
	idx_p := strconv.Itoa(idx)

	// Номинал облигации
	data := gjson.GetBytes(body, "wap_rates.data").Array()
	for i, d := range data{
		if d.Array()[3].String() == "CNYRUB_TOM"{
			idx = i
		}
	}

	idx_s := strconv.Itoa(idx)

	price := gjson.GetBytes(body, "wap_rates.data."+idx_s+"."+idx_p)

	return price.Num, nil
}