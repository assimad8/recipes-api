package middleware

import (
	"fmt"
	"log"
	"net/http"
	"os"

	auth0 "github.com/auth0-community/go-auth0"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gopkg.in/square/go-jose.v2"
)


var auth0Validator *auth0.JWTValidator

func InitAuth0() {
	domain := os.Getenv("AUTH0_DOMAIN")
	audience := os.Getenv("AUTH0_API_IDENTIFIER")

	if domain == "" || audience == "" {
		log.Fatal("AUTH0_DOMAIN or AUTH0_API_IDENTIFIER not set")
	}

	issuer := fmt.Sprintf("https://%s/", domain)

	jwksURI := fmt.Sprintf("%s.well-known/jwks.json", issuer)

	client := auth0.NewJWKClient(
		auth0.JWKClientOptions{URI: jwksURI},
		nil,
	)

	configuration := auth0.NewConfiguration(
		client,
		[]string{audience},
		issuer,
		jose.RS256,
	)

	auth0Validator = auth0.NewValidator(configuration, nil)
}



func Auth0Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Missing Authorization header",
			})
			return
		}

		_, err := auth0Validator.ValidateRequest(c.Request)
		if err != nil {
			log.Println("Auth0 validation error:", err)

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid or expired token",
			})
			return
		}

		c.Next()
	}
}
func CockiesAuthMiddleware() gin.HandlerFunc {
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


