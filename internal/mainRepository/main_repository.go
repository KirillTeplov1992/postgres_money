package mainrepository

import (
	account "postgres_money/internal/account/repository"
	category "postgres_money/internal/category/repository"
	cs "postgres_money/internal/current_situatuion/repository"
	deals "postgres_money/internal/deals/repository"
	dividends "postgres_money/internal/dividends/repository"
	reports "postgres_money/internal/reports/repository"
	security "postgres_money/internal/securities/repository"
	transaction "postgres_money/internal/transaction/repository"
	"postgres_money/pkg/postgres"
)

type MainRepository struct{
	AccountRep *account.AccountRep
	CategoryRep *category.CategoryRep
	TransactionRep *transaction.TransactionRep
	ReportsRep *reports.ReportsRep
	SecurityRep *security.SecurityRep
	DealsRep *deals.DealsRep
	DividendsRep *dividends.DividendsRep
	CSRep *cs.CSRep
}

func NewMainRep(store *postgres.Store) *MainRepository{
	return &MainRepository{
		AccountRep: account.NewAccountRep(store),
		CategoryRep: category.NewCategoryRep(store),
		TransactionRep: transaction.NewTransactionRep(store),
		ReportsRep: reports.NewReportsRep(store),
		SecurityRep: security.NewSecurityRep(store),
		DealsRep: deals.NewDealsRep(store),
		DividendsRep: dividends.NewDividendsRep(store),
		CSRep: cs.NewCSRep(store),
	}
}