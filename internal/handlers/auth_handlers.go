package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/assimad8/recipes-api/internal/config"
	"github.com/assimad8/recipes-api/internal/models"

	"github.com/rs/xid"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuthHandler struct {
	Collection 	*mongo.Collection
	ctx 		context.Context
}

type Claims struct {
	Username string `json:"username"`
	jwt.StandardClaims
}

type JWTOutput struct {
	Token string `json:"token"`
	Expires time.Time `json:"expires"`
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		ctx: cfg.Context,
		Collection:cfg.UsersCollection,
	}
}

func (handler *AuthHandler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		sessionToken := session.Get("token")
		if sessionToken==nil{
			c.AbortWithStatusJSON(http.StatusUnauthorized,gin.H{
				"message":"Not logged",
			})
			return 
		}
		c.Next()
	}
}

func (handler *AuthHandler) SignInHandler(c *gin.Context){
	var user models.User
	if err := c.ShouldBindJSON(&user);err!=nil {
		c.AbortWithStatusJSON(http.StatusBadRequest,gin.H{
			"error":err.Error(),
		})
		return
	}
	hash := sha256.Sum256([]byte(user.Password))
	cur := handler.Collection.FindOne(handler.ctx,bson.M{
		"username":user.Username,
		"password":hex.EncodeToString(hash[:]),
	})

	if cur.Err() != nil{
		c.AbortWithStatusJSON(http.StatusBadRequest,gin.H{
			"error":"Invalid username or password",
		})
		return
	}

	sessionToken := xid.New().String()
	session := sessions.Default(c)
	session.Set("username", user.Username)
	session.Set("token", sessionToken)
	if err := session.Save(); err != nil {
		c.JSON(500, gin.H{"error": "Failed to save session"})
		return
	}

	c.JSON(http.StatusOK,gin.H{"message": "Signed in successfully"})
}

func (handler *AuthHandler) SignOutHandler(c *gin.Context) {
    session := sessions.Default(c)
    session.Clear()
    
    if err := session.Save(); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to save session",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Signed out successfully",
    })
}
