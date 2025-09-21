package ledger

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	LedgerCollection = "ledgers"
)

type (
	LedgerStore interface {
		FindLedgerByID(ctx context.Context, id primitive.ObjectID) (Ledger, error)
		CreateLedger(ctx context.Context, ledger Ledger) error
	}

	ledgerStore struct {
		db *mongo.Database
	}
)

func NewLedgerStore(db *mongo.Database) LedgerStore {
	return &ledgerStore{db: db}
}

func (s *ledgerStore) FindLedgerByID(ctx context.Context, id primitive.ObjectID) (Ledger, error) {
	var ledger Ledger
	err := s.db.Collection(LedgerCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&ledger)
	if err != nil {
		return Ledger{}, err
	}
	return ledger, nil
}

func (s *ledgerStore) CreateLedger(ctx context.Context, ledger Ledger) error {
	_, err := s.db.Collection(LedgerCollection).InsertOne(ctx, ledger)
	return err
}
