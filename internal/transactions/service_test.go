package transactions_test

import (
	"context"
	"testing"

	"github.com/d4vz/golang-ledger-mongodb/internal/ledger"
	"github.com/d4vz/golang-ledger-mongodb/internal/mocks"
	"github.com/d4vz/golang-ledger-mongodb/internal/transactions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestTransactionService_ProcessTransaction_Success(t *testing.T) {
	mockStore := mocks.NewTransactionStore(t)
	mockLedgerService := mocks.NewLedgerService(t)
	mockLock := mocks.NewTransactionsLock(t)

	service := transactions.NewTransactionService(mockStore, mockLedgerService, mockLock)

	ledgerID := primitive.NewObjectID()
	req := transactions.ProcessTransactionRequest{
		LedgerID: ledgerID.Hex(),
		Amount:   1000,
		Currency: "USD",
	}

	ledgerObj := ledger.Ledger{
		ID:           ledgerID.Hex(),
		Balance:      5000,
		Currency:     "USD",
		LastSequence: 10,
	}

	idempotencyKey := transactions.CreateIdempotencyKey(req)

	mockLock.EXPECT().Lock(mock.Anything, idempotencyKey, transactions.TransactionLockTTL).Return(nil, false)
	mockLedgerService.EXPECT().FindLedgerByID(mock.Anything, ledgerID).Return(ledgerObj, nil)
	mockStore.EXPECT().ApplyTransaction(mock.Anything, mock.AnythingOfType("*ledger.Ledger"), mock.AnythingOfType("transactions.Transaction")).Return(nil)
	mockLock.EXPECT().Unlock(mock.Anything, idempotencyKey).Return(nil)

	err := service.ProcessTransaction(context.Background(), req)

	assert.NoError(t, err)
}

func TestTransactionService_ProcessTransaction_InvalidLedgerID(t *testing.T) {
	mockStore := mocks.NewTransactionStore(t)
	mockLedgerService := mocks.NewLedgerService(t)
	mockLock := mocks.NewTransactionsLock(t)

	service := transactions.NewTransactionService(mockStore, mockLedgerService, mockLock)

	req := transactions.ProcessTransactionRequest{
		LedgerID: "invalid-id",
		Amount:   1000,
		Currency: "USD",
	}

	err := service.ProcessTransaction(context.Background(), req)

	assert.Equal(t, transactions.ErrInvalidLedgerID, err)
}

func Test_CreateLedgerId_Success(t *testing.T) {
	validID := primitive.NewObjectID()
	req := transactions.ProcessTransactionRequest{
		LedgerID: validID.Hex(),
	}

	result, err := transactions.CreateLedgerId(req)

	assert.NoError(t, err)
	assert.Equal(t, validID, result)
}

func Test_CreateLedgerId_InvalidID(t *testing.T) {
	req := transactions.ProcessTransactionRequest{
		LedgerID: "invalid-id",
	}

	_, err := transactions.CreateLedgerId(req)

	assert.Equal(t, transactions.ErrInvalidLedgerID, err)
}

func Test_CreateIdempotencyKey(t *testing.T) {
	req := transactions.ProcessTransactionRequest{
		LedgerID: "507f1f77bcf86cd799439011",
		Amount:   1000,
		Currency: "USD",
	}

	result := transactions.CreateIdempotencyKey(req)

	expected := "507f1f77bcf86cd799439011-1000-USD"
	assert.Equal(t, expected, result)
}
