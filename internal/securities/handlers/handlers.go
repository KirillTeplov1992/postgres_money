package handlers

import (
	"net/http"
	"postgres_money/internal/handlers"
	mainrepository "postgres_money/internal/mainRepository"
	"postgres_money/internal/securities/models"
	"postgres_money/pkg/logrus"
	"postgres_money/ui/templates"
)

const (
	securityURL = "/securities"	
	createSecurityURL = "/create_security"
	addSecurityURL = "/add_security"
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
	router.HandleFunc(securityURL, h.securityList)
	router.HandleFunc(createSecurityURL, h.CreateSecurity)
	router.HandleFunc(addSecurityURL, h.AddSecurity)
}

func (h *handler)securityList(w http.ResponseWriter, r *http.Request){
	title := "Список ценных бумаг"
	stocks, err := h.mainRep.SecurityRep.GetStocks()
	if err != nil{
		h.logger.Fatal(err)
	}

	c := templates.SecurityTable(stocks)
	if err := templates.SecurityLayout(c, title).Render(r.Context(), w); err != nil{
		h.logger.Fatal(err)
	}
}

func(h *handler) CreateSecurity(w http.ResponseWriter, r *http.Request){
	title := "Добавить ценную бумагу"

	c := templates.CreateSecurity()
	err := templates.SecurityLayout(c, title).Render(r.Context(), w)
	if err != nil{
		h.logger.Fatal(err)
	}
}

func(h *handler) AddSecurity(w http.ResponseWriter, r *http.Request){
	security := models.SecurityStruct{
		Name: r.FormValue("name"),
		Ticker: r.FormValue("ticker"),
		TypeOfSecurity: r.FormValue("type_of_security"),
		Industry: r.FormValue("industry"),
		InPortfolio: true,
	}

	if err := h.mainRep.SecurityRep.AddSecurity(security); err != nil{
		h.logger.Fatal(err)
	}

	http.Redirect(w, r, "/securities", http.StatusSeeOther)
}

