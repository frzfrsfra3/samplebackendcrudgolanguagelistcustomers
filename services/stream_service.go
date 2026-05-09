package services

import (
	"errors"

	"iptv-backend/database"
	"iptv-backend/socket"
)

type Stream struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	ProfileID  *int   `json:"profile_id"`
	SourceURL  *string `json:"source_url"`
	SourceType string `json:"source_type"`
	Status     string `json:"status"`
	CreatedBy  *int   `json:"created_by"`
	PID        *int   `json:"pid"`

	ProfileTitle string `json:"profile_title,omitempty"`
}

func GetAllStreams(page, perPage int) (map[string]interface{}, error) {
	db := database.DB
	// … pagination and left join with tv_profiles …
	// similar to js version
	var streams []Stream
	// populate streams
	return map[string]interface{}{"data": streams, ...}, nil
}

func CreateStream(data map[string]interface{}, userID int) (Stream, error) { ... }

func StartStream(id int) error {
	// fetch stream, call ffmpegManager.StartStream, update status, broadcast
}

func StopStream(id int) error {
	// fetch stream, call ffmpegManager.StopStream, update status, broadcast
}