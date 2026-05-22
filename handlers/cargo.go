package handlers

import (
	"database/sql"
	"logistic-system/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetCargoList(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		userID, _ := c.Get("user_id")

		var query string
		var rows *sql.Rows
		var err error

		switch role {
		case "Administrator", "Logistician":
			query = `SELECT cargo_id, cargo_name, weight, volume, cargo_type, status, client_id 
                     FROM cargo ORDER BY cargo_id LIMIT 100`
			rows, err = db.Query(query)

		case "Driver":
			// Только грузы, назначенные на маршруты этого водителя
			query = `
                SELECT DISTINCT c.cargo_id, c.cargo_name, c.weight, c.volume, c.cargo_type, c.status, c.client_id
                FROM cargo c
                JOIN cargo_assignment ca ON c.cargo_id = ca.cargo_id
                JOIN route_point rp ON ca.route_point_id = rp.route_point_id
                JOIN route r ON rp.route_id = r.route_id
                WHERE r.driver_employee_id = $1
                LIMIT 100
            `
			rows, err = db.Query(query, userID)

		case "Client":
			query = `SELECT cargo_id, cargo_name, weight, volume, cargo_type, status, client_id 
                     FROM cargo WHERE client_id = $1 LIMIT 100`
			rows, err = db.Query(query, userID)

		default:
			c.JSON(http.StatusForbidden, gin.H{"error": "Неизвестная роль"})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var list []models.Cargo
		for rows.Next() {
			var item models.Cargo
			rows.Scan(&item.CargoID, &item.CargoName, &item.Weight,
				&item.Volume, &item.CargoType, &item.Status, &item.ClientID)
			list = append(list, item)
		}
		c.JSON(http.StatusOK, list)
	}
}

func CreateCargo(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var cargo models.Cargo
		if err := c.ShouldBindJSON(&cargo); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат"})
			return
		}

		query := `INSERT INTO cargo (cargo_name, weight, volume, cargo_type, status, client_id)
                  VALUES ($1, $2, $3, $4, $5, $6)`
		_, err := db.Exec(query, cargo.CargoName, cargo.Weight, cargo.Volume,
			cargo.CargoType, cargo.Status, cargo.ClientID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "Груз добавлен"})
	}
}

func UpdateCargoStatus(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
			return
		}

		var req struct {
			Status string `json:"status"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат"})
			return
		}

		_, err = db.Exec(`UPDATE cargo SET status = $1 WHERE cargo_id = $2`, req.Status, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Статус обновлён"})
	}
}

func DeleteCargo(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
			return
		}
		_, err = db.Exec(`DELETE FROM cargo WHERE cargo_id = $1`, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Груз удалён"})
	}
}
