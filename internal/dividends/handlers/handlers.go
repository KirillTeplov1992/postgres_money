package handlers

import (
	"net/http"
	"postgres_money/internal/handlers"
	mainrepository "postgres_money/internal/mainRepository"
	"postgres_money/pkg/logrus"
)

const (
	reloadDividendsURL = "/reload_dividends"
)

var _ handlers.Handler = &handler{}


type handler struct{
	mainRep *mainrepository.MainRepository
	logger *logrus.Logger
}

func NewHandler(mainRep *mainrepository.MainRepository, logger *logrus.Logger) handlers.Handler{
	return &handler{
		mainRep: mainRep,
		logger: logger,
	}
}

func(h *handler) Register(router *http.ServeMux){
	
}

