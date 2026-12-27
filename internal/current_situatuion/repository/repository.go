package repository

import (
	"context"
	csm "postgres_money/internal/current_situatuion/models"
	"postgres_money/pkg/postgres"
)

type CSRep struct{
	store *postgres.Store
}

func NewCSRep(store *postgres.Store) *CSRep{
	return &CSRep{
		store: store,
	}
}

func(cs *CSRep) SaveStock(ctx context.Context, security csm.Security) error{
	stmt := `
	UPDATE current_situation 
	SET	
		price = $1,
		quantity = $2,
		amount = $3
	WHERE
		ticker = $4`
	
	_, err := cs.store.DB.Exec(ctx, stmt,
									security.GetPrice(),
									security.GetQuantity(),
									security.GetTotalPrice(),
									security.GetTicker())
	if err != nil{
		return err
	}

	return nil
}

func(cs *CSRep) GetTickers()([]string, error){
	stmt := `
	SELECT
		ticker
	FROM
		securities
	WHERE
		length(ticker)>1 and length(ticker)<6`

	res, err := cs.store.DB.Query(context.Background(), stmt)
	if err != nil{
		return nil, err
	}

	var tickers []string

	for res.Next(){
		var ticker string
		err := res.Scan(&ticker)
		if err != nil{
			return nil, err
		}

		tickers = append(tickers, ticker)
	}

	return tickers, nil
}

func(cs *CSRep) GetBalance() (*float64, error){
	stmt := `
	select
		sum(cs.amount) 
	from
		current_situation cs;`

	res := cs.store.DB.QueryRow(context.Background(), stmt)

	var amount *float64

	if err := res.Scan(&amount); err != nil{
		return nil, err
	}


	return amount, nil
}

func(cs *CSRep) GetIndustries()([]*csm.SecurityIndustry, error){
	stmt := `
	WITH t AS (
    SELECT
        cs.industry AS industry,
        SUM(cs.amount) AS amount
    FROM current_situation cs
    GROUP BY cs.industry
	)
	SELECT
    	t.industry,
    	t.amount,
    	ROUND(t.amount * 100.0 / SUM(t.amount) OVER (), 2) AS percent
	FROM t
	ORDER BY percent DESC;`

	res, err := cs.store.DB.Query(context.Background(), stmt)
	if err != nil{
		return nil, err
	}

	var industries []*csm.SecurityIndustry

	for res.Next(){
		industry := &csm.SecurityIndustry{}

		err := res.Scan(
			&industry.Industry,
			&industry.Amount,
			&industry.Percent,
		)
		if err != nil{
			return nil, err
		}

		industries = append(industries, industry)
	}

	return industries, nil
}

func(cs *CSRep) GetGreatTable()([]*csm.GreatTable, error){
	stmt := `
	WITH tl AS (
		SELECT d.date, s.ticker, d.quantity,
			SUM(d.quantity) OVER (
			PARTITION BY s.ticker ORDER BY d.date, d.id
			) AS tq
		FROM deals d
		JOIN securities s ON d.security_id = s.id
		WHERE length(s.ticker) BETWEEN 3 AND 5
	),
	div AS (
		SELECT d.ticker,
			SUM(d.amount * tl.tq) AS dividend
		FROM dividends d
		JOIN LATERAL (
		SELECT tq FROM tl
		WHERE ticker = d.ticker AND date < d.date
		ORDER BY date DESC LIMIT 1
		) tl ON true
		GROUP BY d.ticker
	)
	SELECT
		s.name,
		s.ticker,
		SUM(d.amount) AS invested,
		cs.amount AS current_value,
		div.dividend AS dividend,
		cs.amount + div.dividend - SUM(d.amount) AS profit,
		(cs.amount + div.dividend - SUM(d.amount))
		/ SUM(d.amount) * 100 AS return_pct
	FROM deals d
	JOIN securities s ON d.security_id = s.id
	JOIN current_situation cs ON s.ticker = cs.ticker
	JOIN div ON s.ticker = div.ticker
	WHERE length(s.ticker) BETWEEN 3 AND 5
	GROUP BY s.ticker, s.name, cs.amount, div.dividend;`

	res, err := cs.store.DB.Query(context.Background(), stmt)
	if err != nil{
		return nil, err
	}

	var greatTable []*csm.GreatTable

	for res.Next(){
		gt := &csm.GreatTable{}

		if err := res.Scan(
			&gt.Name,
			&gt.Ticker,
			&gt.Invested,
			&gt.CurrentValue,
			&gt.Dividends,
			&gt.Profit,
			&gt.ReturnPCT,
		); err != nil{
			return nil, err
		}

		greatTable = append(greatTable, gt)
		
	}

	return greatTable, nil
}
