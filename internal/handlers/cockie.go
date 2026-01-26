package handlers

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
)

func SaveCockie(c *gin.Context,username string) error {
	sessionToken := xid.New().String()
	session := sessions.Default(c)
	session.Set("username", username)
	session.Set("token", sessionToken)
	
	return session.Save()
}
