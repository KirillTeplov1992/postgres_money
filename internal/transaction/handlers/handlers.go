package handlers

import (
	"net/http"
	"postgres_money/internal/category/models"
	"postgres_money/internal/handlers"
	mainrepository "postgres_money/internal/mainRepository"
	tran "postgres_money/internal/transaction/models"
	"postgres_money/pkg/logrus"
	"postgres_money/ui/templates"
	"strconv"
	"time"
)

const (
	createTransactionURL = "/create_transaction"
	addTransactionURL = "/add_transaction"
	getTransactionURL = "/transaction"
	changeTransactionURL = "/change_transaction"
	changeTransferURL = "/change_tansfer"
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
	router.HandleFunc(createTransactionURL, h.createTransaction)
	router.HandleFunc(addTransactionURL, h.addTransaction)
	router.HandleFunc(getTransactionURL, h.getTransaction)
	router.HandleFunc(changeTransactionURL, h.changeTransaction)
	router.HandleFunc(changeTransferURL, h.changeTransfer)
}

func (h *handler) createTransaction(w http.ResponseWriter, r *http.Request){
	accList, err := h.mainRep.AccountRep.GetAccountsList()
	if err != nil{
		h.logger.Fatal(err)
	}
	catList, err := h.mainRep.CategoryRep.GetExpenses()
	if err != nil{
		h.logger.Fatal(err)
	}

	title := "Добавить транзакцию"

	c := templates.CreateTransaction(accList, catList)
	if err := templates.Layout(c, title).Render(r.Context(), w); err!=nil {
		h.logger.Fatal(err)
	}
}

func (h *handler) addTransaction(w http.ResponseWriter, r *http.Request){
	action := r.FormValue("action")
	type_of_category := r.FormValue("type_of_category")

	date, err := time.Parse("2006-01-02" ,r.FormValue("date"))
	if err != nil {
		h.logger.Fatal(err)
	}

	acc_id, err := strconv.Atoi(r.FormValue("account"))
	if err != nil {
		h.logger.Fatal(err)
	}

	amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	if err != nil{
		h.logger.Fatal(err)
	}

	if type_of_category != "Перевод" {
		cat_id, err := strconv.Atoi(r.FormValue("category"))
		if err != nil{
			h.logger.Fatal(err)
		}

		transaction := tran.Transaction {
			Date: date,
			AccountID: acc_id,
			CategoryID: cat_id,
			Amount: amount,
			Comment: r.FormValue("comment"),
		}

		if action == "add" {
			if err := h.mainRep.TransactionRep.AddTransaction(transaction); err != nil{
				h.logger.Fatal(err)
			}
			http.Redirect(w, r,"/", http.StatusSeeOther)
		}

		if action == "add+" {
			if err := h.mainRep.TransactionRep.AddTransaction(transaction); err != nil{
				h.logger.Fatal(err)
			}
			http.Redirect(w, r, "/create_transaction", http.StatusSeeOther)
		}
	} else {
		first_acc_id := acc_id
		second_acc_id, err := strconv.Atoi(r.FormValue("category"))
		if err != nil{
			h.logger.Fatal(err)
		}

		transactionMinus := tran.Transaction {
			Date: date,
			AccountID: first_acc_id,
			CategoryID: 1,
			Amount: amount,
			Comment: r.FormValue("comment"),
		}

		transactionPlus := tran.Transaction {
			Date: date,
			AccountID: second_acc_id,
			CategoryID: 2,
			Amount: amount,
			Comment: r.FormValue("comment"),
		}

		if err := h.mainRep.TransactionRep.AddTransaction(transactionMinus); err != nil{
			h.logger.Fatal(err)
		}
		if err = h.mainRep.TransactionRep.AddTransaction(transactionPlus); err != nil{
			h.logger.Fatal(err)
		}

		if action == "add"{
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}

		if action == "add+"{
			http.Redirect(w, r, "/create_transaction", http.StatusSeeOther)
		}
	}
}

func (h *handler) getTransaction (w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1{
		http.NotFound(w,r)
		return
	}

	transaction, err := h.mainRep.TransactionRep.GetTransaction(id)
	if err != nil{
		h.logger.Fatal(err)
	}
	accList, err := h.mainRep.AccountRep.GetAccountsList()
	if err != nil{
		h.logger.Fatal(err)
	}

	var title string
	var tranP, tranM *tran.GottenTransaction
	var categoryList []*models.Category

	if transaction.CategoryName == "Перевод -" || transaction.CategoryName == "Перевод +"{
		title = "Меняем перевод"
		if transaction.CategoryName == "Перевод -"{
			tranM = transaction
			tranP, err = h.mainRep.TransactionRep.GetTransaction(id+1)
			if err != nil{
				h.logger.Fatal(err)
			}
		} else {
			tranP = transaction
			tranM, err = h.mainRep.TransactionRep.GetTransaction(id-1)
			if err != nil{
				h.logger.Fatal(err)
			}
		}

		c := templates.GetTransfer(tranM, tranP, accList)
		if err := templates.Layout(c, title).Render(r.Context(), w); err != nil{
			h.logger.Fatal(err)
		}
	} else{
		title = "Меняем транзакцию"
		if !transaction.IsIncome{
			categoryList, err = h.mainRep.CategoryRep.GetExpenses()
			if err != nil{
				h.logger.Fatal(err)
			}
		} else {
			categoryList, err = h.mainRep.CategoryRep.GetIncoms()
			if err != nil{
				h.logger.Fatal(err)
			}
		}

		c := templates.GetTransaction(accList, categoryList, transaction)
		if err := templates.Layout(c, title).Render(r.Context(), w); err != nil{
			h.logger.Fatal(err)
		}
	}		
}

func (h *handler) changeTransaction (w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1{
		http.NotFound(w,r)
		return
	}

	action := r.FormValue("action")
	
	date, err := time.Parse("2006-01-02" ,r.FormValue("date"))
	if err != nil {
		panic(err)
	}

	acc_id, err := strconv.Atoi(r.FormValue("account"))
	if err != nil {
		panic(err)
	}

	amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	if err != nil{
		panic(err)
	}

	cat_id, err := strconv.Atoi(r.FormValue("category"))
	if err != nil{
		panic(err)
	}

	transaction := tran.Transaction{
		ID: id,
		Date: date,
		AccountID: acc_id,
		CategoryID: cat_id,
		Amount: amount,
		Comment: r.FormValue("comment"),		
	}

	if err := h.mainRep.TransactionRep.UpdateTransaction(transaction); err != nil{
		h.logger.Fatal(err)
	}

	if action == "add"{
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

	if action == "add+"{
		http.Redirect(w, r, "/create_transaction", http.StatusSeeOther)
	} 
}

func (h *handler) changeTransfer (w http.ResponseWriter, r *http.Request){
	idM, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || idM < 1{
		http.NotFound(w,r)
		return
	}

	idP := idM+1
	
	date, err := time.Parse("2006-01-02" ,r.FormValue("date"))
	if err != nil {
		panic(err)
	}

	acc_idM, err := strconv.Atoi(r.FormValue("account"))
	if err != nil {
		panic(err)
	}

	amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	if err != nil{
		panic(err)
	}

	acc_idP, err := strconv.Atoi(r.FormValue("category"))
	if err != nil{
		panic(err)
	}

	transactionM := tran.Transaction{
		ID: idM,
		Date: date,
		AccountID: acc_idM,
		CategoryID: 1,
		Amount: amount,
		Comment: r.FormValue("comment"),		
	}

	transactionP := tran.Transaction{
		ID: idP,
		Date: date,
		AccountID: acc_idP,
		CategoryID: 2,
		Amount: amount,
		Comment: r.FormValue("comment"),		
	}

	if err := h.mainRep.TransactionRep.UpdateTransaction(transactionM); err != nil{
		h.logger.Fatal(err)
	}
	if err := h.mainRep.TransactionRep.UpdateTransaction(transactionP); err != nil{
		h.logger.Fatal(err)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}