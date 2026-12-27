package repository

import (
	"context"
	"postgres_money/internal/category/models"
	"postgres_money/pkg/postgres"
)

type CategoryRep struct{
	store *postgres.Store
}

func NewCategoryRep(store *postgres.Store) *CategoryRep{
	return &CategoryRep{
		store: store,
	}
}

func (cr *CategoryRep) GetExpenses() ([]*models.Category, error){
	stmt := `
	SELECT
		id,
		name
 	FROM 
		categories
	WHERE
		is_public and not is_income`
	
		res, err := cr.store.DB.Query(context.Background(), stmt)
		if err != nil{
			return nil, err
		}

		var categoryList []*models.Category

		for res.Next(){
			category := &models.Category{}
			err = res.Scan(&category.ID,
							&category.Name)

			if err != nil{
				return nil, err
			}

			categoryList = append(categoryList, category)
		}

		return categoryList, nil
}

func (cr *CategoryRep) GetIncoms() ([]*models.Category, error){
	stmt := `
	SELECT
		id,
		name
	FROM
		categories
	WHERE
		is_public and is_income`

	res, err := cr.store.DB.Query(context.Background(), stmt)
	if err != nil{
		return nil, err
	}

	defer res.Close()

	var categoryList []*models.Category

	for res.Next(){
		category := &models.Category{}
		err = res.Scan(&category.ID,
					   &category.Name)

		if err != nil{
			return nil, err
		}

		categoryList = append(categoryList, category)
	}

	return categoryList, nil
}

func(cr *CategoryRep) AddCategory(cat models.Category) error{
	stmt := `
	insert into categories(
		name,
		is_income,
		is_public,
		is_active
	) values (
	$1,
	$2,
	$3,
	$4)`

	_, err := cr.store.DB.Exec(
				context.Background(),
				stmt,
				cat.Name,
				cat.Type_of_category,
				true,
				true)
	if err != nil{
		return err
	}

	return nil
}


