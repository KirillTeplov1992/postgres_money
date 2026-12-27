package app

import "testing"

func TestRepository(t *testing.T){
	app := New()

	if err := app.configureMainRepository(); err != nil{
		t.Errorf("Проблемы с открытием репозитория %v", err)
	} 

}