package ledger

import (
	"time"
)

type (
	Ledger struct {
		ID           string    `json:"id" bson:"_id"`
		Balance      int64     `json:"balance" bson:"balance"`
		Currency     string    `json:"currency" bson:"currency"`
		LastSequence int64     `json:"last_sequence" bson:"last_sequence"`
		CreatedAt    time.Time `json:"created_at" bson:"created_at"`
		UpdatedAt    time.Time `json:"updated_at" bson:"updated_at"`
	}
)

func (l *Ledger) ApplyTransaction(amount int64) (int64, int64) {
	l.Balance += amount
	l.LastSequence++
	l.UpdatedAt = time.Now()
	return l.LastSequence, l.Balance
}
