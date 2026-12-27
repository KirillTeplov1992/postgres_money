package models

import (
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestEndPoint(t *testing.T){
	client := &http.Client{
		Timeout: 5*time.Second,
	}

	endPoint := "https://iss.moex.com/iss/engines/stock/markets/shares/boards/TQBR/securities.json"
	q := url.Values{}
	q.Set("iss.meta", "off")
	q.Set("securities", "MTSS")

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, endPoint+"?"+q.Encode(), nil)
	if err != nil{
		t.Errorf("build request: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil{
		t.Errorf("moex: status %d", resp.StatusCode)
	}
}