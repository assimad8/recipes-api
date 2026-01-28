// Package main implements the Recipes API
package main

import (
	"context"
	"log"
	"os"
	"strconv"

	"github.com/assimad8/recipes-api/internal/config"
	"github.com/assimad8/recipes-api/internal/database"
	"github.com/assimad8/recipes-api/internal/middleware"
	"github.com/assimad8/recipes-api/internal/routes"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	ctx := context.Background()

	// MongoDB
	mongoClient := database.NewMongoClient(
		ctx,
		os.Getenv("MONGO_URI"),
	)

	recipesCollection := database.GetCollection(
		mongoClient,
		os.Getenv("MONGO_DATABASE"),
		"recipes",
	)

	usersCollection := database.GetCollection(
		mongoClient,
		os.Getenv("MONGO_DATABASE"),
		"users",
	)

	// Redis
	redisDB, err := strconv.Atoi(os.Getenv("REDIS_DB"))
	if err != nil {
		log.Fatal("Invalid REDIS_DB value")
	}

	redisClient := database.NewRedisClient(
		ctx,
		os.Getenv("REDIS_HOST"),
		os.Getenv("REDIS_PORT"),
		os.Getenv("REDIS_PASSWORD"),
		redisDB,
	)

	// Config struct to pass dependencies
	cfg := &config.Config{
		Context:          ctx,
		RecipesCollection: recipesCollection,
		UsersCollection:   usersCollection,
		RedisClient:      redisClient,
	}

	middleware.InitAuth0()

	router := routes.Setup(cfg)

	log.Println("🚀 Server running on https://localhost:443")
	if err := router.RunTLS(":443","./certs/cert.pem","./certs/key.pem"); err != nil {
		log.Fatal(err)
	}
}
