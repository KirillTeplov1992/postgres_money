package repository

import (
	"context"
	"postgres_money/internal/dividends/models"
	"postgres_money/pkg/postgres"
)

type DividendsRep struct{
	store *postgres.Store
}

func NewDividendsRep(store *postgres.Store) *DividendsRep{
	return &DividendsRep{
		store: store,
	}
}

func (dr *DividendsRep) GetTickers() ([]string, error){
	stmt := `
	SELECT
		ticker
	FROM
		securities
	WHERE
		length(ticker)>1 and length(ticker)<6`

	res, err := dr.store.DB.Query(context.Background(), stmt)
	if err != nil{
		return nil, err
	}

	var tickres []string

	for res.Next(){
		var ticker string
		err = res.Scan(&ticker)
		if err != nil{
			return nil, err
		}
		
		tickres = append(tickres, ticker)
	}

	return tickres, nil
}

func (dr *DividendsRep) AddDividends(div models.Dividend) error{
	stmt := `
	INSERT INTO dividends (
		ticker,
		code,
		date,
		amount,
		currency)
	VALUES (
		$1,
		$2,
		$3,
		$4,
		$5)`

	_, err := dr.store.DB.Exec(context.Background(), stmt,
								div.Ticker,
								div.Code,
								div.Date,
								div.Amount,
								div.Currency)
	if err != nil {
		return err
	}

	return nil
}

func (dr *DividendsRep) CleanTable() error{
	stmt := `TRUNCATE TABLE dividends RESTART IDENTITY`

	_, err := dr.store.DB.Exec(context.Background(), stmt)
	if err != nil{
		return err
	}

	return nil
}