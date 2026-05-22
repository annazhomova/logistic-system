package models

import "time"

type User struct {
	UserID int    `json:"user_id"`
	Login  string `json:"login"`
	Pass   string `json:"pass,omitempty"`
	Role   string `json:"role"`
}

type Cargo struct {
	CargoID   int     `json:"cargo_id"`
	CargoName string  `json:"cargo_name"`
	Weight    float64 `json:"weight"`
	Volume    float64 `json:"volume"`
	CargoType string  `json:"cargo_type"`
	Status    string  `json:"status"`
	ClientID  int     `json:"client_id"`
}

type Route struct {
	RouteID               int       `json:"route_id"`
	DepartureAddressID    int       `json:"departure_address_id"`
	DeliveryAddressID     int       `json:"delivery_address_id"`
	Distance              float64   `json:"distance"`
	DepartureDatetime     time.Time `json:"departure_datetime"`
	DeliveryDatetime      time.Time `json:"delivery_datetime"`
	ConfirmationStatus    string    `json:"confirmation_status"`
	VehicleID             int       `json:"vehicle_id"`
	DriverEmployeeID      int       `json:"driver_employee_id"`
	LogisticianEmployeeID int       `json:"logistician_employee_id"`
}

type Vehicle struct {
	VehicleID               int     `json:"vehicle_id"`
	LicensePlate            string  `json:"license_plate"`
	Brand                   string  `json:"brand"`
	LoadCapacity            float64 `json:"load_capacity"`
	CargoVolume             float64 `json:"cargo_volume"`
	Status                  string  `json:"status"`
	AdmissionDangerousCargo bool    `json:"admission_dangerous_cargo"`
}
