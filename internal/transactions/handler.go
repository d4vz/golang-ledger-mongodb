package transactions

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type (
	TransactionHandler interface {
		ProcessTransaction(c *gin.Context)
	}
)

type transactionHandler struct {
	service TransactionService
}

func NewTransactionHandler(service TransactionService) TransactionHandler {
	return &transactionHandler{service: service}
}

func (h *transactionHandler) ProcessTransaction(c *gin.Context) {
	var req ProcessTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid request: %v", err)})
		return
	}

	err := WithLedgerSequenceMismatchRetry(h.service.ProcessTransaction, 3)(c.Request.Context(), req)

	if errors.Is(err, ErrInsuficientFunds) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient funds"})
		return
	}

	if errors.Is(err, ErrTransactionAlreadyProcessed) {
		c.JSON(http.StatusConflict, gin.H{"error": "transaction already processed"})
		return
	}

	if errors.Is(err, ErrLedgerNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "ledger not found"})
		return
	}

	if errors.Is(err, ErrLedgerSequenceMismatch) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ledger sequence mismatch please try again"})
		return
	}

	if errors.Is(err, ErrInvalidLedgerID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ledger id"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.Status(http.StatusOK)
}

func WithLedgerSequenceMismatchRetry(fn func(ctx context.Context, request ProcessTransactionRequest) error, maxRetries int) func(ctx context.Context, request ProcessTransactionRequest) error {
	return func(ctx context.Context, request ProcessTransactionRequest) error {
		err := fn(ctx, request)

		if errors.Is(err, ErrLedgerSequenceMismatch) && maxRetries > 0 {
			log.Printf("ledger sequence mismatch, retrying... %d retries left", maxRetries-1)
			return WithLedgerSequenceMismatchRetry(fn, maxRetries-1)(ctx, request)
		}

		return err
	}
}
