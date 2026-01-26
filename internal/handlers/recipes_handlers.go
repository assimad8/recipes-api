package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/assimad8/recipes-api/internal/config"
	"github.com/assimad8/recipes-api/internal/models"
	"github.com/go-redis/redis/v8"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type RecipesHandler struct {
	collection *mongo.Collection
	ctx			context.Context
	redisClient *redis.Client
}

func NewRecipesHandler(cfg *config.Config) *RecipesHandler {
	return &RecipesHandler{
		ctx: cfg.Context,
		collection: cfg.RecipesCollection,
		redisClient:cfg.RedisClient,
	}
}

// NewRecipeHandler godoc
// @Summary Create a new recipe
// @Description Create a new recipe and store it
// @Tags recipes
// @Accept json
// @Produce json
// @Param recipe body models.Recipe true "models.Recipe to create"
// @Success 201 {object} models.Recipe
// @Failure 400 {object} map[string]string
// @Router /recipes [post]
func (handler *RecipesHandler) NewRecipeHandler(c *gin.Context) {
	var recipe models.Recipe
	if err := c.ShouldBindJSON(&recipe); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	recipe.ID = primitive.NewObjectID()
	recipe.PublishedAt = time.Now()
	_,err := handler.collection.InsertOne(handler.ctx,recipe)
	if err!=nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError,gin.H{
			"error":"Error while inserting a new recipe",
		})
		return
	} 
	log.Println("Remove data from Redis")
	handler.redisClient.Del(handler.ctx,"recipes")
	c.JSON(http.StatusCreated, recipe)
}

// GetRecipeHandler godoc
// @Summary Get a recipe by ID
// @Description Get a single recipe by its ID from MongoDB
// @Tags recipes
// @Accept json
// @Produce json
// @Param id path string true "models.Recipe ID"
// @Success 200 {object} models.Recipe
// @Failure 400 {object} map[string]string "Invalid recipe ID"
// @Failure 404 {object} map[string]string "models.Recipe not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /recipes/{id} [get]
func (handler *RecipesHandler) GetRecipeHandler(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id parameter is required"})
		return
	}

	// Convert string id to MongoDB ObjectID
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid recipe id"})
		return
	}

	var recipe models.Recipe
	err = handler.collection.FindOne(handler.ctx, bson.M{"_id": objectID}).Decode(&recipe)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "recipe not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, recipe)
}


// ListRecipesHandler godoc
// @Summary List all recipes
// @Description Get all recipes
// @Tags recipes
// @Produce json
// @Success 200 {array} models.Recipe
// @Router /recipes [get]
func (handler *RecipesHandler) ListRecipesHandler(c *gin.Context) {
	val,err := handler.redisClient.Get(handler.ctx,"recipes").Result()
	if err == redis.Nil {
		log.Println("Request to MongoDB")
		cur ,err:= handler.collection.Find(handler.ctx,bson.M{})
		if err!=nil{
			c.AbortWithStatusJSON(http.StatusInternalServerError,gin.H{
				"error":err.Error(),
			})
			return
		}
		defer cur.Close(handler.ctx)
		recipes := make([]models.Recipe,0)
		for cur.Next(handler.ctx){
			var recipe models.Recipe
			cur.Decode(&recipe)
			recipes = append(recipes, recipe)
		}
		data,_ := json.Marshal(recipes)
		handler.redisClient.Set(handler.ctx,"recipes",string(data),0)
		c.JSON(http.StatusOK, recipes)
	}else if err!=nil{
		c.AbortWithStatusJSON(http.StatusInternalServerError,gin.H{
			"error":err.Error(),
		})
		return
	}else {
		log.Println("Request to Redis")
		recipes := make([]models.Recipe,0)
		json.Unmarshal([]byte(val),&recipes)
		c.JSON(http.StatusOK,recipes)
	}
}


// UpdateRecipeHandler godoc
// @Summary Update a recipe
// @Description Update an existing recipe by ID
// @Tags recipes
// @Accept json
// @Produce json
// @Param id path string true "models.Recipe ID"
// @Param recipe body models.Recipe true "Updated recipe"
// @Success 200 {object} models.Recipe
// @Failure 400 {object} map[string]string
// @Router /recipes/{id} [put]
func (handler *RecipesHandler) UpdateRecipeHandler(c *gin.Context) {
    id := c.Param("id")

    // Validate ObjectID
    _, err := primitive.ObjectIDFromHex(id)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid recipe ID",
        })
        return
    }

    var recipe models.Recipe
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

    result, err := handler.collection.UpdateOne(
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
	log.Println("Remove data from Redis")
	handler.redisClient.Del(handler.ctx,"recipes")
    c.JSON(http.StatusOK, gin.H{
        "message": "Recipe has been updated",
    })
}


// DeleteRecipeHandler godoc
// @Summary Delete a recipe
// @Description Delete a recipe by ID
// @Tags recipes
// @Produce json
// @Param id path string true "models.Recipe ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /recipes/{id} [delete]
func (handler *RecipesHandler) DeleteRecipeHandler(c *gin.Context) {
	id := c.Param("id")
	// Validate ObjectID
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid recipe ID",
		})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := handler.collection.DeleteOne(ctx, bson.M{
		"_id": objectID,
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
	log.Println("Remove data from Redis")
	handler.redisClient.Del(handler.ctx,"recipes")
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
// @Success 200 {array} models.Recipe
// @Router /recipes/search [get]
func (handler *RecipesHandler) SearchRecipesHandler(c *gin.Context) {
	tag := c.Query("tag")

	if tag == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "tag query parameter is required",
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := handler.collection.Find(ctx, bson.M{
		"tags": tag,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	defer cursor.Close(ctx)

	var recipes []models.Recipe
	if err := cursor.All(ctx, &recipes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, recipes)
}