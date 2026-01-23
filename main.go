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
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/xid"

	ginSwagger "github.com/swaggo/gin-swagger"
    swaggerFiles "github.com/swaggo/files"
    _ "github.com/assimad8/recipes-api/docs"
)

// Recipe represents a recipe object
type Recipe struct {
	ID           string    `json:"id" example:"1"`
	Name         string    `json:"name" example:"Pasta"`
	Tags         []string  `json:"tags" example:"[italian, easy]"`
	Ingredients  []string  `json:"ingredients" example:"[tomato, pasta, olive oil]"`
	Instructions []string  `json:"instructions" example:"[boil pasta, cook sauce]"`
	PublishedAt  time.Time `json:"publishedAt" example:"2026-01-23T12:34:56Z"`
}

var recipes []Recipe

func init() {
	recipes = make([]Recipe, 0)
	file, _ := os.ReadFile("recipes.json")
	err := json.Unmarshal([]byte(file), &recipes)
	if err != nil {
		panic(err)
	}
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
	recipe.ID = xid.New().String()
	recipe.PublishedAt = time.Now()
	recipes = append(recipes, recipe)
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
// @Failure 404 {object} map[string]string
// @Router /recipes/{id} [put]
func UpdateRecipeHandler(c *gin.Context) {
	id := c.Param("id")
	var recipe Recipe
	if err := c.ShouldBindJSON(&recipe); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	index := -1
	for i, r := range recipes {
		if r.ID == id {
			index = i
			break
		}
	}
	if index == -1 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Recipe not found"})
		return
	}

	recipes[index] = recipe
	c.JSON(http.StatusOK, recipe)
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
	index := -1
	for i, r := range recipes {
		if r.ID == id {
			index = i
			break
		}
	}
	if index == -1 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Recipe not found"})
		return
	}
	recipes = append(recipes[:index], recipes[index+1:]...)
	c.JSON(http.StatusOK, map[string]string{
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
	listOfRecipes := make([]Recipe, 0)
	for _, r := range recipes {
		if slices.Contains(r.Tags, tag) {
			listOfRecipes = append(listOfRecipes, r)
		}
	}
	c.JSON(http.StatusOK, listOfRecipes)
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
