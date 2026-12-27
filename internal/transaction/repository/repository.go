package repository

import (
	"context"
	"postgres_money/internal/transaction/models"
	"postgres_money/pkg/postgres"
)

type TransactionRep struct{
	store *postgres.Store
}

func NewTransactionRep(store *postgres.Store) *TransactionRep{
	return &TransactionRep{
		store: store,
	}
}

func (tr *TransactionRep) AddTransaction(transaction models.Transaction) error{
	stmt := `
	INSERT INTO transactions (
		date,
		account_id,
		category_id,
		amount,
		comment)
	VALUES (
		$1,
		$2,
		$3,
		$4,
		$5)
	`
	_, err := tr.store.DB.Exec(context.Background(), stmt,
									transaction.Date,
									transaction.AccountID,
									transaction.CategoryID,
									transaction.Amount,
									transaction.Comment)
	if err != nil{
		return err
	}

	return nil
}

func (tr *TransactionRep) GetTransaction(id int) (*models.GottenTransaction, error) {
	stmt :=`
	SELECT
		T.id
		,T.date
		,T.account_id
		,T.category_id
		,C.is_income
		,C.name
		,T.amount
		,T.comment
	FROM
		transactions AS T
	INNER JOIN
		categories AS C
		ON
			T.category_id = C.id
	WHERE
		T.id = $1`

	row := tr.store.DB.QueryRow(context.Background(), stmt, id)

	gTran := &models.GottenTransaction{}

	err := row.Scan(&gTran.ID,
					&gTran.Date,
					&gTran.AccountId,
					&gTran.CategoryID,
					&gTran.IsIncome,
					&gTran.CategoryName,
					&gTran.Amount,
					&gTran.Comment)
	if err != nil{
		return nil, err
	}

	return gTran, nil
}

func (tr *TransactionRep) UpdateTransaction (transaction models.Transaction) error{
	stmt :=`
	UPDATE
		transactions
	SET
		date = $1,
		account_id = $2,
		category_id = $3,
		amount = $4,
		comment = $5
	WHERE
		id = $6`

	_, err := tr.store.DB.Exec(context.Background(), stmt,
		 					transaction.Date,
							transaction.AccountID,
							transaction.CategoryID,
							transaction.Amount,
							transaction.Comment,
							transaction.ID)
	if err != nil{
		return err
	}

	return nil
}