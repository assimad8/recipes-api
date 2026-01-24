// @title Recipes API
// @version 1.0
// @description API for managing recipes (create, list, update, delete, search)
// @termsOfService http://example.com/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /

// Package main implements a simple recipes API in Gin
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	_ "github.com/assimad8/recipes-api/docs"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Recipe represents a recipe object
type Recipe struct {
	// swagger:ignore
	ID           string    `json:"id" bson:"_id" example:"1"`
	Name         string    `json:"name" bson:"name" example:"Pasta"`
	Tags         []string  `json:"tags" bson:"tags" example:"[italian, easy]"`
	Ingredients  []string  `json:"ingredients" bson:"ingredients" example:"[tomato, pasta, olive oil]"`
	Instructions []string  `json:"instructions" bson:"instructions" example:"[boil pasta, cook sauce]"`
	PublishedAt  time.Time `json:"publishedAt" bson:"publishedAt" example:"2026-01-23T12:34:56Z"`
}


var ctx context.Context
var client *mongo.Client
var collection *mongo.Collection

func init() {
	err := godotenv.Load()
	if err!=nil {
		log.Fatal(err)
	}

	ctx = context.Background()
	client,err = mongo.Connect(ctx,options.Client().ApplyURI(os.Getenv("MONGO_URI")))
	if err!=nil {
		log.Fatalf("Failed to connect to database: %s\n",err.Error())
	}
	if err = client.Ping(context.TODO(),readpref.Primary());err!=nil {
		log.Fatal(err)
	}
	log.Println("Connected to MongoDB")
	collection = client.Database(os.Getenv(       "MONGO_DATABASE")).Collection("recipes")
}

// NewRecipeHandler godoc
// @Summary Create a new recipe
// @Description Create a new recipe and store it
// @Tags recipes
// @Accept json
// @Produce json
// @Param recipe body Recipe true "Recipe to create"
// @Success 201 {object} Recipe
// @Failure 400 {object} map[string]string
// @Router /recipes [post]
func NewRecipeHandler(c *gin.Context) {
	var recipe Recipe
	if err := c.ShouldBindJSON(&recipe); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	recipe.ID = primitive.NewObjectID().Hex()
	recipe.PublishedAt = time.Now()
	_,err := collection.InsertOne(ctx,recipe)
	if err!=nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError,gin.H{
			"error":"Error while inserting a new recipe",
		})
		return
	} 
	c.JSON(http.StatusCreated, recipe)
}

// ListRecipesHandler godoc
// @Summary List all recipes
// @Description Get all recipes
// @Tags recipes
// @Produce json
// @Success 200 {array} Recipe
// @Router /recipes [get]
func ListRecipesHandler(c *gin.Context) {
	cur ,err:= collection.Find(ctx,bson.M{})
	if err!=nil{
		c.AbortWithStatusJSON(http.StatusInternalServerError,gin.H{
			"error":err.Error(),
		})
		return
	}
	defer cur.Close(ctx)
	recipes := make([]Recipe,0)
	for cur.Next(ctx){
		var recipe Recipe
		cur.Decode(&recipe)
		recipes = append(recipes, recipe)
	}
	c.JSON(http.StatusOK, recipes)
}

// UpdateRecipeHandler godoc
// @Summary Update a recipe
// @Description Update an existing recipe by ID
// @Tags recipes
// @Accept json
// @Produce json
// @Param id path string true "Recipe ID"
// @Param recipe body Recipe true "Updated recipe"
// @Success 200 {object} Recipe
// @Failure 400 {object} map[string]string
// @Router /recipes/{id} [put]
func UpdateRecipeHandler(c *gin.Context) {
    id := c.Param("id")

    // Validate ObjectID
    _, err := primitive.ObjectIDFromHex(id)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid recipe ID",
        })
        return
    }

    var recipe Recipe
    if err := c.ShouldBindJSON(&recipe); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    update := bson.M{
        "$set": bson.M{
            "name":         recipe.Name,
            "instructions": recipe.Instructions,
            "ingredients":  recipe.Ingredients,
            "tags":         recipe.Tags,
            "updatedAt":    time.Now(),
        },
    }

    result, err := collection.UpdateOne(
        ctx,
        bson.M{"_id": id},
        update,
    )

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": err.Error(),
        })
        return
    }

    if result.MatchedCount == 0 {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Recipe not found",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Recipe has been updated",
    })
}


// DeleteRecipeHandler godoc
// @Summary Delete a recipe
// @Description Delete a recipe by ID
// @Tags recipes
// @Produce json
// @Param id path string true "Recipe ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /recipes/{id} [delete]
func DeleteRecipeHandler(c *gin.Context) {
	id := c.Param("id")
	// Validate ObjectID
	_, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid recipe ID",
		})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := collection.DeleteOne(ctx, bson.M{
		"_id": id,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	if result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Recipe not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Recipe with id [%s] has been deleted", id),
	})
}


// SearchRecipesHandler godoc
// @Summary Search recipes by tag
// @Description Get recipes that contain a specific tag
// @Tags recipes
// @Produce json
// @Param tag query string true "Tag to search"
// @Success 200 {array} Recipe
// @Router /recipes/search [get]
func SearchRecipesHandler(c *gin.Context) {
	tag := c.Query("tag")

	if tag == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "tag query parameter is required",
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{
		"tags": tag,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	defer cursor.Close(ctx)

	var recipes []Recipe
	if err := cursor.All(ctx, &recipes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, recipes)
}


func main() {
	router := gin.Default()

	router.POST("/recipes", NewRecipeHandler)
	router.GET("/recipes", ListRecipesHandler)
	router.PUT("/recipes/:id", UpdateRecipeHandler)
	router.DELETE("/recipes/:id", DeleteRecipeHandler)
	router.GET("/recipes/search", SearchRecipesHandler)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.Run()
}
