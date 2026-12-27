package handlers

import (
	"encoding/json"
	"net/http"
	"postgres_money/internal/category/models"
	"postgres_money/internal/handlers"
	mainrepository "postgres_money/internal/mainRepository"
	"postgres_money/pkg/logrus"
	"postgres_money/ui/templates"
)

const (
	getExpensesURL = "/get_expenses"
	getIncomsURL = "/get_incoms"
	createCategoryURL = "/create_category"
	addCategoryURL = "/add_category" 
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
	router.HandleFunc(getExpensesURL, h.getExpenses)
	router.HandleFunc(getIncomsURL, h.getIncoms)
	router.HandleFunc(createCategoryURL, h.createCategory)
	router.HandleFunc(addCategoryURL, h.addCategory)
}

func (h *handler) getExpenses(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")

	expList, err := h.mainRep.CategoryRep.GetExpenses()
	if err != nil{
		h.logger.Fatal(err)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(expList)
}

func (h *handler) getIncoms(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")

	incomList, err := h.mainRep.CategoryRep.GetIncoms()
	if err != nil{
		h.logger.Fatal(err)
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(incomList)
}

func(h *handler) createCategory(w http.ResponseWriter, r *http.Request){
	title := "Добавление категории"
	c := templates.CreateCategory()
	if err := templates.Layout(c, title).Render(r.Context(), w); err != nil{
		h.logger.Fatal(err)
	}
}

func(h *handler) addCategory(w http.ResponseWriter, r *http.Request){
	var is_income bool

	if r.FormValue("type_of_category") == "Доход"{
		is_income = true
	} else {
		is_income = false
	}

	cat := models.Category{
		Name: r.FormValue("name"),
		Type_of_category: is_income,
	}

	if err := h.mainRep.CategoryRep.AddCategory(cat); err != nil{
		h.logger.Fatal(err)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

