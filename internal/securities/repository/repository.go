package repository

import (
	"context"
	"postgres_money/pkg/postgres"
	"postgres_money/internal/securities/models"
)


type SecurityRep struct{
	store *postgres.Store
}

func NewSecurityRep(store *postgres.Store) *SecurityRep{
	return &SecurityRep{
		store: store,
	}
}

func (sr *SecurityRep) GetStocks() ([]*models.MainTable, error){
	stmt := `
	WITH purchases AS (
    	SELECT
			S.id AS ID,
        	S.name AS Name,
        	SUM(D.quantity) AS Quantity,
        	ROUND(SUM(D.total_price)::NUMERIC, 2) AS Amount
    	FROM deals AS D
    	JOIN securities AS S ON D.security_id = S.id
    	WHERE D.is_buy
    	GROUP BY S.name, S.id
	),
	sales AS (
    	SELECT
			S.id AS ID,
        	S.name AS Name,
        	SUM(D.quantity) AS Quantity,
        	ROUND(SUM(D.total_price)::NUMERIC, 2) AS Amount
    	FROM deals AS D
    	JOIN securities AS S ON D.security_id = S.id
    	WHERE NOT D.is_buy
    	GROUP BY S.name, S.id
	)
	SELECT
		COALESCE(P.ID, S.ID) AS ID,
    	COALESCE(P.Name, S.Name) AS Name,
    	COALESCE(P.Quantity, 0) - COALESCE(S.Quantity, 0) AS Quantity_Difference,
    	COALESCE(P.Amount, 0) - COALESCE(S.Amount, 0) AS Amount_Difference
	FROM purchases AS P
	FULL OUTER JOIN sales AS S ON P.Name = S.Name
	ORDER BY Name;`
	
	res, err := sr.store.DB.Query(context.Background(), stmt)
	if err != nil{
		return nil, err
	}

	var securityList []*models.MainTable

	for res.Next(){
		sequrity := &models.MainTable{}
		err = res.Scan(&sequrity.ID,
						&sequrity.Name,
						&sequrity.Quantity,
						&sequrity.Amount)
		if err != nil{
			return nil, err
		}

		securityList = append(securityList, sequrity)
	}

	return securityList, err
}

func (sr *SecurityRep) GetSecurities() ([]*models.SecurityStruct, error){
	stmt := `
	SELECT
		id,
		name
	FROM
		securities`
	
	res, err := sr.store.DB.Query(context.Background(), stmt)
	if err != nil{
		return nil, err
	}

	var securitis []*models.SecurityStruct

	for res.Next(){
		sec := &models.SecurityStruct{}
		err = res.Scan(&sec.ID,
					&sec.Name)
		if err != nil{
			return nil, err
		}

		securitis = append(securitis, sec)
	}

	return securitis, nil
}

func(sr *SecurityRep) AddSecurity(sec models.SecurityStruct) error{
	stmt := `
	INSERT INTO securities (
		name,
		ticker,
		type_of_security,
		industry,
		in_portfolio)
	VALUES (
		$1,
		$2,
		$3,
		$4,
		$5)`

	_, err := sr.store.DB.Exec(
		context.Background(),
		stmt,
		sec.Name,
		sec.Ticker,
		sec.TypeOfSecurity,
		sec.Industry,
		sec.InPortfolio,
	)
	if err != nil{
		return err
	}

	return nil
}
