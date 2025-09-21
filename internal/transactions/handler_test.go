package transactions_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/d4vz/golang-ledger-mongodb/internal/mocks"
	"github.com/d4vz/golang-ledger-mongodb/internal/transactions"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestTransactionHandler_ProcessTransaction_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewTransactionService(t)
	handler := transactions.NewTransactionHandler(mockService)

	req := transactions.ProcessTransactionRequest{
		LedgerID: "507f1f77bcf86cd799439011",
		Amount:   1000,
		Currency: "USD",
	}

	mockService.EXPECT().ProcessTransaction(mock.Anything, req).Return(nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, _ := json.Marshal(req)
	c.Request = httptest.NewRequest("POST", "/transaction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ProcessTransaction(c)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestTransactionHandler_ProcessTransaction_InvalidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewTransactionService(t)
	handler := transactions.NewTransactionHandler(mockService)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("POST", "/transaction", bytes.NewReader([]byte("invalid json")))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ProcessTransaction(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTransactionHandler_ProcessTransaction_InsufficientFunds(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewTransactionService(t)
	handler := transactions.NewTransactionHandler(mockService)

	req := transactions.ProcessTransactionRequest{
		LedgerID: "507f1f77bcf86cd799439011",
		Amount:   1000,
		Currency: "USD",
	}

	mockService.EXPECT().ProcessTransaction(mock.Anything, req).Return(transactions.ErrInsuficientFunds)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, _ := json.Marshal(req)
	c.Request = httptest.NewRequest("POST", "/transaction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ProcessTransaction(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "insufficient funds")
}

func TestTransactionHandler_ProcessTransaction_TransactionAlreadyProcessed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewTransactionService(t)
	handler := transactions.NewTransactionHandler(mockService)

	req := transactions.ProcessTransactionRequest{
		LedgerID: "507f1f77bcf86cd799439011",
		Amount:   1000,
		Currency: "USD",
	}

	mockService.EXPECT().ProcessTransaction(mock.Anything, req).Return(transactions.ErrTransactionAlreadyProcessed)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, _ := json.Marshal(req)
	c.Request = httptest.NewRequest("POST", "/transaction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ProcessTransaction(c)

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "transaction already processed")
}

func TestTransactionHandler_ProcessTransaction_LedgerNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewTransactionService(t)
	handler := transactions.NewTransactionHandler(mockService)

	req := transactions.ProcessTransactionRequest{
		LedgerID: "507f1f77bcf86cd799439011",
		Amount:   1000,
		Currency: "USD",
	}

	mockService.EXPECT().ProcessTransaction(mock.Anything, req).Return(transactions.ErrLedgerNotFound)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, _ := json.Marshal(req)
	c.Request = httptest.NewRequest("POST", "/transaction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ProcessTransaction(c)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "ledger not found")
}

func TestTransactionHandler_ProcessTransaction_LedgerSequenceMismatch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewTransactionService(t)
	handler := transactions.NewTransactionHandler(mockService)

	req := transactions.ProcessTransactionRequest{
		LedgerID: "507f1f77bcf86cd799439011",
		Amount:   1000,
		Currency: "USD",
	}

	mockService.EXPECT().ProcessTransaction(mock.Anything, req).Return(transactions.ErrLedgerSequenceMismatch)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, _ := json.Marshal(req)
	c.Request = httptest.NewRequest("POST", "/transaction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ProcessTransaction(c)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "ledger sequence mismatch please try again")
}

func TestTransactionHandler_ProcessTransaction_InvalidLedgerID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewTransactionService(t)
	handler := transactions.NewTransactionHandler(mockService)

	req := transactions.ProcessTransactionRequest{
		LedgerID: "507f1f77bcf86cd799439011",
		Amount:   1000,
		Currency: "USD",
	}

	mockService.EXPECT().ProcessTransaction(mock.Anything, req).Return(transactions.ErrInvalidLedgerID)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, _ := json.Marshal(req)
	c.Request = httptest.NewRequest("POST", "/transaction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ProcessTransaction(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "invalid ledger id")
}

func TestTransactionHandler_ProcessTransaction_InternalServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := mocks.NewTransactionService(t)
	handler := transactions.NewTransactionHandler(mockService)

	req := transactions.ProcessTransactionRequest{
		LedgerID: "507f1f77bcf86cd799439011",
		Amount:   1000,
		Currency: "USD",
	}

	mockService.EXPECT().ProcessTransaction(mock.Anything, req).Return(errors.New("unexpected error"))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, _ := json.Marshal(req)
	c.Request = httptest.NewRequest("POST", "/transaction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ProcessTransaction(c)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "internal server error")
}

func Test_withLedgerSequenceMismatchRetry_Success(t *testing.T) {
	mockFn := func(ctx context.Context, request transactions.ProcessTransactionRequest) error {
		return nil
	}

	retryFn := transactions.WithLedgerSequenceMismatchRetry(mockFn, 3)

	err := retryFn(context.Background(), transactions.ProcessTransactionRequest{})

	assert.NoError(t, err)
}

func Test_withLedgerSequenceMismatchRetry_NonRetryableError(t *testing.T) {
	expectedErr := errors.New("non-retryable error")
	mockFn := func(ctx context.Context, request transactions.ProcessTransactionRequest) error {
		return expectedErr
	}

	retryFn := transactions.WithLedgerSequenceMismatchRetry(mockFn, 3)

	err := retryFn(context.Background(), transactions.ProcessTransactionRequest{})

	assert.Equal(t, expectedErr, err)
}

func Test_withLedgerSequenceMismatchRetry_RetryableError(t *testing.T) {
	callCount := 0
	mockFn := func(ctx context.Context, request transactions.ProcessTransactionRequest) error {
		callCount++
		if callCount < 3 {
			return transactions.ErrLedgerSequenceMismatch
		}
		return nil
	}

	retryFn := transactions.WithLedgerSequenceMismatchRetry(mockFn, 3)

	err := retryFn(context.Background(), transactions.ProcessTransactionRequest{})

	assert.NoError(t, err)
	assert.Equal(t, 3, callCount)
}
