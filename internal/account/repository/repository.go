package repository

import (
	"context"
	"postgres_money/internal/account/models"
	"postgres_money/pkg/postgres"
)

type AccountRep struct{
	store *postgres.Store
}

func NewAccountRep(store *postgres.Store) *AccountRep{
	return &AccountRep{
		store: store,
	}
}

func (ar *AccountRep) GetAccounts() ([]*models.AccountData, error){
	stmt := `
	SELECT 
    A.id,
    A.name,
    ROUND(
        SUM(CASE WHEN C.is_income THEN T.amount ELSE 0 END) - 
        SUM(CASE WHEN NOT C.is_income THEN T.amount ELSE 0 END), 2
    ) AS amount
	FROM 
    	transactions AS T
	INNER JOIN 
    	accounts AS A ON T.account_id = A.id
	INNER JOIN 
    	categories AS C ON T.category_id = C.id
	GROUP BY 
    	A.id, 
    	A.name
	ORDER BY 
    	A.id;
`

	res, err := ar.store.DB.Query(context.Background(), stmt)
	if err != nil{
		return nil, err
	}
	
	var accountList []*models.AccountData

	for res.Next(){
		account := &models.AccountData{}
		err = res.Scan(&account.ID,
						&account.Name,
						&account.Amount)
		if err != nil{
			return nil, err
		}

		accountList = append(accountList, account)
	}

	return accountList, nil
}

func (ar *AccountRep) GetBalance() (*models.TotalBalance, error){
	stmt := `
		SELECT 
    		SUM(CASE WHEN C.is_income THEN T.amount ELSE 0 END) - 
    		SUM(CASE WHEN NOT C.is_income THEN T.amount ELSE 0 END) AS Profit
		FROM 
    		transactions AS T
		INNER JOIN 
    		categories AS C 
    			ON T.category_id = C.id;
`

	row := ar.store.DB.QueryRow(context.Background(), stmt)

	b := &models.TotalBalance{}

	err := row.Scan(&b.Balance)
	if err != nil{
		return nil, err
	}

	return b, nil
}

func (ar *AccountRep) GetAccountsList() ([]*models.Account, error){
	stmt := `
	SELECT
		id,
		name
	FROM
		accounts
	WHERE is_active`

	res, err := ar.store.DB.Query(context.Background(), stmt)
	if err != nil{
		return nil, err
	}

	var accList []*models.Account

	for res.Next(){
		acc := &models.Account{}
		err = res.Scan(&acc.ID, &acc.Name)
		if err != nil{
			return nil, err
		}

		accList = append(accList, acc)
	}

	return accList, nil
}

func (ar *AccountRep) GetAccountName(acc_id int) (*models.Account, error){
	stmt :=`
	SELECT 
		name
	FROM
		accounts
	WHERE
		id = $1
	`
	res := ar.store.DB.QueryRow(context.Background(), stmt, acc_id)
	
	account := &models.Account{}

	err := res.Scan(&account.Name)
	if err != nil{
		return nil, err
	}

	return account, nil
}

func (ar *AccountRep) GetAccountData(acc_id int) ([]*models.AccountTransaction, error){
	stmt := `
	SELECT
    	T.id,
    	T.date,
    	C.name,
    	T.amount,
		T.comment,
		C.is_income
	FROM
		transactions T
	INNER JOIN
		categories C
	ON
		T.category_id = C.id
	WHERE
		account_id = $1
	ORDER BY
		T.date DESC
	`
	res, err := ar.store.DB.Query(context.Background(), stmt, acc_id)
	if err != nil{
		return nil, err
	}

	var accDataList []*models.AccountTransaction

	for res.Next(){
		transaction := &models.AccountTransaction{}
		err = res.Scan(&transaction.ID,
						&transaction.Date,
						&transaction.Category,
						&transaction.Amount,
						&transaction.Comment,
						&transaction.Is_income)
		if err != nil{
			return nil, err
		}

		accDataList = append(accDataList, transaction)
	}

	return accDataList, nil
}
/*
func(ar *AccountRep) GetAccountBalance(acc_id int)(*models.AccountData, error){
	stmt := `
	SELECT 
		A.name,
    	ROUND(
        	SUM(CASE WHEN C.is_income THEN T.amount ELSE 0 END) - 
        	SUM(CASE WHEN NOT C.is_income THEN T.amount ELSE 0 END), 2
    	) AS amount
	FROM 
		transactions AS T
	INNER JOIN 
    	accounts AS A ON T.account_id = A.id
	INNER JOIN 
		categories AS C ON T.category_id = C.id
	WHERE
		A.id = $1
	GROUP BY 
    	A.name`
	
	
}*/
