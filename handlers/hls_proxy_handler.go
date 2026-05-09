package handlers

import (
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"go_backend/config"
	"go_backend/database"
)

// HLSAuth checks the x-token header or query token against stream_token in tv table.
func HLSAuth(c *gin.Context) {
	token := c.GetHeader("x-token")
	if token == "" {
		token = c.Query("token")
	}
	if token == "" {
		c.String(http.StatusUnauthorized, "Unauthorized")
		return
	}

	db := database.DB
	var tvID int
	err := db.QueryRow("SELECT id FROM tv WHERE stream_token = ? AND status = 1 AND expired_date > NOW()", token).Scan(&tvID)
	if err != nil {
		c.String(http.StatusForbidden, "Forbidden")
		return
	}
	c.String(http.StatusOK, "OK")
}

// HLSCheck performs Basic authentication and optionally checks stream profile restrictions.
func HLSCheck(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if !strings.HasPrefix(authHeader, "Basic ") {
		c.String(http.StatusUnauthorized, "Authorization Required")
		return
	}

	base64Credentials := strings.TrimPrefix(authHeader, "Basic ")
	decoded, err := base64.StdEncoding.DecodeString(base64Credentials)
	if err != nil {
		c.String(http.StatusUnauthorized, "Invalid Authorization Header")
		return
	}
	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		c.String(http.StatusUnauthorized, "Invalid Basic Auth Format")
		return
	}
	username, password := parts[0], parts[1]

	db := database.DB
	var tv struct {
		ID             int
		Password       string
		Status         bool
		ExpiredDate    string
		ActivateStatus string
		ProfileID      int
	}
	err = db.QueryRow("SELECT id, password, status, expired_date, activate_status, profile_id FROM tv WHERE username = ?", username).
		Scan(&tv.ID, &tv.Password, &tv.Status, &tv.ExpiredDate, &tv.ActivateStatus, &tv.ProfileID)
	if err != nil {
		c.String(http.StatusUnauthorized, "Invalid credentials")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(tv.Password), []byte(password)); err != nil {
		c.String(http.StatusUnauthorized, "Invalid credentials")
		return
	}

	if !tv.Status || tv.ActivateStatus != "active" {
		c.String(http.StatusForbidden, "Subscription expired / inactive")
		return
	}

	// optional slug-based stream profile check
	slug := c.Param("slug")
	if slug == "" {
		slug = c.GetHeader("x-stream-slug")
	}
	if slug != "" {
		var streamProfileID *int
		err := db.QueryRow("SELECT profile_id FROM streams WHERE slug = ?", slug).Scan(&streamProfileID)
		if err == nil && streamProfileID != nil && *streamProfileID != tv.ProfileID {
			c.String(http.StatusForbidden, "Stream not allowed")
			return
		}
	}

	c.String(http.StatusOK, "OK")
}

// HLSProxy serves HLS segments after validating basic auth from query parameters.
func HLSProxy(c *gin.Context) {
	username := c.Query("username")
	password := c.Query("password")
	if username == "" || password == "" {
		c.String(http.StatusBadRequest, "Missing credentials")
		return
	}

	db := database.DB
	var tvPassword string
	var tvStatus bool
	var tvActivateStatus string
	err := db.QueryRow("SELECT password, status, activate_status FROM tv WHERE username = ?", username).
		Scan(&tvPassword, &tvStatus, &tvActivateStatus)
	if err != nil {
		c.String(http.StatusUnauthorized, "Invalid credentials")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(tvPassword), []byte(password)); err != nil {
		c.String(http.StatusUnauthorized, "Invalid credentials")
		return
	}

	if !tvStatus || tvActivateStatus != "active" {
		c.String(http.StatusForbidden, "Subscription inactive/expired")
		return
	}

	slug := c.Param("slug")
	file := c.Param("file")
	filePath := filepath.Join(config.AppConfig.HLSBasePath, slug, file)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.String(http.StatusNotFound, "File not found")
		return
	}

	c.Header("Access-Control-Allow-Origin", "*")
	if strings.HasSuffix(file, ".m3u8") {
		c.Header("Content-Type", "application/vnd.apple.mpegurl")
	} else {
		c.Header("Content-Type", "video/MP2T")
	}

	c.File(filePath)
}