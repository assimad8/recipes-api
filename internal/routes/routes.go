package routes

import (
	"fmt"
	"log"
	"os"

	"github.com/assimad8/recipes-api/internal/config"
	"github.com/assimad8/recipes-api/internal/handlers"
	"github.com/assimad8/recipes-api/internal/middleware"

	_ "github.com/assimad8/recipes-api/internal/docs"
	"github.com/gin-contrib/sessions"
	redisStore "github.com/gin-contrib/sessions/redis"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Setup(cfg *config.Config) *gin.Engine {
	// Router
	router := gin.Default()

	authHandler := handlers.NewAuthHandler(cfg)
	recipesHandler := handlers.NewRecipesHandler(cfg)

	// Configure session store
	store, err := redisStore.NewStore(
		10,
		"tcp",
		fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT")),
		"",// username
		os.Getenv("REDIS_PASSWORD"),
		[]byte(os.Getenv("REDIS_STORE_SECRET")),
	)
	
	if err != nil {
		log.Fatalf("Failed to create Redis store: %s", err)
	}

	router.Use(sessions.Sessions("recipes_api", store))

	api := router.Group("/")
	{
		api.POST("/signin", authHandler.SignInHandler)
		api.GET("/recipes", recipesHandler.ListRecipesHandler)
	}

	protected := router.Group("/")
	protected.Use(middleware.Auth0Middleware())
	{
		protected.POST("/signout", authHandler.SignOutHandler)
		protected.POST("/recipes", recipesHandler.NewRecipeHandler)
		protected.PUT("/recipes/:id", recipesHandler.UpdateRecipeHandler)
		protected.DELETE("/recipes/:id", recipesHandler.DeleteRecipeHandler)
		protected.GET("/recipes/search", recipesHandler.SearchRecipesHandler)
	}

	// Swagger
	router.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(swaggerFiles.Handler),
	)
	return router
}
