package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go_backend/services"
)

func ProfileIndex(c *gin.Context) {
	var req struct {
		Page     int    `json:"page"`
		PerPage  int    `json:"per_page"`
		PageSize int    `json:"page_size"`
		Q        string `json:"q"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Page = 1
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize > 0 {
		req.PerPage = req.PageSize
	}
	if req.PerPage <= 0 {
		req.PerPage = 10
	}
	result, err := services.GetAllProfiles(req.Page, req.PerPage, req.Q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}
// (rest of file unchanged)

func ProfileCreate(c *gin.Context) {
	var req struct {
		Title       string  `json:"title" binding:"required"`
		ProfileType string  `json:"profile_type"`
		Days        int     `json:"days"`
		PriceUSD    float64 `json:"price_usd"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	profile, err := services.CreateProfile(req.Title, req.ProfileType, req.Days, req.PriceUSD)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Created", "data": profile})
}

func ProfileGetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}
	profile, err := services.GetProfileByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if profile == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Not found"})
		return
	}
	c.JSON(http.StatusOK, profile)
}

func ProfileUpdate(c *gin.Context) {
	var req struct {
		ID          int     `json:"id" binding:"required"`
		Title       string  `json:"title"`
		ProfileType string  `json:"profile_type"`
		Days        int     `json:"days"`
		PriceUSD    float64 `json:"price_usd"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	profile, err := services.UpdateProfile(req.ID, req.Title, req.ProfileType, req.Days, req.PriceUSD)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Updated", "data": profile})
}

func ProfileDelete(c *gin.Context) {
	var req struct {
		ID int `json:"id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	if err := services.DeleteProfile(req.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}