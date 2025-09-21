package main

import (
	"github.com/d4vz/golang-ledger-mongodb/internal/config"
	"github.com/d4vz/golang-ledger-mongodb/internal/ledger"
	"github.com/d4vz/golang-ledger-mongodb/internal/platform/mongo"
	"github.com/d4vz/golang-ledger-mongodb/internal/platform/redis"
	"github.com/d4vz/golang-ledger-mongodb/internal/router"
	"github.com/d4vz/golang-ledger-mongodb/internal/transactions"
)

func main() {
	config := config.LoadConfig()
	mongo := mongo.NewMongo(config)
	redis := redis.NewRedis(config)

	db := mongo.Client.Database(config.MongoDatabase)
	transactionStore := transactions.NewTransactionStore(db)
	ledgerStore := ledger.NewLedgerStore(db)
	ledgerService := ledger.NewLedgerService(ledgerStore)
	transactionsLock := transactions.NewTransactionsLock(redis.Client)

	transactionService := transactions.NewTransactionService(transactionStore, ledgerService, transactionsLock)
	transactionHandler := transactions.NewTransactionHandler(transactionService)
	ledgerHandler := ledger.NewLedgerHandler(ledgerService)
	router := router.NewRouter(transactionHandler, ledgerHandler)
	router.Run(":8080")
}
