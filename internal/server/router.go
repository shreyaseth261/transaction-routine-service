package server

import (
	"github.com/gin-gonic/gin"
	"github.com/shreyaseth/transaction-routine/internal/handler"
)

// NewRouter keeps HTTP route registration separate from application bootstrap.
func NewRouter(accountHandler *handler.AccountHandler, transactionHandler *handler.TransactionHandler) *gin.Engine {
	router := gin.Default()
	router.POST("/accounts", accountHandler.Create)
	router.GET("/accounts/:accountId", accountHandler.GetByID)
	router.POST("/transactions", transactionHandler.Create)

	return router
}
