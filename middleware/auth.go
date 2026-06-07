package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
)

var store = sessions.NewCookieStore([]byte("session-secret"))

func AuthMiddleware(allowedRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, err := store.Get(c.Request, "session")
		if err != nil || session.Values["user_id"] == nil {
			c.Redirect(302, "/login")
			c.Abort()
			return
		}

		role := session.Values["role"].(string)
		if role != allowedRole {
			c.String(http.StatusForbidden, "Доступ запрещён")
			c.Abort()
			return
		}

		c.Set("user_id", session.Values["user_id"])
		c.Set("login", session.Values["login"])
		c.Set("role", role)
		c.Next()
	}
}

func APIAuthMiddleware(c *gin.Context) {
	session, err := store.Get(c.Request, "session")
	if err != nil || session.Values["user_id"] == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
		c.Abort()
		return
	}

	c.Set("user_id", session.Values["user_id"])
	c.Set("login", session.Values["login"])
	c.Set("role", session.Values["role"])
	c.Next()
}

func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Роль не определена"})
			c.Abort()
			return
		}
		roleStr := role.(string)
		for _, r := range allowedRoles {
			if roleStr == r {
				c.Next()
				return
			}
		}
		c.JSON(http.StatusForbidden, gin.H{"error": "Недостаточно прав"})
		c.Abort()
	}
}
