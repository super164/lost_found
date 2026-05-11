package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"lost-found-server/internal/app"
	"lost-found-server/internal/models"
)

const userKey = "user"

func AuthRequired(a *app.App) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		token, err := jwt.ParseWithClaims(tokenStr, &app.Claims{}, func(token *jwt.Token) (interface{}, error) {
			return a.JWTSecret, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
			c.Abort()
			return
		}
		claims, ok := token.Claims.(*app.Claims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
			c.Abort()
			return
		}

		var u models.User
		if err := a.DB.First(&u, claims.UID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "account_deleted", "reason": "deleted"})
			c.Abort()
			return
		}
		if u.Disabled {
			c.JSON(http.StatusForbidden, gin.H{"message": "account_disabled", "reason": "disabled"})
			c.Abort()
			return
		}
		if u.TokenVersion != claims.TokenVersion {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "token_revoked", "reason": "revoked"})
			c.Abort()
			return
		}

		c.Set(userKey, &u)
		c.Next()
	}
}

func CurrentUser(c *gin.Context) *models.User {
	v, ok := c.Get(userKey)
	if !ok {
		return nil
	}
	u, _ := v.(*models.User)
	return u
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		u := CurrentUser(c)
		if u == nil || u.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"message": "forbidden"})
			c.Abort()
			return
		}
		c.Next()
	}
}

