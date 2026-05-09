package services

import (
	"database/sql"
	"fmt"
	"time"

	"iptv-backend/database"
)

type Profile struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	ProfileType string    `json:"profile_type"`
	Days        int       `json:"days"`
	PriceUSD    float64   `json:"price_usd"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ProfileListResponse struct {
	Data        []Profile `json:"data"`
	CurrentPage int       `json:"current_page"`
	PerPage     int       `json:"per_page"`
	Total       int       `json:"total"`
	LastPage    int       `json:"last_page"`
}

func GetAllProfiles(page, perPage int, q string) (ProfileListResponse, error) {
	db := database.DB
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	offset := (page - 1) * perPage

	// total count
	var total int
	countSQL := "SELECT COUNT(*) FROM tv_profiles"
	countArgs := []interface{}{}
	if q != "" {
		countSQL += " WHERE title LIKE ?"
		countArgs = append(countArgs, "%"+q+"%")
	}
	err := db.QueryRow(countSQL, countArgs...).Scan(&total)
	if err != nil {
		return ProfileListResponse{}, err
	}

	// data
	query := "SELECT id, title, profile_type, days, price_usd, created_at, updated_at FROM tv_profiles"
	args := []interface{}{}
	if q != "" {
		query += " WHERE title LIKE ?"
		args = append(args, "%"+q+"%")
	}
	query += " ORDER BY id LIMIT ? OFFSET ?"
	args = append(args, perPage, offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		return ProfileListResponse{}, err
	}
	defer rows.Close()

	var profiles []Profile
	for rows.Next() {
		var p Profile
		err := rows.Scan(&p.ID, &p.Title, &p.ProfileType, &p.Days, &p.PriceUSD, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return ProfileListResponse{}, err
		}
		profiles = append(profiles, p)
	}
	lastPage := (total + perPage - 1) / perPage
	return ProfileListResponse{
		Data:        profiles,
		CurrentPage: page,
		PerPage:     perPage,
		Total:       total,
		LastPage:    lastPage,
	}, nil
}

func CreateProfile(title, profileType string, days int, price float64) (Profile, error) {
	db := database.DB
	res, err := db.Exec("INSERT INTO tv_profiles (title, profile_type, days, price_usd) VALUES (?, ?, ?, ?)",
		title, profileType, days, price)
	if err != nil {
		return Profile{}, err
	}
	id, _ := res.LastInsertId()
	return Profile{
		ID:          int(id),
		Title:       title,
		ProfileType: profileType,
		Days:        days,
		PriceUSD:    price,
	}, nil
}

func GetProfileByID(id int) (*Profile, error) {
	db := database.DB
	row := db.QueryRow("SELECT id, title, profile_type, days, price_usd, created_at, updated_at FROM tv_profiles WHERE id = ?", id)
	var p Profile
	err := row.Scan(&p.ID, &p.Title, &p.ProfileType, &p.Days, &p.PriceUSD, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &p, nil
}

func UpdateProfile(id int, title, profileType string, days int, price float64) (Profile, error) {
	db := database.DB
	_, err := db.Exec("UPDATE tv_profiles SET title=?, profile_type=?, days=?, price_usd=? WHERE id=?",
		title, profileType, days, price, id)
	if err != nil {
		return Profile{}, err
	}
	return Profile{ID: id, Title: title, ProfileType: profileType, Days: days, PriceUSD: price}, nil
}

func DeleteProfile(id int) error {
	db := database.DB
	_, err := db.Exec("DELETE FROM tv_profiles WHERE id = ?", id)
	return err
}