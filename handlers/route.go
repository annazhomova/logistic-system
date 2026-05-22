package handlers

import (
	"database/sql"
	"logistic-system/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetRoutes(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		userID, _ := c.Get("user_id")

		var query string
		var rows *sql.Rows
		var err error

		switch role {
		case "Administrator", "Logistician":
			query = `
                SELECT route_id, departure_address_id, delivery_address_id, distance,
                       departure_datetime, delivery_datetime, confirmation_status,
                       vehicle_id, driver_employee_id, logistician_employee_id
                FROM route ORDER BY route_id LIMIT 100
            `
			rows, err = db.Query(query)

		case "Driver":
			// Только маршруты этого водителя
			query = `
                SELECT route_id, departure_address_id, delivery_address_id, distance,
                       departure_datetime, delivery_datetime, confirmation_status,
                       vehicle_id, driver_employee_id, logistician_employee_id
                FROM route
                WHERE driver_employee_id = $1
                ORDER BY route_id LIMIT 100
            `
			rows, err = db.Query(query, userID)

		default:
			c.JSON(http.StatusForbidden, gin.H{"error": "Недостаточно прав"})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var list []models.Route
		for rows.Next() {
			var r models.Route
			rows.Scan(&r.RouteID, &r.DepartureAddressID, &r.DeliveryAddressID,
				&r.Distance, &r.DepartureDatetime, &r.DeliveryDatetime,
				&r.ConfirmationStatus, &r.VehicleID, &r.DriverEmployeeID,
				&r.LogisticianEmployeeID)
			list = append(list, r)
		}
		c.JSON(http.StatusOK, list)
	}
}

func CreateRoute(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var r models.Route
		if err := c.ShouldBindJSON(&r); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат"})
			return
		}

		query := `
            INSERT INTO route (departure_address_id, delivery_address_id, distance,
                               departure_datetime, delivery_datetime, confirmation_status,
                               vehicle_id, driver_employee_id, logistician_employee_id)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        `
		_, err := db.Exec(query, r.DepartureAddressID, r.DeliveryAddressID, r.Distance,
			r.DepartureDatetime, r.DeliveryDatetime, r.ConfirmationStatus,
			r.VehicleID, r.DriverEmployeeID, r.LogisticianEmployeeID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "Маршрут создан"})
	}
}

func ConfirmRoute(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
			return
		}

		_, err = db.Exec(`UPDATE route SET confirmation_status = 'Confirmed' WHERE route_id = $1`, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		var vehicleID, driverID int
		db.QueryRow(`SELECT vehicle_id, driver_employee_id FROM route WHERE route_id = $1`, id).Scan(&vehicleID, &driverID)
		db.Exec(`UPDATE vehicle SET status = 'On route' WHERE vehicle_id = $1`, vehicleID)
		db.Exec(`UPDATE driver SET status = 'On trip' WHERE employee_id = $1`, driverID)

		c.JSON(http.StatusOK, gin.H{"message": "Маршрут подтверждён"})
	}
}

func DeleteRoute(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
			return
		}
		_, err = db.Exec(`DELETE FROM route WHERE route_id = $1`, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Маршрут удалён"})
	}
}
