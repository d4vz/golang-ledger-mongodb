package transactions

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type (
	Transaction struct {
		ID             primitive.ObjectID `json:"id" bson:"_id"`
		LedgerID       primitive.ObjectID `json:"ledger_id" bson:"ledger_id"`
		IdempotencyKey string             `json:"idempotency_key" bson:"idempotency_key"`
		Sequence       int64              `json:"sequence" bson:"sequence"`
		Amount         int64              `json:"amount" bson:"amount"`
		Currency       string             `json:"currency" bson:"currency"`
		Timestamp      time.Time          `json:"timestamp" bson:"timestamp"`
	}
)
