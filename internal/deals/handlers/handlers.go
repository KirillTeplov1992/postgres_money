package handlers

import (
	"fmt"
	"net/http"
	"postgres_money/internal/deals/models"
	"postgres_money/internal/handlers"
	mainrepository "postgres_money/internal/mainRepository"
	"postgres_money/pkg/logrus"
	"postgres_money/ui/templates"
	"strconv"
	"time"
)

const (
	dealsURL = "/deals_security"
	makeDealURL = "/make_deal"
	addDealURL = "/add_deal"
	dealURL = "/deal"
	changeDealURL = "/change_deal"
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
	router.HandleFunc(dealsURL, h.getDeals)
	router.HandleFunc(makeDealURL, h.makeDeal)
	router.HandleFunc(addDealURL, h.addDeal)
	router.HandleFunc(dealURL, h.getDeal)
	router.HandleFunc(changeDealURL, h.changeDeal)
	
}

func (h *handler) getDeals (w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1{
		http.NotFound(w,r)
		return
	}

	title := "Сделки"
	deals, err := h.mainRep.DealsRep.GetSecurity(id)
	if err != nil{
		h.logger.Fatal(err)
	}

	c := templates.Security(deals, id)
	err = templates.SecurityLayout(c, title).Render(r.Context(), w)
	if err != nil{
		h.logger.Fatal(err)
	}
}

func (h *handler) makeDeal (w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil{
		http.NotFound(w,r)
		return
	}

	title := "Совершение сделки"
	securitis, err := h.mainRep.SecurityRep.GetSecurities()
	if err != nil{
		h.logger.Fatal(err)
	}
	

	c := templates.CreateDeal(securitis, id)
	err = templates.SecurityLayout(c, title).Render(r.Context(), w)
	if err != nil{
		h.logger.Fatal(err)
	}
}

func (h *handler) addDeal (w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.FormValue("security"))
	if err != nil || id < 1{
		http.NotFound(w,r)
		return
	}

	price, err := strconv.ParseFloat(r.FormValue("price"), 64)
	if err != nil{
		h.logger.Fatal(err)
	}

	quantity, err := strconv.ParseFloat(r.FormValue("quantity"), 64)
	if err != nil{
		h.logger.Fatal(err)
	}

	date, err := time.Parse("2006-01-02" ,r.FormValue("date"))
	if err != nil{
		h.logger.Fatal(err)
	}

	var type_of_deal bool

	if r.FormValue("type_of_deal") == "Покупка"{
		type_of_deal = true
	} else {
		type_of_deal = false
	}
		
	action := r.FormValue("action")

	amount := price*quantity

	deal := models.Deal{
		Date: date,
		AccountID: 1,
		SecurityID: id,
		IsBuy: type_of_deal,
		Quantity: quantity,
		Price: price,
		Amount: amount,
		CurrencyID: 1,
		TotalPrice: amount,
	}

	if err := h.mainRep.DealsRep.AddDeal(deal); err != nil{
		h.logger.Fatal(err)
	}

	if action == "add"{
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

	if action == "add+"{
		link := fmt.Sprintf("add_deal?id=%d", id)
		http.Redirect(w, r, link, http.StatusSeeOther)
	}
}

func (h *handler) getDeal (w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1{
		http.NotFound(w,r)
		return
	}

	title := "Изменение сделки"

	securities, err := h.mainRep.SecurityRep.GetSecurities()
	if err != nil{
		h.logger.Fatal(err)
	}
	deal, err := h.mainRep.DealsRep.GetDeal(id)
	if err != nil{
		h.logger.Fatal(err)
	}

	c := templates.ChangeDeal(deal, securities)
	err = templates.SecurityLayout(c, title).Render(r.Context(), w)
	if err != nil{
		h.logger.Fatal(err)
	}
}

func (h *handler) changeDeal (w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1{
		http.NotFound(w,r)
		return
	}

	sec_id, err := strconv.Atoi(r.FormValue("security"))
	if err != nil{
		h.logger.Fatal(err)
	}

	price, err := strconv.ParseFloat(r.FormValue("price"), 64)
	if err != nil{
		h.logger.Fatal(err)
	}

	quantity, err := strconv.ParseFloat(r.FormValue("quantity"), 64)
	if err != nil{
		h.logger.Fatal(err)
	}

	date, err := time.Parse("2006-01-02" ,r.FormValue("date"))
	if err != nil{
		h.logger.Fatal(err)
	}

	var is_buy bool

	type_of_deal := r.FormValue("type_of_deal")

	if type_of_deal == "Покупка"{
		is_buy = true
	} else{
		is_buy = false
	}
	action := r.FormValue("action")

	amount := price*quantity

	deal :=  models.Deal{
		ID: id,
		Date: date,
		AccountID: 1,
		SecurityID: sec_id,
		IsBuy: is_buy,
		Quantity: quantity,
		Price: price,
		Amount: amount,
		CurrencyID: 1,
		TotalPrice: amount,
	}

	if err := h.mainRep.DealsRep.ChangeDeal(deal); err != nil{
		h.logger.Fatal(err)
	}

	if action == "add"{
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

	if action == "add+"{
		link := fmt.Sprintf("/deal?id=%d", id)
		http.Redirect(w, r, link, http.StatusSeeOther)
	}
}
