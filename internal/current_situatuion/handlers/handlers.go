package handlers

import (
	"net/http"
	"postgres_money/internal/current_situatuion/models"
	"postgres_money/internal/handlers"
	mainrepository "postgres_money/internal/mainRepository"
	"postgres_money/pkg/logrus"
	"postgres_money/ui/templates"
)

const (
	reloadSecuritiesURL = "/reload_securities"
	securitiesIndustriesURL = "/securities_industries"
	getGreatTableURL = "/great_table" 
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
	router.HandleFunc(securitiesIndustriesURL, h.GetSecuritiesIndustries)
	router.HandleFunc(reloadSecuritiesURL, h.reloadSecurities)
	router.HandleFunc(getGreatTableURL, h.RenderGreatTable)
}

func(h *handler) reloadSecurities(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()
	
	wp := models.WorkerPool{
		Securities: models.Securities,
		Concurrency: 4,
	}

	wp.Run()

	for _, sec := range wp.Securities{
		h.mainRep.CSRep.SaveStock(ctx, sec)
	}

	http.Redirect(w, r, "/securities", http.StatusSeeOther)	
}

func(h *handler) GetSecuritiesIndustries(w http.ResponseWriter, r *http.Request){
	industries, err := h.mainRep.CSRep.GetIndustries()
	if err != nil{
		h.logger.Fatal(err)
	}

	balance, err := h.mainRep.CSRep.GetBalance()
	if err != nil{
		h.logger.Fatal(err)
	}

	title := "Процентное cодержание индустрии"

	c := templates.IndustriesPercent(industries, balance)
	if err := templates.SecurityLayout(c, title).Render(r.Context(), w); err != nil{
		h.logger.Fatal(err)
	}
}

func(h *handler) RenderGreatTable(w http.ResponseWriter, r *http.Request){
	title := "Величайшая таблица на земле"

	gt, err := h.mainRep.CSRep.GetGreatTable()
	if err != nil{
		h.logger.Fatal(err)
	}

	c := templates.GreatTable(gt)
	if err := templates.SecurityLayout(c, title).Render(r.Context(), w); err != nil{
		h.logger.Fatal(err)
	}
}
