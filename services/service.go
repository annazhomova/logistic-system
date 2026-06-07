package services

import (
	"errors"
	"logistic-system/database"
	"logistic-system/models"
)

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

// ========== AUTH ==========
func (s *Service) GetUserByLogin(login string) (*models.User, error) {
	var user models.User
	err := s.db.Conn.QueryRow(`SELECT user_id, login, pass, role FROM users WHERE login = $1`, login).
		Scan(&user.UserID, &user.Login, &user.Pass, &user.Role)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ========== CARGO ==========
// Для администратора и логиста — все грузы, сортировка по ID
func (s *Service) GetAllCargo() ([]models.Cargo, error) {
	rows, err := s.db.Conn.Query(`
        SELECT cargo_id, cargo_name, weight, volume, cargo_type, status, client_id
        FROM cargo ORDER BY cargo_id LIMIT 100
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Cargo
	for rows.Next() {
		var c models.Cargo
		if err := rows.Scan(&c.CargoID, &c.CargoName, &c.Weight, &c.Volume,
			&c.CargoType, &c.Status, &c.ClientID); err != nil {
			continue
		}
		list = append(list, c)
	}
	return list, nil
}

// Для водителя — только грузы, назначенные на его маршруты, сортировка по ID
func (s *Service) GetCargoByDriverID(driverEmployeeID int) ([]models.Cargo, error) {
	rows, err := s.db.Conn.Query(`
        SELECT DISTINCT c.cargo_id, c.cargo_name, c.weight, c.volume, c.cargo_type, c.status, c.client_id
        FROM cargo c
        JOIN cargo_assignment ca ON c.cargo_id = ca.cargo_id
        JOIN route_point rp ON ca.route_point_id = rp.route_point_id
        JOIN route r ON rp.route_id = r.route_id
        WHERE r.driver_employee_id = $1
        ORDER BY c.cargo_id
        LIMIT 100
    `, driverEmployeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Cargo
	for rows.Next() {
		var c models.Cargo
		if err := rows.Scan(&c.CargoID, &c.CargoName, &c.Weight, &c.Volume,
			&c.CargoType, &c.Status, &c.ClientID); err != nil {
			continue
		}
		list = append(list, c)
	}
	return list, nil
}

func (s *Service) CreateCargo(cargo models.Cargo) error {
	query := `INSERT INTO cargo (cargo_name, weight, volume, cargo_type, status, client_id)
              VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := s.db.Conn.Exec(query, cargo.CargoName, cargo.Weight, cargo.Volume,
		cargo.CargoType, cargo.Status, cargo.ClientID)
	return err
}

func (s *Service) UpdateCargoStatus(id int, status string) error {
	_, err := s.db.Conn.Exec(`UPDATE cargo SET status = $1 WHERE cargo_id = $2`, status, id)
	return err
}

func (s *Service) DeleteCargo(id int) error {
	_, err := s.db.Conn.Exec(`DELETE FROM cargo WHERE cargo_id = $1`, id)
	return err
}

// ========== VEHICLE ==========
func (s *Service) GetAllVehicles() ([]models.Vehicle, error) {
	rows, err := s.db.Conn.Query(`
        SELECT vehicle_id, license_plate, brand, load_capacity, cargo_volume,
               status, admission_dangerous_cargo
        FROM vehicle ORDER BY vehicle_id LIMIT 100
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Vehicle
	for rows.Next() {
		var v models.Vehicle
		if err := rows.Scan(&v.VehicleID, &v.LicensePlate, &v.Brand,
			&v.LoadCapacity, &v.CargoVolume, &v.Status, &v.AdmissionDangerousCargo); err != nil {
			continue
		}
		list = append(list, v)
	}
	return list, nil
}

func (s *Service) CreateVehicle(v models.Vehicle) error {
	query := `INSERT INTO vehicle (license_plate, brand, load_capacity, cargo_volume, status, admission_dangerous_cargo)
              VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := s.db.Conn.Exec(query, v.LicensePlate, v.Brand, v.LoadCapacity,
		v.CargoVolume, v.Status, v.AdmissionDangerousCargo)
	return err
}

func (s *Service) UpdateVehicleStatus(id int, status string) error {
	_, err := s.db.Conn.Exec(`UPDATE vehicle SET status = $1 WHERE vehicle_id = $2`, status, id)
	return err
}

func (s *Service) DeleteVehicle(id int) error {
	_, err := s.db.Conn.Exec(`DELETE FROM vehicle WHERE vehicle_id = $1`, id)
	return err
}

// ========== ROUTE ==========
// Для администратора и логиста — все маршруты, сортировка по ID
func (s *Service) GetAllRoutes() ([]models.Route, error) {
	rows, err := s.db.Conn.Query(`
        SELECT route_id, departure_address_id, delivery_address_id, distance,
               departure_datetime, delivery_datetime, confirmation_status,
               vehicle_id, driver_employee_id, logistician_employee_id
        FROM route ORDER BY route_id LIMIT 100
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Route
	for rows.Next() {
		var r models.Route
		if err := rows.Scan(&r.RouteID, &r.DepartureAddressID, &r.DeliveryAddressID,
			&r.Distance, &r.DepartureDatetime, &r.DeliveryDatetime,
			&r.ConfirmationStatus, &r.VehicleID, &r.DriverEmployeeID,
			&r.LogisticianEmployeeID); err != nil {
			continue
		}
		list = append(list, r)
	}
	return list, nil
}

// Для водителя — только его маршруты, сортировка по ID
func (s *Service) GetRoutesByDriverID(driverEmployeeID int) ([]models.Route, error) {
	rows, err := s.db.Conn.Query(`
        SELECT route_id, departure_address_id, delivery_address_id, distance,
               departure_datetime, delivery_datetime, confirmation_status,
               vehicle_id, driver_employee_id, logistician_employee_id
        FROM route
        WHERE driver_employee_id = $1
        ORDER BY route_id
        LIMIT 100
    `, driverEmployeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Route
	for rows.Next() {
		var r models.Route
		if err := rows.Scan(&r.RouteID, &r.DepartureAddressID, &r.DeliveryAddressID,
			&r.Distance, &r.DepartureDatetime, &r.DeliveryDatetime,
			&r.ConfirmationStatus, &r.VehicleID, &r.DriverEmployeeID,
			&r.LogisticianEmployeeID); err != nil {
			continue
		}
		list = append(list, r)
	}
	return list, nil
}

func (s *Service) CreateRoute(r models.Route) error {
	query := `INSERT INTO route (departure_address_id, delivery_address_id, distance,
               departure_datetime, delivery_datetime, confirmation_status,
               vehicle_id, driver_employee_id, logistician_employee_id)
              VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := s.db.Conn.Exec(query, r.DepartureAddressID, r.DeliveryAddressID, r.Distance,
		r.DepartureDatetime, r.DeliveryDatetime, r.ConfirmationStatus,
		r.VehicleID, r.DriverEmployeeID, r.LogisticianEmployeeID)
	return err
}

func (s *Service) ConfirmRoute(id int) error {
	_, err := s.db.Conn.Exec(`UPDATE route SET confirmation_status = 'Confirmed' WHERE route_id = $1`, id)
	if err != nil {
		return err
	}
	var vehicleID, driverID int
	s.db.Conn.QueryRow(`SELECT vehicle_id, driver_employee_id FROM route WHERE route_id = $1`, id).Scan(&vehicleID, &driverID)
	s.db.Conn.Exec(`UPDATE vehicle SET status = 'On route' WHERE vehicle_id = $1`, vehicleID)
	s.db.Conn.Exec(`UPDATE driver SET status = 'On trip' WHERE employee_id = $1`, driverID)
	return nil
}

func (s *Service) DeleteRoute(id int) error {
	_, err := s.db.Conn.Exec(`DELETE FROM route WHERE route_id = $1`, id)
	return err
}

// ========== USER ==========
func (s *Service) GetAllUsers() ([]models.User, error) {
	rows, err := s.db.Conn.Query(`SELECT user_id, login, role FROM users ORDER BY user_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.UserID, &u.Login, &u.Role); err != nil {
			continue
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *Service) CreateUser(login, password, role string) error {
	var exists int
	s.db.Conn.QueryRow(`SELECT COUNT(*) FROM users WHERE login = $1`, login).Scan(&exists)
	if exists > 0 {
		return errors.New("пользователь уже существует")
	}
	_, err := s.db.Conn.Exec(`INSERT INTO users (login, pass, role) VALUES ($1, $2, $3)`, login, password, role)
	return err
}

func (s *Service) DeleteUser(id int) error {
	_, err := s.db.Conn.Exec(`DELETE FROM users WHERE user_id = $1`, id)
	return err
}
