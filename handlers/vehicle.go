package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Vehicle struct {
	VehicleID               int     `json:"vehicle_id"`
	LicensePlate            string  `json:"license_plate"`
	Brand                   string  `json:"brand"`
	LoadCapacity            float64 `json:"load_capacity"`
	CargoVolume             float64 `json:"cargo_volume"`
	Status                  string  `json:"status"`
	AdmissionDangerousCargo bool    `json:"admission_dangerous_cargo"`
}

func GetVehicles(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(`
            SELECT vehicle_id, license_plate, brand, load_capacity, cargo_volume,
                   status, admission_dangerous_cargo
            FROM vehicle ORDER BY vehicle_id LIMIT 100
        `)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var list []Vehicle
		for rows.Next() {
			var v Vehicle
			rows.Scan(&v.VehicleID, &v.LicensePlate, &v.Brand,
				&v.LoadCapacity, &v.CargoVolume, &v.Status, &v.AdmissionDangerousCargo)
			list = append(list, v)
		}
		c.JSON(http.StatusOK, list)
	}
}

func CreateVehicle(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var v Vehicle
		if err := c.ShouldBindJSON(&v); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат: " + err.Error()})
			return
		}

		if v.LicensePlate == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Госномер обязателен"})
			return
		}
		if v.Brand == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Марка обязательна"})
			return
		}

		query := `
            INSERT INTO vehicle (license_plate, brand, load_capacity, cargo_volume, status, admission_dangerous_cargo)
            VALUES ($1, $2, $3, $4, $5, $6)
        `
		_, err := db.Exec(query, v.LicensePlate, v.Brand, v.LoadCapacity,
			v.CargoVolume, v.Status, v.AdmissionDangerousCargo)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка БД: " + err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "ТС добавлено"})
	}
}

func UpdateVehicleStatus(db *sql.DB) gin.HandlerFunc {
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

		_, err = db.Exec(`UPDATE vehicle SET status = $1 WHERE vehicle_id = $2`, req.Status, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Статус ТС обновлён"})
	}
}

func DeleteVehicle(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
			return
		}
		_, err = db.Exec(`DELETE FROM vehicle WHERE vehicle_id = $1`, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "ТС удалено"})
	}
}
