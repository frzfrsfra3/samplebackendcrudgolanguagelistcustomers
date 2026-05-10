package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go_backend/services"
)

func TVIndex(c *gin.Context) {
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
	// page_size overrides per_page (mirrors Node.js)
	if req.PageSize > 0 {
		req.PerPage = req.PageSize
	}
	if req.PerPage <= 0 {
		req.PerPage = 10
	}
	result, err := services.GetCustomers(req.Page, req.PerPage, req.Q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func TVPending(c *gin.Context) {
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
	result, err := services.GetPendingCustomers(req.Page, req.PerPage, req.Q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func TVGetProfiles(c *gin.Context) {
	userID, _ := c.Get("userID")
	profiles, err := services.GetProfilesForActivation(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, profiles)
}

func TVCreate(c *gin.Context) {
	var input services.CreateCustomerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	userID, _ := c.Get("userID")
	customer, err := services.CreateCustomer(input, userID.(int))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Customer created", "data": customer})
}

func TVGetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}
	data, err := services.GetCustomerByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func TVUpdate(c *gin.Context) {
	var input services.UpdateCustomerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	result, err := services.UpdateCustomer(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Updated", "data": result})
}

func TVActivate(c *gin.Context) {
	var input services.ActivateCustomerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	result, err := services.ActivateCustomer(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Activated", "data": result})
}

func TVDelete(c *gin.Context) {
	var req struct {
		ID int `json:"id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	if err := services.DeleteCustomer(req.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}

func TVActivateOrCancel(c *gin.Context) {
	var input services.ActivateOrCancelInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	result, err := services.ActivateOrCancel(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Status updated", "data": result})
}