package handlers

import (
	"database/sql"
	"logistic-system/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
)

var store = sessions.NewCookieStore([]byte("super-secret-key-2024"))

func ServeLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

func Login(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		login := c.PostForm("login")
		password := c.PostForm("password")

		var user models.User
		query := `SELECT user_id, login, pass, role FROM users WHERE login = $1`
		err := db.QueryRow(query, login).Scan(&user.UserID, &user.Login, &user.Pass, &user.Role)
		if err != nil {
			c.HTML(http.StatusOK, "login.html", gin.H{"error": "Неверный логин или пароль"})
			return
		}

		if password != user.Pass {
			c.HTML(http.StatusOK, "login.html", gin.H{"error": "Неверный логин или пароль"})
			return
		}

		session, _ := store.Get(c.Request, "session")
		session.Values["user_id"] = user.UserID
		session.Values["login"] = user.Login
		session.Values["role"] = user.Role
		session.Save(c.Request, c.Writer)

		switch user.Role {
		case "Administrator":
			c.Redirect(302, "/admin")
		case "Logistician":
			c.Redirect(302, "/logistician")
		case "Driver":
			c.Redirect(302, "/driver")
		default:
			c.Redirect(302, "/login")
		}
	}
}

func Logout(c *gin.Context) {
	session, _ := store.Get(c.Request, "session")
	session.Options.MaxAge = -1
	session.Save(c.Request, c.Writer)
	c.Redirect(302, "/login")
}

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
			c.String(403, "Доступ запрещён. Ваша роль: "+role)
			c.Abort()
			return
		}

		c.Set("user_id", session.Values["user_id"])
		c.Set("login", session.Values["login"])
		c.Set("role", role)
		c.Next()
	}
}

func APIAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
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
}

func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			println("RoleMiddleware: роль не найдена в контексте")
			c.JSON(http.StatusForbidden, gin.H{"error": "Роль не определена"})
			c.Abort()
			return
		}
		roleStr := role.(string)
		println("RoleMiddleware: текущая роль =", roleStr, "разрешённые =", allowedRoles)
		for _, r := range allowedRoles {
			if roleStr == r {
				c.Next()
				return
			}
		}
		c.JSON(http.StatusForbidden, gin.H{"error": "Недостаточно прав. Ваша роль: " + roleStr})
		c.Abort()
	}
}

// RedirectToLogin перенаправляет на страницу входа
func RedirectToLogin(c *gin.Context) {
	c.Redirect(302, "/login")
}
