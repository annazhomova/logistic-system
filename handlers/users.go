package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetUsers(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(`SELECT user_id, login, role FROM users ORDER BY user_id`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var users []gin.H
		for rows.Next() {
			var id int
			var login, role string
			rows.Scan(&id, &login, &role)
			users = append(users, gin.H{
				"user_id": id,
				"login":   login,
				"role":    role,
			})
		}
		c.JSON(http.StatusOK, users)
	}
}

func CreateUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Login    string `json:"login"`
			Password string `json:"password"`
			Role     string `json:"role"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат"})
			return
		}

		// Проверка на существование пользователя
		var exists int
		db.QueryRow(`SELECT COUNT(*) FROM users WHERE login = $1`, req.Login).Scan(&exists)
		if exists > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "Пользователь с таким логином уже существует"})
			return
		}

		query := `INSERT INTO users (login, pass, role) VALUES ($1, $2, $3)`
		_, err := db.Exec(query, req.Login, req.Password, req.Role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "Пользователь создан"})
	}
}

func DeleteUser(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
			return
		}

		_, err = db.Exec(`DELETE FROM users WHERE user_id = $1`, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Пользователь удалён"})
	}
}

func GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
		return
	}

	login, _ := c.Get("login")
	role, _ := c.Get("role")

	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"login":   login,
		"role":    role,
	})
}
