package repository

import (
	"context"
	"postgres_money/internal/deals/models"
	"postgres_money/pkg/postgres"
)

type DealsRep struct{
	store *postgres.Store
}

func NewDealsRep(store *postgres.Store) *DealsRep{
	return &DealsRep{
		store: store,
	}
}

func (dr *DealsRep) GetSecurity(id int) ([]*models.DealTable, error){
	stmt := `
	SELECT
		D.id
		,D.date
		,S.name
		,D.is_buy
		,D.quantity
		,D.price
	FROM
		deals AS D
	INNER JOIN
		securities AS S
		ON
			D.security_id = S.id
	WHERE
		s.id = $1
	ORDER BY
		D.date`

	res, err := dr.store.DB.Query(context.Background(), stmt, id)
	if err != nil{
		return nil, err
	}

	var deals []*models.DealTable

	for res.Next(){
		deal := &models.DealTable{}
		err = res.Scan(&deal.ID,
						&deal.Date,
						&deal.Name,
						&deal.IsBuy,
						&deal.Quantity,
						&deal.Price)
		if err != nil{
			return nil, err
		}

		deals = append(deals, deal)
	}

	return deals, nil
}

func (dr *DealsRep) AddDeal (deal models.Deal) error{
	stmt := `
	INSERT INTO deals (
		date,
		account_id,
		security_id,
		is_buy,
		quantity,
		price,
		amount,
		currency_id,
		total_price)
	VALUES (
		$1,
		$2,
		$3,
		$4,
		$5,
		$6,
		$7,
		$8,
		$9)
	`

	_, err := dr.store.DB.Exec(context.Background(), stmt,
									deal.Date,
									deal.AccountID,
									deal.SecurityID,
									deal.IsBuy,
									deal.Quantity,
									deal.Price,
									deal.Amount,
									deal.CurrencyID,
									deal.TotalPrice)
	if err != nil{
		return err
	}

	return nil
}

func (dr *DealsRep) GetDeal(id int) (*models.GottenDeal, error){
	stmt := `
	SELECT
		D.id,
		D.date,
		D.security_id,
		S.name,
		D.is_buy,
		D.quantity,
		D.price
	FROM
		deals AS D
	INNER JOIN
		securities AS S
		ON
			D.security_id = S.id
	WHERE
		D.id = $1`

	row := dr.store.DB.QueryRow(context.Background(), stmt, id)

	gd := &models.GottenDeal{}

	err := row.Scan(&gd.ID,
					&gd.Date,
					&gd.SecurityID,
					&gd.Name,
					&gd.IsBuy,
					&gd.Quantity,
					&gd.Price)
		if err != nil{
			return nil, err
		}

		return gd, nil
}

func (dr *DealsRep) ChangeDeal (deal models.Deal) error{
	stmt := `
	UPDATE
		deals
	SET
		date = $1,
		account_id = $2,
		security_id = $3,
		is_buy = $4,
		quantity = $5,
		price = $6,
		amount = $7,
		currency_id = $8,
		total_price = $9
	WHERE
		id = $10`

	_, err := dr.store.DB.Exec(context.Background(), stmt,
		 					deal.Date,
							deal.AccountID,
							deal.SecurityID,
							deal.IsBuy,
							deal.Quantity,
							deal.Price,
							deal.Amount,
							deal.CurrencyID,
							deal.TotalPrice,
							deal.ID)
	if err != nil{
		return err
	}

	return nil
}