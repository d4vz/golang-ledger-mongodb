package transactions

import (
	"context"
	"errors"

	"github.com/d4vz/golang-ledger-mongodb/internal/ledger"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	TransactionCollection = "transactions"
	LedgerCollection      = "ledgers"
)

type (
	TransactionStore interface {
		ApplyTransaction(ctx context.Context, ledger *ledger.Ledger, transaction Transaction) error
	}

	transactionStore struct {
		db *mongo.Database
	}
)

func NewTransactionStore(db *mongo.Database) TransactionStore {
	return &transactionStore{db: db}
}

func (s *transactionStore) ApplyTransaction(ctx context.Context, ledger *ledger.Ledger, transaction Transaction) error {
	session, err := s.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	callback := func(sessCtx mongo.SessionContext) (any, error) {
		transactionCollection := s.db.Collection(TransactionCollection)

		if _, err := transactionCollection.InsertOne(sessCtx, transaction); err != nil {
			return nil, err
		}

		ledgerCollection := s.db.Collection(LedgerCollection)
		filter := bson.M{"_id": ledger.ID, "last_sequence": ledger.LastSequence - 1}

		update := bson.M{
			"$set": bson.M{"balance": ledger.Balance, "last_sequence": ledger.LastSequence},
		}

		result, err := ledgerCollection.UpdateOne(sessCtx, filter, update)

		if errors.Is(err, mongo.ErrNoDocuments) || result.MatchedCount == 0 {
			return nil, ErrLedgerSequenceMismatch
		}

		if err != nil {
			return nil, err
		}

		return nil, nil
	}

	_, err = session.WithTransaction(ctx, callback)
	return err
}
