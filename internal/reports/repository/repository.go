package repository

import (
	"context"
	"postgres_money/internal/reports/models"
	"postgres_money/pkg/postgres"
)

type ReportsRep struct{
	store *postgres.Store
}

func NewReportsRep(store *postgres.Store) *ReportsRep{
	return &ReportsRep{
		store: store,
	}
}

func (rr *ReportsRep) Report(beginDate, endDate string) ([]*models.Report, error){
	stmt := `
		SELECT
    		to_char(T.date, 'YYYY-MM') AS year_month,
    		SUM(CASE WHEN C.is_income THEN T.amount ELSE 0 END) AS incom,
    		SUM(CASE WHEN not C.is_income THEN T.amount ELSE 0 END) AS expense,
    		SUM(CASE WHEN C.is_income THEN T.amount ELSE 0 END) - 
    		SUM(CASE WHEN not C.is_income THEN T.amount ELSE 0 END) AS profit
		FROM
    		transactions T
		INNER JOIN
    		categories C ON T.category_id = C.id
		WHERE
    		T.date >= $1
    		AND T.date <= $2
    		AND C.is_public = true
		GROUP BY
	    	year_month
		ORDER BY
    		year_month ASC;
`
	
	res, err :=rr.store.DB.Query(context.Background(),stmt,
									beginDate,
									endDate)
	if err != nil{
		return nil, err
	}

	var reps []*models.Report

	for res.Next(){
		month := &models.Report{}

		err = res.Scan(&month.Month,
			&month.Incom,
			&month.Expense,
			&month.Profit)

		if err != nil{
			return nil, err
		}

		reps = append(reps, month)
	}

	return reps, nil
}

func (rr *ReportsRep) GetFinalReport(beginDate, endDate string) ([]*models.FinalReport, error){
	stmt := `
	WITH summary AS (
    	SELECT
        	-- Используем COALESCE, чтобы вместо NULL получить 0, если транзакций нет
        	COALESCE(SUM(CASE WHEN c.is_income THEN t.amount END), 0) AS total_income,
        	COALESCE(SUM(CASE WHEN not c.is_income THEN t.amount END), 0) AS total_expense
    	FROM
        	transactions AS t
    	INNER JOIN
        	categories AS c ON t.category_id = c.id
    	WHERE
        	t.date >= $1
       		AND t.date <= $2
        	AND c.is_public = true
	)
	SELECT 
    	-- 1 AS num, --
    	'Суммарный доход за период:' AS type,
    	total_income AS amount,
    	100.00 AS percent
	FROM summary

	UNION ALL

	SELECT 
    	-- 2 AS num, --
    	'Суммарный расход за период:' AS type,
    	total_expense AS amount,
    	-- Защита от деления на ноль: если доход 0, то и процент 0
    	ROUND(CASE WHEN total_income > 0 THEN (total_expense / total_income) * 100 ELSE 0 END, 2) AS percent
	FROM summary

	UNION ALL

	SELECT 
    	-- 3 AS num, --
    	'Прибыль за период:' AS type,
    	ROUND(total_income - total_expense, 2) AS amount,
    	ROUND(CASE WHEN total_income > 0 THEN ((total_income - total_expense) / total_income) * 100 ELSE 0 END, 2) AS percent
	FROM summary;
	-- ORDER BY num ASC;--
`

	res, err :=rr.store.DB.Query(context.Background(), stmt,
		beginDate,
		endDate)
	if err != nil{
		return nil, err
	}

	var freps []*models.FinalReport

	for res.Next(){
		frep := &models.FinalReport{}

		err = res.Scan(&frep.Type,
					&frep.Amount,
					&frep.Persent)

		if err != nil{
			return nil, err
		}

		freps = append(freps, frep)		
	}
	return freps, nil
}

func (rr *ReportsRep) GetIncoms(beginDate, endDate string) ([]*models.CategoryReport, error){
	stmt := `
	SELECT
    	c.name,
    	SUM(t.amount) AS total_amount -- Добавили понятный алиас и указали таблицу t.amount
	FROM
    	transactions AS t
	INNER JOIN
    	categories AS c ON t.category_id = c.id
	WHERE
    	t.date >= $1
    	AND t.date <= $2
    	AND c.is_income
    	AND c.is_public = true
	GROUP BY
    	c.name
	ORDER BY
    	total_amount DESC; -- Используем алиас для сортировки (так чище)
`

	res, err :=rr.store.DB.Query(context.Background(),stmt,
		beginDate,
		endDate)
	if err != nil{
		return nil, err
	}

	var creps []*models.CategoryReport

	for res.Next(){
		crep := &models.CategoryReport{}

		err = res.Scan(&crep.Type,
						&crep.Amount)

		if err != nil{
			return nil, err
		}
		
		creps = append(creps, crep)
	}

	return creps, nil
}

func (r *ReportsRep) GetExpenses(beginDate, endDate string) ([]*models.CategoryReport, error){
	stmt := `
		SELECT
    	c.name,
    	SUM(t.amount) AS total_amount -- Добавили понятный алиас и указали таблицу t.amount
	FROM
    	transactions AS t
	INNER JOIN
    	categories AS c ON t.category_id = c.id
	WHERE
    	t.date >= $1
    	AND t.date <= $2
    	AND not c.is_income
    	AND c.is_public = true
	GROUP BY
    	c.name
	ORDER BY
    	total_amount DESC; -- Используем алиас для сортировки (так чище)`

	res, err :=r.store.DB.Query(context.Background(), stmt,
		beginDate,
		endDate)
	if err != nil{
		return nil, err
	}

	var creps []*models.CategoryReport

	for res.Next(){
		crep := &models.CategoryReport{}

		err = res.Scan(&crep.Type,
						&crep.Amount)

		if err != nil{
			return nil, err
		}
		
		creps = append(creps, crep)
	}

	return creps, err
}

func (r *ReportsRep) GetPlotInfomation(begin string) ([]*models.RestMoney, error){
	stmt := `
	WITH daily_balances AS (
    	SELECT
        	t.date AS tx_date,
        	-- Считаем чистый баланс конкретного дня (Доходы минус Расходы)
        	SUM(CASE WHEN c.is_income THEN t.amount ELSE 0 END) -
        	SUM(CASE WHEN not c.is_income THEN t.amount ELSE 0 END) AS day_net
    	FROM
        	transactions AS t
    	INNER JOIN
        	categories AS c ON t.category_id = c.id
    	GROUP BY
        	t.date
		),
	running_totals AS (
    	SELECT
        	tx_date AS date,
        	-- Оконная функция считает НАРАСТАЮЩИЙ итог по ВСЕЙ истории без ограничений
        	SUM(day_net) OVER (ORDER BY tx_date ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS Profit
    	FROM
        	daily_balances
	)
	-- Фильтруем даты только на выходе! Математика Profit при этом не ломается
	SELECT
    	date,
    	ROUND(Profit, 2) AS Profit
	FROM
    	running_totals
	WHERE
    date >= $1
	ORDER BY
    	date ASC;
`

	res, err := r.store.DB.Query(context.Background(), stmt, begin)
	if err != nil{
		return nil, err
	}

	var points []*models.RestMoney

	for res.Next(){
		point := &models.RestMoney{}

		err = res.Scan(&point.Date,
						&point.Amount)
		
		if err != nil{
			return nil, err
		}

		points = append(points, point)
	}

	return points, nil
}