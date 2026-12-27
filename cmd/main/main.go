package main

import (
	"log"
	"postgres_money/internal/app"
)

func main(){
	application := app.New()
	if err := application.Start(); err != nil{
		log.Fatal(err)
	}	
}
