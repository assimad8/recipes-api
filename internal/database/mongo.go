package database

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// NewMongoClient creates and returns a MongoDB client
func NewMongoClient(ctx context.Context, mongoURI string) *mongo.Client {
	client, err := mongo.Connect(ctx, options.Client().
		ApplyURI(mongoURI).
		SetConnectTimeout(10 * time.Second),
	)
	if err != nil {
		log.Fatalf("MongoDB connection error: %v", err)
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		log.Fatalf("MongoDB ping failed: %v", err)
	}

	log.Println("✅ Connected to MongoDB")
	return client
}

// GetCollection returns a MongoDB collection
func GetCollection(
	client *mongo.Client,
	databaseName string,
	collectionName string,
) *mongo.Collection {
	return client.Database(databaseName).Collection(collectionName)
}
