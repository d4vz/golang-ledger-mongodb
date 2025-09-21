package transactions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/d4vz/golang-ledger-mongodb/internal/ledger"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const TransactionLockTTL = 30 * time.Second

var (
	ErrInsuficientFunds            = errors.New("insufficient funds")
	ErrTransactionAlreadyProcessed = errors.New("transaction already processed")
	ErrLedgerNotFound              = errors.New("ledger not found")
	ErrLedgerSequenceMismatch      = errors.New("ledger sequence mismatch")
	ErrInvalidLedgerID             = errors.New("invalid ledger id")
)

type (
	ProcessTransactionRequest struct {
		LedgerID string `json:"ledger_id" binding:"required"`
		Amount   int64  `json:"amount" binding:"required"`
		Currency string `json:"currency" binding:"required"`
	}

	TransactionService interface {
		ProcessTransaction(ctx context.Context, request ProcessTransactionRequest) error
	}

	transactionService struct {
		transactionStore TransactionStore
		ledgerService    ledger.LedgerService
		lock             TransactionsLock
	}
)

func NewTransactionService(transactionStore TransactionStore, ledgerService ledger.LedgerService, lock TransactionsLock) TransactionService {
	return &transactionService{transactionStore: transactionStore, ledgerService: ledgerService, lock: lock}
}

func (s *transactionService) ProcessTransaction(ctx context.Context, request ProcessTransactionRequest) error {
	ledgerID, err := CreateLedgerId(request)
	if err != nil {
		return err
	}

	idempotencyKey := CreateIdempotencyKey(request)
	if err := s.lockTransaction(ctx, idempotencyKey); err != nil {
		return err
	}
	defer s.lock.Unlock(ctx, idempotencyKey)

	ledger, err := s.ledgerService.FindLedgerByID(ctx, ledgerID)
	if err != nil {
		return ErrLedgerNotFound
	}

	newSequence, newBalance := ledger.ApplyTransaction(request.Amount)

	if newBalance < 0 {
		return ErrInsuficientFunds
	}

	transaction := Transaction{
		ID:             primitive.NewObjectID(),
		LedgerID:       ledgerID,
		IdempotencyKey: idempotencyKey,
		Sequence:       newSequence,
		Amount:         request.Amount,
		Currency:       request.Currency,
		Timestamp:      time.Now(),
	}

	if err := s.transactionStore.ApplyTransaction(ctx, &ledger, transaction); err != nil {
		return err
	}

	return nil
}

func CreateLedgerId(request ProcessTransactionRequest) (primitive.ObjectID, error) {
	ledgerID, err := primitive.ObjectIDFromHex(request.LedgerID)
	if err != nil {
		return primitive.NilObjectID, ErrInvalidLedgerID
	}
	return ledgerID, nil
}

func (s *transactionService) lockTransaction(ctx context.Context, key string) error {
	err, alreadyLocked := s.lock.Lock(ctx, key, TransactionLockTTL)
	if err != nil {
		return err
	}

	if alreadyLocked {
		return ErrTransactionAlreadyProcessed
	}

	return nil
}

func CreateIdempotencyKey(request ProcessTransactionRequest) string {
	return fmt.Sprintf("%s-%d-%s", request.LedgerID, request.Amount, request.Currency)
}
