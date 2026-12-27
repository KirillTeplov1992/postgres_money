package handlers

import (
	"encoding/json"
	"net/http"
	"postgres_money/internal/handlers"
	mainrepository "postgres_money/internal/mainRepository"
	"postgres_money/pkg/logrus"
	"postgres_money/ui/templates"
	"strconv"
)

const (
	homeURL = "/"
	accountURL = "/account"
	getAccountsURL = "/get_accounts"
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

func (h *handler) Register(router *http.ServeMux){
	router.HandleFunc(homeURL, h.home)
	router.HandleFunc(accountURL, h.account)
	router.HandleFunc(getAccountsURL, h.getAccounts)

	//подключаю CSS стили
    fileServer := http.FileServer(http.Dir("./ui/static/"))
    router.Handle("/static/", http.StripPrefix("/static", fileServer))
}

func (h *handler) home(w http.ResponseWriter, r *http.Request){
	title := "Домашняя бухгалтерия"
	accList, err := h.mainRep.AccountRep.GetAccounts()
	if err != nil{
		h.logger.Fatal(err)
	}

	balance, err := h.mainRep.AccountRep.GetBalance()
	if err != nil{
		h.logger.Fatal(err)
	}

	c := templates.Home(balance, accList)
	if err := templates.Layout(c,title).Render(r.Context(), w); err != nil{
		h.logger.Fatal(err)
	}
}

func (h *handler) account (w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1{
		http.NotFound(w,r)
		return
	}

	tranList, err := h.mainRep.AccountRep.GetAccountData(id)
	if err != nil{
		h.logger.Fatal(err)
	}

	accName, err := h.mainRep.AccountRep.GetAccountName(id)
	if err != nil{
		h.logger.Fatal(err)
	}

	c := templates.AccountPage(tranList)
	if err := templates.Layout(c, accName.Name).Render(r.Context(), w); err != nil{
		h.logger.Fatal(err)
	}
}

func (h *handler) getAccounts(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")

	accList, err := h.mainRep.AccountRep.GetAccountsList()
	if err != nil{
		h.logger.Fatal(err)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(accList)
}