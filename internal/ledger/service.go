package ledger

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	ErrLedgerNotFound = errors.New("ledger not found")
)

type (
	CreateLedgerRequest struct {
		Currency string `json:"currency"`
	}

	LedgerService interface {
		FindLedgerByID(ctx context.Context, id primitive.ObjectID) (Ledger, error)
		CreateLedger(ctx context.Context, request CreateLedgerRequest) (Ledger, error)
	}

	ledgerService struct {
		store LedgerStore
	}
)

func NewLedgerService(store LedgerStore) LedgerService {
	return &ledgerService{store: store}
}

func (s *ledgerService) FindLedgerByID(ctx context.Context, id primitive.ObjectID) (Ledger, error) {
	ledger, err := s.store.FindLedgerByID(ctx, id)

	if err != nil {
		return Ledger{}, err
	}

	return ledger, nil
}

func (s *ledgerService) CreateLedger(ctx context.Context, request CreateLedgerRequest) (Ledger, error) {
	now := time.Now()
	ledger := Ledger{
		ID:           primitive.NewObjectID().Hex(),
		Balance:      0,
		Currency:     request.Currency,
		LastSequence: 0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.store.CreateLedger(ctx, ledger); err != nil {
		return Ledger{}, err
	}

	return ledger, nil
}
