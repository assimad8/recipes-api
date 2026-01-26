package database

import (
	"context"
	"fmt"
	"log"

	"github.com/go-redis/redis/v8"
)

// NewRedisClient creates and returns a Redis client
func NewRedisClient(
	ctx context.Context,
	host string,
	port string,
	password string,
	db int,
) *redis.Client {

	addr := fmt.Sprintf("%s:%s", host, port)

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("Redis connection error: %v", err)
	}

	log.Println("✅ Connected to Redis")
	return client
}
