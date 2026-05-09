package services

import (
	"database/sql"
	"fmt"
	"time"

	"go_backend/database"
	"go_backend/socket"
)

type Stream struct {
	ID           int       `json:"id"`
	Title        string    `json:"title"`
	Slug         string    `json:"slug"`
	ProfileID    *int      `json:"profile_id"`
	SourceURL    *string   `json:"source_url"`
	SourceType   string    `json:"source_type"`
	Status       string    `json:"status"`
	CreatedBy    *int      `json:"created_by"`
	PID          *int      `json:"pid"`
	ProfileTitle string    `json:"profile_title,omitempty"`
	Profile      *Profile  `json:"profile,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type StreamListResponse struct {
	Data        []Stream `json:"data"`
	CurrentPage int      `json:"current_page"`
	PerPage     int      `json:"per_page"`
	Total       int      `json:"total"`
	LastPage    int      `json:"last_page"`
}

// GetAllStreams fetches streams with pagination, joined with tv_profiles.
func GetAllStreams(page, perPage int) (StreamListResponse, error) {
	db := database.DB
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	offset := (page - 1) * perPage

	var total int
	err := db.QueryRow("SELECT COUNT(*) FROM streams").Scan(&total)
	if err != nil {
		return StreamListResponse{}, err
	}

	rows, err := db.Query(`
		SELECT s.id, s.title, s.slug, s.profile_id, s.source_url, s.source_type,
		       s.status, s.created_by, s.pid, s.created_at, s.updated_at,
		       p.title as profile_title
		FROM streams s
		LEFT JOIN tv_profiles p ON s.profile_id = p.id
		ORDER BY s.id DESC
		LIMIT ? OFFSET ?`, perPage, offset)
	if err != nil {
		return StreamListResponse{}, err
	}
	defer rows.Close()

	var streams []Stream
	for rows.Next() {
		var s Stream
		var profileID, createdBy, pid sql.NullInt64
		var sourceURL, profileTitle sql.NullString
		err := rows.Scan(&s.ID, &s.Title, &s.Slug, &profileID, &sourceURL,
			&s.SourceType, &s.Status, &createdBy, &pid,
			&s.CreatedAt, &s.UpdatedAt, &profileTitle)
		if err != nil {
			return StreamListResponse{}, err
		}
		if profileID.Valid {
			id := int(profileID.Int64)
			s.ProfileID = &id
		}
		if createdBy.Valid {
			cb := int(createdBy.Int64)
			s.CreatedBy = &cb
		}
		if pid.Valid {
			p := int(pid.Int64)
			s.PID = &p
		}
		if sourceURL.Valid {
			s.SourceURL = &sourceURL.String
		}
		if profileTitle.Valid {
			s.ProfileTitle = profileTitle.String
			s.Profile = &Profile{ID: *s.ProfileID, Title: profileTitle.String}
		}
		streams = append(streams, s)
	}

	lastPage := (total + perPage - 1) / perPage
	return StreamListResponse{
		Data:        streams,
		CurrentPage: page,
		PerPage:     perPage,
		Total:       total,
		LastPage:    lastPage,
	}, nil
}

type CreateStreamInput struct {
	Title      string  `json:"title" binding:"required"`
	Slug       string  `json:"slug" binding:"required"`
	SourceURL  *string `json:"source_url"`
	SourceType string  `json:"source_type"`
	ProfileID  *int    `json:"profile_id"`
}

func CreateStream(input CreateStreamInput, userID int) (Stream, error) {
	db := database.DB
	res, err := db.Exec(`INSERT INTO streams (title, slug, source_url, source_type, profile_id, created_by, status)
		VALUES (?, ?, ?, ?, ?, ?, 'inactive')`,
		input.Title, input.Slug, input.SourceURL, input.SourceType, input.ProfileID, userID)
	if err != nil {
		return Stream{}, err
	}
	id, _ := res.LastInsertId()
	return Stream{
		ID:         int(id),
		Title:      input.Title,
		Slug:       input.Slug,
		SourceURL:  input.SourceURL,
		SourceType: input.SourceType,
		ProfileID:  input.ProfileID,
		CreatedBy:  &userID,
		Status:     "inactive",
	}, nil
}

func GetStreamByID(id int) (Stream, error) {
	db := database.DB
	var s Stream
	var profileID, createdBy, pid sql.NullInt64
	var sourceURL, profileTitle sql.NullString
	err := db.QueryRow(`
		SELECT s.id, s.title, s.slug, s.profile_id, s.source_url, s.source_type,
		       s.status, s.created_by, s.pid, s.created_at, s.updated_at,
		       p.title
		FROM streams s
		LEFT JOIN tv_profiles p ON s.profile_id = p.id
		WHERE s.id = ?`, id).Scan(
		&s.ID, &s.Title, &s.Slug, &profileID, &sourceURL,
		&s.SourceType, &s.Status, &createdBy, &pid,
		&s.CreatedAt, &s.UpdatedAt, &profileTitle)
	if err == sql.ErrNoRows {
		return Stream{}, fmt.Errorf("not found")
	} else if err != nil {
		return Stream{}, err
	}
	if profileID.Valid {
		idVal := int(profileID.Int64)
		s.ProfileID = &idVal
	}
	if createdBy.Valid {
		cb := int(createdBy.Int64)
		s.CreatedBy = &cb
	}
	if pid.Valid {
		p := int(pid.Int64)
		s.PID = &p
	}
	if sourceURL.Valid {
		s.SourceURL = &sourceURL.String
	}
	if profileTitle.Valid {
		s.ProfileTitle = profileTitle.String
	}
	return s, nil
}

type UpdateStreamInput struct {
	Title      *string `json:"title"`
	Slug       *string `json:"slug"`
	SourceURL  *string `json:"source_url"`
	SourceType *string `json:"source_type"`
	ProfileID  *int    `json:"profile_id"`
}

func UpdateStream(id int, input UpdateStreamInput) (Stream, error) {
	db := database.DB
	query := "UPDATE streams SET "
	args := []interface{}{}
	if input.Title != nil {
		query += "title = ?, "
		args = append(args, *input.Title)
	}
	if input.Slug != nil {
		query += "slug = ?, "
		args = append(args, *input.Slug)
	}
	if input.SourceURL != nil {
		query += "source_url = ?, "
		args = append(args, *input.SourceURL)
	}
	if input.SourceType != nil {
		query += "source_type = ?, "
		args = append(args, *input.SourceType)
	}
	if input.ProfileID != nil {
		query += "profile_id = ?, "
		args = append(args, *input.ProfileID)
	}
	if len(args) == 0 {
		return GetStreamByID(id)
	}
	query = query[:len(query)-2] + " WHERE id = ?"
	args = append(args, id)
	_, err := db.Exec(query, args...)
	if err != nil {
		return Stream{}, err
	}
	return GetStreamByID(id)
}

func DeleteStream(id int) error {
	db := database.DB
	_, err := db.Exec("DELETE FROM streams WHERE id = ?", id)
	return err
}

type StartStreamResult struct {
	Status string
}

func StartStream(id int) (StartStreamResult, error) {
	db := database.DB
	var streamID int
	var title, slug, sourceURL, status string
	err := db.QueryRow("SELECT id, title, slug, source_url, status FROM streams WHERE id = ?", id).
		Scan(&streamID, &title, &slug, &sourceURL, &status)
	if err != nil {
		return StartStreamResult{}, err
	}
	if status == "active" || status == "starting" {
		return StartStreamResult{}, fmt.Errorf("Already running")
	}

	// Update status to starting
	_, err = db.Exec("UPDATE streams SET status = 'starting' WHERE id = ?", id)
	if err != nil {
		return StartStreamResult{}, err
	}

	// Broadcast starting
	socket.BroadcastStreamStatus(map[string]interface{}{
		"stream": map[string]interface{}{"id": id, "status": "starting"},
	})

	// Launch FFmpeg asynchronously
	go func() {
		pidVal, err := FFMpeg.StartStream(id, slug, sourceURL)
		if err != nil {
			db.Exec("UPDATE streams SET status = 'inactive', pid = NULL WHERE id = ?", id)
			socket.BroadcastStreamStatus(map[string]interface{}{
				"stream": map[string]interface{}{"id": id, "status": "inactive"},
			})
			return
		}
		db.Exec("UPDATE streams SET pid = ?, status = 'active' WHERE id = ?", pidVal, id)
		socket.BroadcastStreamStatus(map[string]interface{}{
			"stream": map[string]interface{}{"id": id, "status": "active"},
		})
	}()

	return StartStreamResult{Status: "starting"}, nil
}

func StopStream(id int) error {
	db := database.DB
	// Verify the stream exists
	var exists int
	err := db.QueryRow("SELECT 1 FROM streams WHERE id = ?", id).Scan(&exists)
	if err != nil {
		return fmt.Errorf("stream not found")
	}

	FFMpeg.StopStream(id)
	db.Exec("UPDATE streams SET pid = NULL, status = 'inactive' WHERE id = ?", id)
	socket.BroadcastStreamStatus(map[string]interface{}{
		"stream": map[string]interface{}{"id": id, "status": "inactive"},
	})
	return nil
}