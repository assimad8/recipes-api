// models/recipe.go
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Recipe represents a recipe object
type Recipe struct {
	// swagger:ignore
	ID           primitive.ObjectID `json:"id" bson:"_id" example:"1"`
	Name         string             `json:"name" bson:"name" example:"Pasta"`
	Tags         []string           `json:"tags" bson:"tags" example:"[italian, easy]"`
	Ingredients  []string           `json:"ingredients" bson:"ingredients" example:"[tomato, pasta, olive oil]"`
	Instructions []string           `json:"instructions" bson:"instructions" example:"[boil pasta, cook sauce]"`
	PublishedAt  time.Time          `json:"publishedAt" bson:"publishedAt" example:"2026-01-23T12:34:56Z"`
}
