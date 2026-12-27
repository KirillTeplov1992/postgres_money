package app

import (
	"net/http"
	account "postgres_money/internal/account/handlers"
	category "postgres_money/internal/category/handlers"
	cs "postgres_money/internal/current_situatuion/handlers"
	deals "postgres_money/internal/deals/handlers"
	mainrepository "postgres_money/internal/mainRepository"
	reports "postgres_money/internal/reports/handlers"
	securities "postgres_money/internal/securities/handlers"
	transaction "postgres_money/internal/transaction/handlers"
	"postgres_money/pkg/logrus"
	"postgres_money/pkg/postgres"
)


type Application struct{
	router *http.ServeMux
	mainRepo *mainrepository.MainRepository
	logger *logrus.Logger
	config *Config
}

func New() *Application{
	return &Application{
		router: http.NewServeMux(),
		logger: logrus.GetLogger(),
		config: NewConfig(),
	}
}

func (app *Application) Start() error{
	app.logger.Infof("Запуск веб-сервера на http://127.0.0.1%s", app.config.BindAddr)

	if err := app.configureMainRepository(); err != nil{
		return err
	}	

	accountHandler := account.NewHandler(app.mainRepo, app.logger)
	accountHandler.Register(app.router)

	transactionHandler := transaction.NewHandler(app.mainRepo, app.logger)
	transactionHandler.Register(app.router)

	categotyHandler := category.NewHandler(app.mainRepo, app.logger)
	categotyHandler.Register(app.router)

	reportsHandler := reports.NewHandler(app.mainRepo, app.logger)
	reportsHandler.Register(app.router)

	securityHandler := securities.NewHandler(app.mainRepo, app.logger)
	securityHandler.Register(app.router)

	//dividendsHandler := handlers.NewHandler(app.mainRepo, app.logger)
	//dividendsHandler.Register(app.router)

	dealsHandler := deals.NewHandler(app.mainRepo, app.logger)
	dealsHandler.Register(app.router)

	csHandler := cs.NewHandler(app.mainRepo, app.logger)
	csHandler.Register(app.router)
	
	return http.ListenAndServe(app.config.BindAddr, app.router)
}

func (app *Application) configureMainRepository() error{
	st := postgres.NewStore(app.config.StoreConfig)
	if err := st.Open(); err != nil{
		return err
	}

	app.mainRepo = mainrepository.NewMainRep(st)

	return nil
}