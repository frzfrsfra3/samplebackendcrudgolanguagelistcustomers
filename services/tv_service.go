package services

import (
	"database/sql"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"go_backend/database"
)

type TVCustomer struct {
	ID                 int          `json:"id"`
	FirstName          string       `json:"first_name"`
	LastName           string       `json:"last_name"`
	Username           string       `json:"username"`
	Password           string       `json:"-"`
	PhoneNumber        string       `json:"phone_number"`
	ProfileID          int          `json:"profile_id"`
	ExpiredDate        string       `json:"expired_date"`
	MacAddress         *string      `json:"mac_address"`
	DeviceNumber       *string      `json:"device_number"`
	Status             bool         `json:"status"`
	ActivateStatus     string       `json:"activate_status"`
	ActivatedDate      *string      `json:"activated_date"`
	LastActivationData *string      `json:"last_activation_data"`
	StreamToken        *string      `json:"stream_token"`
	ActivatedByID      *int         `json:"activated_by_id"`
	ActivatorName      *string      `json:"activator_name,omitempty"`
	ActivatorLastName  *string      `json:"activator_last_name,omitempty"`
	ActivateStatusExp  string       `json:"activate_status_exp"`
	ActivatedBy        *ActivatedBy `json:"activated_by"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at"`
}

type ActivatedBy struct {
	Name     string  `json:"name"`
	LastName string  `json:"last_name"`
	Branch   *string `json:"branch"`
}

type TVListResponse struct {
	Data        []TVCustomer `json:"data"`
	CurrentPage int          `json:"current_page"`
	PerPage     int          `json:"per_page"`
	Total       int          `json:"total"`
	LastPage    int          `json:"last_page"`
}

func computeActivateStatusExp(status, expiredDate string) string {
	if status == "new" {
		return "new"
	}
	if status == "pending" {
		return "pending"
	}
	exp, err := time.Parse("2006-01-02", expiredDate)
	if err != nil {
		return "active"
	}
	if time.Now().After(exp) {
		return "expired"
	}
	if status == "cancel" {
		return "cancel"
	}
	return "active"
}

// GetCustomers returns paginated list of TV customers.
func GetCustomers(page, perPage int, q string) (TVListResponse, error) {
	db := database.DB
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	offset := (page - 1) * perPage

	baseQuery := `SELECT tv.id, tv.first_name, tv.last_name, tv.username, tv.password, tv.phone_number,
		tv.profile_id, tv.expired_date, tv.mac_address, tv.device_number, tv.status, tv.activate_status,
		tv.activated_date, tv.last_activation_data, tv.stream_token, tv.activated_by_id,
		tv.created_at, tv.updated_at,
		u.name as activator_name, u.last_name as activator_last_name
		FROM tv LEFT JOIN users u ON tv.activated_by_id = u.id`

	var args []interface{}
	where := ""
	if q != "" {
		where = " WHERE tv.first_name LIKE ? OR tv.last_name LIKE ?"
		args = append(args, "%"+q+"%", "%"+q+"%")
	}

	var total int
	countSQL := "SELECT COUNT(*) FROM tv LEFT JOIN users u ON tv.activated_by_id = u.id" + where
	err := db.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		return TVListResponse{}, err
	}

	dataSQL := baseQuery + where + " ORDER BY tv.id DESC LIMIT ? OFFSET ?"
	dataArgs := append(args, perPage, offset)

	rows, err := db.Query(dataSQL, dataArgs...)
	if err != nil {
		return TVListResponse{}, err
	}
	defer rows.Close()

	customers, err := scanTVCustomers(rows)
	if err != nil {
		return TVListResponse{}, err
	}

	lastPage := (total + perPage - 1) / perPage
	return TVListResponse{
		Data:        customers,
		CurrentPage: page,
		PerPage:     perPage,
		Total:       total,
		LastPage:    lastPage,
	}, nil
}

// GetPendingCustomers returns paginated list of customers with activate_status = 'pending'.
func GetPendingCustomers(page, perPage int, q string) (TVListResponse, error) {
	db := database.DB
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	offset := (page - 1) * perPage

	baseQuery := `SELECT tv.id, tv.first_name, tv.last_name, tv.username, tv.password, tv.phone_number,
		tv.profile_id, tv.expired_date, tv.mac_address, tv.device_number, tv.status, tv.activate_status,
		tv.activated_date, tv.last_activation_data, tv.stream_token, tv.activated_by_id,
		tv.created_at, tv.updated_at,
		u.name as activator_name, u.last_name as activator_last_name
		FROM tv LEFT JOIN users u ON tv.activated_by_id = u.id
		WHERE tv.activate_status = 'pending'`

	var args []interface{}
	extraWhere := ""
	if q != "" {
		extraWhere = " AND (tv.first_name LIKE ? OR tv.last_name LIKE ?)"
		args = append(args, "%"+q+"%", "%"+q+"%")
	}

	var total int
	countSQL := "SELECT COUNT(*) FROM tv LEFT JOIN users u ON tv.activated_by_id = u.id WHERE tv.activate_status = 'pending'" + extraWhere
	err := db.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		return TVListResponse{}, err
	}

	dataSQL := baseQuery + extraWhere + " ORDER BY tv.id DESC LIMIT ? OFFSET ?"
	dataArgs := append(args, perPage, offset)

	rows, err := db.Query(dataSQL, dataArgs...)
	if err != nil {
		return TVListResponse{}, err
	}
	defer rows.Close()

	customers, err := scanTVCustomers(rows)
	if err != nil {
		return TVListResponse{}, err
	}

	lastPage := (total + perPage - 1) / perPage
	return TVListResponse{
		Data:        customers,
		CurrentPage: page,
		PerPage:     perPage,
		Total:       total,
		LastPage:    lastPage,
	}, nil
}

// scanTVCustomers scans rows into a slice of TVCustomer with enriched fields.
func scanTVCustomers(rows *sql.Rows) ([]TVCustomer, error) {
	var customers []TVCustomer
	for rows.Next() {
		var c TVCustomer
		var status bool
		var macAddress, deviceNumber, activatedDate, lastActivationData, streamToken sql.NullString
		var activatedByID sql.NullInt64
		var activatorName, activatorLastName sql.NullString

		err := rows.Scan(
			&c.ID, &c.FirstName, &c.LastName, &c.Username, &c.Password, &c.PhoneNumber,
			&c.ProfileID, &c.ExpiredDate, &macAddress, &deviceNumber, &status,
			&c.ActivateStatus, &activatedDate, &lastActivationData, &streamToken,
			&activatedByID, &c.CreatedAt, &c.UpdatedAt,
			&activatorName, &activatorLastName,
		)
		if err != nil {
			return nil, err
		}

		c.Status = status
		if macAddress.Valid {
			c.MacAddress = &macAddress.String
		}
		if deviceNumber.Valid {
			c.DeviceNumber = &deviceNumber.String
		}
		if activatedDate.Valid {
			c.ActivatedDate = &activatedDate.String
		}
		if lastActivationData.Valid {
			c.LastActivationData = &lastActivationData.String
		}
		if streamToken.Valid {
			c.StreamToken = &streamToken.String
		}
		if activatedByID.Valid {
			id := int(activatedByID.Int64)
			c.ActivatedByID = &id
		}
		if activatorName.Valid {
			c.ActivatorName = &activatorName.String
		}
		if activatorLastName.Valid {
			c.ActivatorLastName = &activatorLastName.String
		}

		c.ActivateStatusExp = computeActivateStatusExp(c.ActivateStatus, c.ExpiredDate)
		if activatorName.Valid && activatorLastName.Valid {
			c.ActivatedBy = &ActivatedBy{Name: activatorName.String, LastName: activatorLastName.String}
		}
		customers = append(customers, c)
	}
	return customers, nil
}

type CreateCustomerInput struct {
	FirstName    string  `json:"first_name" binding:"required"`
	LastName     string  `json:"last_name"`
	Username     string  `json:"username" binding:"required"`
	Password     string  `json:"password" binding:"required"`
	PhoneNumber  string  `json:"phone_number"`
	ProfileID    int     `json:"profile_id" binding:"required"`
	MacAddress   *string `json:"mac_address"`
	DeviceNumber *string `json:"device_number"`
}

func CreateCustomer(input CreateCustomerInput, userID int) (TVCustomer, error) {
	db := database.DB
	// Get profile days
	var days int
	err := db.QueryRow("SELECT days FROM tv_profiles WHERE id = ?", input.ProfileID).Scan(&days)
	if err != nil {
		return TVCustomer{}, fmt.Errorf("profile not found")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	if err != nil {
		return TVCustomer{}, err
	}

	expiredDate := time.Now().AddDate(0, 0, days)
	activatedDate := time.Now().Format("2006-01-02")

	res, err := db.Exec(`INSERT INTO tv 
		(first_name, last_name, username, password, phone_number, profile_id, expired_date,
		 mac_address, device_number, status, activate_status, activated_date, activated_by_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, 'active', ?, ?)`,
		input.FirstName, input.LastName, input.Username, string(hashedPassword),
		input.PhoneNumber, input.ProfileID, expiredDate.Format("2006-01-02"),
		input.MacAddress, input.DeviceNumber, activatedDate, userID)
	if err != nil {
		return TVCustomer{}, err
	}
	id, _ := res.LastInsertId()

	return TVCustomer{
		ID:             int(id),
		FirstName:      input.FirstName,
		LastName:       input.LastName,
		Username:       input.Username,
		PhoneNumber:    input.PhoneNumber,
		ProfileID:      input.ProfileID,
		ExpiredDate:    expiredDate.Format("2006-01-02"),
		MacAddress:     input.MacAddress,
		DeviceNumber:   input.DeviceNumber,
		Status:         true,
		ActivateStatus: "active",
		ActivatedDate:  &activatedDate,
		ActivatedByID:  &userID,
	}, nil
}

type UpdateCustomerInput struct {
	ID           int     `json:"id" binding:"required"`
	FirstName    *string `json:"first_name"`
	LastName     *string `json:"last_name"`
	Username     *string `json:"username"`
	Password     *string `json:"password"`
	PhoneNumber  *string `json:"phone_number"`
	ProfileID    *int    `json:"profile_id"`
	ExpiredDate  *string `json:"expired_date"`
	MacAddress   *string `json:"mac_address"`
	DeviceNumber *string `json:"device_number"`
	Status       *bool   `json:"status"`
	ActivateStatus *string `json:"activate_status"`
	ActivatedDate  *string `json:"activated_date"`
}

// func UpdateCustomer(input UpdateCustomerInput) (TVCustomer, error) {
// 	db := database.DB
// 	// Fetch existing to verify existence
// 	existing, err := GetCustomerByID(input.ID)
// 	if err != nil {
// 		return TVCustomer{}, err
// 	}
// 	_ = existing // just to check existence

// 	query := "UPDATE tv SET "
// 	args := []interface{}{}
// 	if input.FirstName != nil {
// 		query += "first_name = ?, "
// 		args = append(args, *input.FirstName)
// 	}
// 	if input.LastName != nil {
// 		query += "last_name = ?, "
// 		args = append(args, *input.LastName)
// 	}
// 	if input.Username != nil {
// 		query += "username = ?, "
// 		args = append(args, *input.Username)
// 	}
// 	if input.Password != nil && *input.Password != "" {
// 		hashed, err := bcrypt.GenerateFromPassword([]byte(*input.Password), 10)
// 		if err != nil {
// 			return TVCustomer{}, err
// 		}
// 		query += "password = ?, "
// 		args = append(args, string(hashed))
// 	}
// 	if input.PhoneNumber != nil {
// 		query += "phone_number = ?, "
// 		args = append(args, *input.PhoneNumber)
// 	}
// 	if input.ProfileID != nil {
// 		query += "profile_id = ?, "
// 		args = append(args, *input.ProfileID)
// 	}
// 	if input.ExpiredDate != nil {
// 		query += "expired_date = ?, "
// 		args = append(args, *input.ExpiredDate)
// 	}
// 	if input.MacAddress != nil {
// 		query += "mac_address = ?, "
// 		args = append(args, *input.MacAddress)
// 	}
// 	if input.DeviceNumber != nil {
// 		query += "device_number = ?, "
// 		args = append(args, *input.DeviceNumber)
// 	}
// 	if input.Status != nil {
// 		query += "status = ?, "
// 		args = append(args, *input.Status)
// 	}
// 	if input.ActivateStatus != nil {
// 		query += "activate_status = ?, "
// 		args = append(args, *input.ActivateStatus)
// 	}
// 	if input.ActivatedDate != nil {
// 		query += "activated_date = ?, "
// 		args = append(args, *input.ActivatedDate)
// 	}
// 	if len(args) == 0 {
// 		return GetCustomerByID(input.ID)
// 	}
// 	query = query[:len(query)-2] + " WHERE id = ?"
// 	args = append(args, input.ID)
// 	_, err = db.Exec(query, args...)
// 	if err != nil {
// 		return TVCustomer{}, err
// 	}
// 	return GetCustomerByID(input.ID)
// }

type ActivateCustomerInput struct {
	ID        int `json:"id" binding:"required"`
	ProfileID int `json:"profile_id" binding:"required"`
}

// ActivateCustomer returns the full enriched customer data map.
func ActivateCustomer(input ActivateCustomerInput) (map[string]interface{}, error) {
	db := database.DB
	// Fetch profile days
	var days int
	err := db.QueryRow("SELECT days FROM tv_profiles WHERE id = ?", input.ProfileID).Scan(&days)
	if err != nil {
		return nil, fmt.Errorf("profile not found")
	}
	// Get current expired date
	var currentExpired string
	err = db.QueryRow("SELECT expired_date FROM tv WHERE id = ?", input.ID).Scan(&currentExpired)
	if err != nil {
		return nil, fmt.Errorf("customer not found")
	}
	expDate, err := time.Parse("2006-01-02", currentExpired)
	if err != nil {
		return nil, err
	}
	newExpired := expDate.AddDate(0, 0, days).Format("2006-01-02")
	activatedDate := time.Now().Format("2006-01-02")

	_, err = db.Exec(`UPDATE tv SET profile_id = ?, activate_status = 'active', activated_date = ?, expired_date = ?, status = 1 WHERE id = ?`,
		input.ProfileID, activatedDate, newExpired, input.ID)
	if err != nil {
		return nil, err
	}
	return GetCustomerByID(input.ID)
}

// UpdateCustomer returns the full enriched customer data map after update.
func UpdateCustomer(input UpdateCustomerInput) (map[string]interface{}, error) {
	db := database.DB
	// Verify existence
	_, err := GetCustomerByID(input.ID)
	if err != nil {
		return nil, err
	}

	query := "UPDATE tv SET "
	args := []interface{}{}
	if input.FirstName != nil {
		query += "first_name = ?, "
		args = append(args, *input.FirstName)
	}
	if input.LastName != nil {
		query += "last_name = ?, "
		args = append(args, *input.LastName)
	}
	if input.Username != nil {
		query += "username = ?, "
		args = append(args, *input.Username)
	}
	if input.Password != nil && *input.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(*input.Password), 10)
		if err != nil {
			return nil, err
		}
		query += "password = ?, "
		args = append(args, string(hashed))
	}
	if input.PhoneNumber != nil {
		query += "phone_number = ?, "
		args = append(args, *input.PhoneNumber)
	}
	if input.ProfileID != nil {
		query += "profile_id = ?, "
		args = append(args, *input.ProfileID)
	}
	if input.ExpiredDate != nil {
		query += "expired_date = ?, "
		args = append(args, *input.ExpiredDate)
	}
	if input.MacAddress != nil {
		query += "mac_address = ?, "
		args = append(args, *input.MacAddress)
	}
	if input.DeviceNumber != nil {
		query += "device_number = ?, "
		args = append(args, *input.DeviceNumber)
	}
	if input.Status != nil {
		query += "status = ?, "
		args = append(args, *input.Status)
	}
	if input.ActivateStatus != nil {
		query += "activate_status = ?, "
		args = append(args, *input.ActivateStatus)
	}
	if input.ActivatedDate != nil {
		query += "activated_date = ?, "
		args = append(args, *input.ActivatedDate)
	}
	if len(args) == 0 {
		return GetCustomerByID(input.ID)
	}
	query = query[:len(query)-2] + " WHERE id = ?"
	args = append(args, input.ID)
	_, err = db.Exec(query, args...)
	if err != nil {
		return nil, err
	}
	return GetCustomerByID(input.ID)
}

// ActivateOrCancel returns the full enriched customer data map.
func ActivateOrCancel(input ActivateOrCancelInput) (map[string]interface{}, error) {
	db := database.DB
	if input.Status == "active" {
		// When activating, add profile days to current expired_date
		var currentExpired string
		var profileID int
		err := db.QueryRow("SELECT expired_date, profile_id FROM tv WHERE id = ?", input.ID).Scan(&currentExpired, &profileID)
		if err != nil {
			return nil, fmt.Errorf("customer not found")
		}
		var days int
		err = db.QueryRow("SELECT days FROM tv_profiles WHERE id = ?", profileID).Scan(&days)
		if err != nil {
			return nil, err
		}
		expDate, err := time.Parse("2006-01-02", currentExpired)
		if err != nil {
			return nil, err
		}
		newExpired := expDate.AddDate(0, 0, days).Format("2006-01-02")
		_, err = db.Exec("UPDATE tv SET activate_status = 'active', expired_date = ?, status = 1 WHERE id = ?", newExpired, input.ID)
		if err != nil {
			return nil, err
		}
	} else {
		_, err := db.Exec("UPDATE tv SET activate_status = ? WHERE id = ?", input.Status, input.ID)
		if err != nil {
			return nil, err
		}
	}
	return GetCustomerByID(input.ID)
}
func DeleteCustomer(id int) error {
	db := database.DB
	_, err := db.Exec("DELETE FROM tv WHERE id = ?", id)
	return err
}

type ActivateOrCancelInput struct {
	ID     int    `json:"id" binding:"required"`
	Status string `json:"status" binding:"required"`
}

// func ActivateOrCancel(input ActivateOrCancelInput) (TVCustomer, error) {
// 	db := database.DB
// 	if input.Status == "active" {
// 		// When activating, add profile days to current expired_date
// 		var currentExpired string
// 		var profileID int
// 		err := db.QueryRow("SELECT expired_date, profile_id FROM tv WHERE id = ?", input.ID).Scan(&currentExpired, &profileID)
// 		if err != nil {
// 			return TVCustomer{}, fmt.Errorf("customer not found")
// 		}
// 		var days int
// 		err = db.QueryRow("SELECT days FROM tv_profiles WHERE id = ?", profileID).Scan(&days)
// 		if err != nil {
// 			return TVCustomer{}, err
// 		}
// 		expDate, err := time.Parse("2006-01-02", currentExpired)
// 		if err != nil {
// 			return TVCustomer{}, err
// 		}
// 		newExpired := expDate.AddDate(0, 0, days).Format("2006-01-02")
// 		_, err = db.Exec("UPDATE tv SET activate_status = 'active', expired_date = ?, status = 1 WHERE id = ?", newExpired, input.ID)
// 		if err != nil {
// 			return TVCustomer{}, err
// 		}
// 	} else {
// 		_, err := db.Exec("UPDATE tv SET activate_status = ? WHERE id = ?", input.Status, input.ID)
// 		if err != nil {
// 			return TVCustomer{}, err
// 		}
// 	}
// 	return GetCustomerByID(input.ID)
// }

// GetProfilesForActivation returns profiles list and empty user_infos.
func GetProfilesForActivation(userID int) (map[string]interface{}, error) {
	db := database.DB
	rows, err := db.Query("SELECT id, title, days, price_usd FROM tv_profiles")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var profiles []map[string]interface{}
	for rows.Next() {
		var id, days int
		var title string
		var price float64
		if err := rows.Scan(&id, &title, &days, &price); err != nil {
			return nil, err
		}
		profiles = append(profiles, map[string]interface{}{
			"id":        id,
			"title":     title,
			"days":      days,
			"price_usd": price,
		})
	}
	return map[string]interface{}{
		"profiles":   profiles,
		"user_infos": map[string]interface{}{},
	}, nil
}

// GetCustomerByID returns customer data along with profiles list (original format).
func GetCustomerByID(id int) (map[string]interface{}, error) {
	db := database.DB
	var c TVCustomer
	var macAddress, deviceNumber, activatedDate, lastActivationData, streamToken sql.NullString
	var activatedByID sql.NullInt64
	var status bool

	err := db.QueryRow(`SELECT id, first_name, last_name, username, password, phone_number,
		profile_id, expired_date, mac_address, device_number, status, activate_status,
		activated_date, last_activation_data, stream_token, activated_by_id, created_at, updated_at
		FROM tv WHERE id = ?`, id).Scan(
		&c.ID, &c.FirstName, &c.LastName, &c.Username, &c.Password, &c.PhoneNumber,
		&c.ProfileID, &c.ExpiredDate, &macAddress, &deviceNumber, &status,
		&c.ActivateStatus, &activatedDate, &lastActivationData, &streamToken,
		&activatedByID, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("customer not found")
	} else if err != nil {
		return nil, err
	}
	c.Status = status
	if macAddress.Valid {
		c.MacAddress = &macAddress.String
	}
	if deviceNumber.Valid {
		c.DeviceNumber = &deviceNumber.String
	}
	if activatedDate.Valid {
		c.ActivatedDate = &activatedDate.String
	}
	if lastActivationData.Valid {
		c.LastActivationData = &lastActivationData.String
	}
	if streamToken.Valid {
		c.StreamToken = &streamToken.String
	}
	if activatedByID.Valid {
		id := int(activatedByID.Int64)
		c.ActivatedByID = &id
	}

	// Get profiles list
	profilesRows, err := db.Query("SELECT id, title FROM tv_profiles")
	if err != nil {
		return nil, err
	}
	defer profilesRows.Close()
	var profiles []map[string]interface{}
	for profilesRows.Next() {
		var pid int
		var ptitle string
		if err := profilesRows.Scan(&pid, &ptitle); err != nil {
			return nil, err
		}
		profiles = append(profiles, map[string]interface{}{
			"id":    pid,
			"title": ptitle,
		})
	}

	return map[string]interface{}{
		"tv":         c,
		"profiles":   profiles,
		"user_infos": map[string]interface{}{},
	}, nil
}