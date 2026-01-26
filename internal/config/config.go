package config

import (
	"context"

	"github.com/go-redis/redis/v8"
	"go.mongodb.org/mongo-driver/mongo"
)

type Config struct {
	Context           context.Context
	RecipesCollection *mongo.Collection
	UsersCollection   *mongo.Collection
	RedisClient       *redis.Client
}
