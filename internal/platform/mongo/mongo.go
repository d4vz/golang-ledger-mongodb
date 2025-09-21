package mongo

import (
	"context"
	"log"

	"github.com/d4vz/golang-ledger-mongodb/internal/config"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Mongo struct {
	Client *mongo.Client
}

func NewMongo(config *config.Config) *Mongo {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(config.MongoURI))

	if err != nil {
		log.Fatal(err)
	}

	return &Mongo{Client: client}
}
