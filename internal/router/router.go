package router

import (
	"github.com/d4vz/golang-ledger-mongodb/internal/ledger"
	"github.com/d4vz/golang-ledger-mongodb/internal/transactions"
	"github.com/gin-gonic/gin"
)

func NewRouter(transactionHandler transactions.TransactionHandler, ledgerHandler ledger.LedgerHandler) *gin.Engine {
	router := gin.Default()
	router.POST("/transactions", transactionHandler.ProcessTransaction)
	router.POST("/ledgers", ledgerHandler.CreateLedger)
	return router
}
