package server

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/shreyaseth/transaction-routine/internal/config"
	"github.com/shreyaseth/transaction-routine/internal/handler"
	mysqlrepo "github.com/shreyaseth/transaction-routine/internal/repository/mysql"
	"github.com/shreyaseth/transaction-routine/internal/service"
	"github.com/shreyaseth/transaction-routine/internal/service/strategy"
)

type App struct {
	db     *sql.DB
	server *http.Server
}

// NewApp is the composition root: it wires infrastructure, repositories, services, handlers, and routes.
func NewApp(cfg config.Config) (*App, error) {
	db, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := waitForDatabase(db); err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	// Repository -> service -> handler wiring keeps each layer focused on one responsibility.
	accountRepository := mysqlrepo.NewAccountRepository(db)
	transactionRepository := mysqlrepo.NewTransactionRepository(db)

	accountService := service.NewAccountService(accountRepository)
	transactionService := service.NewTransactionService(
		transactionRepository,
		strategy.NewDefaultAmountNormalizer(),
	)

	accountHandler := handler.NewAccountHandler(accountService)
	transactionHandler := handler.NewTransactionHandler(transactionService)
	router := NewRouter(accountHandler, transactionHandler)

	httpServer := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{
		db:     db,
		server: httpServer,
	}, nil
}

func (a *App) Run() error {
	return a.server.ListenAndServe()
}

func (a *App) Close() {
	if a.db != nil {
		_ = a.db.Close()
	}
}

// waitForDatabase gives MySQL a short startup window when the app and DB start together in Docker.
func waitForDatabase(db *sql.DB) error {
	var err error
	for range 15 {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err = db.PingContext(ctx)
		cancel()
		if err == nil {
			return nil
		}
		time.Sleep(2 * time.Second)
	}

	return err
}
