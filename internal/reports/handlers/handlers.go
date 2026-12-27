package handlers

import (
	"encoding/json"
	"net/http"
	"postgres_money/internal/handlers"
	mainrepository "postgres_money/internal/mainRepository"
	"postgres_money/internal/reports/models"
	"postgres_money/pkg/logrus"
	"postgres_money/ui/templates"
)

const (
	reportsURL = "/reports"
	pointsURL = "/points"
	barsURL = "/bars"
	mainTableURL = "/reports/bar"
	categoryReportURL = "/reports/pie"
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
	router.HandleFunc(reportsURL, h.CreatePlot)
	router.HandleFunc(pointsURL, h.getRestOfTheMoney)
	router.HandleFunc(mainTableURL, h.getMainReport)
	router.HandleFunc(barsURL, h.getBars)
	router.HandleFunc(categoryReportURL, h.CategoryReport)

}

func (h *handler) CreatePlot(w http.ResponseWriter, r *http.Request){
	balance, err := h.mainRep.AccountRep.GetBalance()
	if err != nil{
		h.logger.Fatal(err)
	}

	title := "График изменения баланса"

	//c это сокращенно от contents
	c := templates.PlotReport(balance)
	if err := templates.ReportsLayout(c, title).Render(r.Context(), w); err != nil{
		h.logger.Fatal(err)
	}
}

func (h *handler) getMainReport(w http.ResponseWriter, r *http.Request){
	begin, end := h.GetBeginEnd()
	title := "Главный отчет"
	
	rep, err := h.mainRep.ReportsRep.Report(begin, end)
	if err != nil{
		h.logger.Fatal(err)
	}
	frep, err := h.mainRep.ReportsRep.GetFinalReport(begin, end)
	if err != nil{
		h.logger.Fatal(err)
	}

	c := templates.MainTable(rep, frep)
	if err := templates.ReportsLayout(c, title).Render(r.Context(), w); err != nil{
		h.logger.Fatal(err)
	}
}

func (h *handler) getBars (w http.ResponseWriter, r *http.Request){
	begin, end := h.GetBeginEnd()
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Content-Type", "application/json")

	rep, err := h.mainRep.ReportsRep.Report(begin, end)
	if err != nil{
		h.logger.Fatal(err)
	}

	json.NewEncoder(w).Encode(rep)
}

func (h *handler) getRestOfTheMoney(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")

	begin, _ := h.GetBeginEnd()

	listOfThePoints, err := h.mainRep.ReportsRep.GetPlotInfomation(begin)
	if err != nil{
		h.logger.Fatal(err)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(listOfThePoints)
}

func (h *handler) CategoryReport(w http.ResponseWriter, r *http.Request){
	layOut := "2006-01-02"
	begin, end := h.GetBeginEndTime()
	title := "Отчет по категориям"
	var categoryReports []models.TemplCategoryReport

	for _, d := range h.GetListOfDates(begin, end){
		incomes, err := h.mainRep.ReportsRep.GetIncoms(d.Begin.Format(layOut),
														d.End.Format(layOut))
		if err != nil{
			h.logger.Fatal(err)
		}
		expenses, err := h.mainRep.ReportsRep.GetExpenses(d.Begin.Format(layOut),
														d.End.Format(layOut))
		if err != nil{
			h.logger.Fatal(err)
		}

		tableIncoms := templates.CategoryReport(incomes)
		tableExpenses := templates.CategoryReport(expenses)

		tempReport := models.TemplCategoryReport{
				Month: d.Title,
				Incoms: tableIncoms,
				Expenses: tableExpenses,
			}

		categoryReports = append(categoryReports, tempReport)
	}

	c := templates.MainCategoryReport(categoryReports)
	if err := templates.ReportsLayout(c, title).Render(r.Context(), w); err !=nil{
		h.logger.Fatal(err)
	}
}