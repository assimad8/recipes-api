package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
)

type Recipe struct {
	ID 				string    `json:id`
	Name 			string    `json:name`
	Tags 			[]string  `json:tags`
	Ingredients 	[]string  `json:ingredients`
	instructions 	[]string  `json:instructions`
	PublishedAt 	time.Time `json:publishedAt`
}

var recipes []Recipe

func init(){
	recipes = make([]Recipe, 0)
	file,_ := os.ReadFile("recipes.json")
	err := json.Unmarshal([]byte(file),&recipes)
	if err!=nil {
		panic(err)
	}
}

func NewRecipeHandler(c *gin.Context){
	var recipe Recipe

	if err:= c.ShouldBindJSON(&recipe);err!=nil{
		c.JSON(http.StatusBadRequest,gin.H{
			"error":err.Error(),
		})
		return
	}
	recipe.ID = xid.New().String()
	recipe.PublishedAt = time.Now()
	recipes = append(recipes, recipe)
	c.JSON(http.StatusCreated,recipe)
}

func ListRecipeHandler(c *gin.Context){
	c.JSON(http.StatusOK,recipes)
}
func UpdateRecipeHandler(c *gin.Context){
	id := c.Param("id")
	var recipe Recipe
	if err:= c.ShouldBindJSON(&recipe);err!=nil {
		c.AbortWithStatusJSON(http.StatusBadRequest,gin.H{
			"error":err.Error(),
		})
		return

	}
	index := -1
	for i,recipe := range recipes{
		if recipe.ID == id {
			index = i
			break
		}
	}
	if index==-1 {
		c.AbortWithStatusJSON(http.StatusNotFound,gin.H{
			"error":"Recipe not found",
		})
		return
	}
	recipes[index] = recipe
	c.JSON(http.StatusOK,recipe)
}

func DeleteRecipeHandler(c *gin.Context){
	id := c.Param("id")
	index:= -1
	for i,recipe := range recipes {
		if recipe.ID == id {
			index = i
			break
		}
	}
	if index==-1 {
		c.AbortWithStatusJSON(http.StatusNotFound,gin.H{
			"error":"Recipe not found",
		})
		return
	}
	recipes = append(recipes[:index],recipes[index+1:]... )
	c.JSON(http.StatusOK,gin.H{
		"message":fmt.Sprintf("Recipe with id [%s] has been delete",recipes[index].ID),
	})
}

func main(){
	router := gin.Default()
	router.PUT("/recipes/:id",UpdateRecipeHandler)
	router.DELETE("/recipes/:id",DeleteRecipeHandler)
	router.POST("/recipes",NewRecipeHandler)
	router.GET("/recipes",ListRecipeHandler)
	router.Run()
}

