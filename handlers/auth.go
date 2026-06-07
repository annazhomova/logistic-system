package handlers

import (
	"logistic-system/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
)

var store = sessions.NewCookieStore([]byte("session-secret"))

func ServeLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

func Login(svc *services.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		login := c.PostForm("login")
		password := c.PostForm("password")

		user, err := svc.GetUserByLogin(login)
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

func RedirectToLogin(c *gin.Context) {
	c.Redirect(302, "/login")
}
