package controllers

import (
	"net/http"
	"strconv"

	"honeybeepay-backend/config"
	"honeybeepay-backend/models"

	"github.com/gin-gonic/gin"
)

// GetEmployees 獲取所有員工列表
// GET /api/v1/employees
func GetEmployees(c *gin.Context) {
	var employees []models.Employee
	config.DB.Find(&employees)
	c.JSON(http.StatusOK, gin.H{"data": employees})
}

// GetEmployee 根據 ID 獲取特定員工
// GET /api/v1/employees/:id
func GetEmployee(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var employee models.Employee

	// 查詢員工，如果不存在則返回 404
	if err := config.DB.First(&employee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "員工不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": employee})
}

// CreateEmployee 創建新員工
// POST /api/v1/employees
func CreateEmployee(c *gin.Context) {
	var employee models.Employee

	// 綁定 JSON 資料到員工結構體
	if err := c.ShouldBindJSON(&employee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 創建員工記錄
	config.DB.Create(&employee)
	c.JSON(http.StatusCreated, gin.H{"data": employee})
}

// UpdateEmployee 更新員工資訊
// PUT /api/v1/employees/:id
func UpdateEmployee(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var employee models.Employee

	// 先查詢員工是否存在
	if err := config.DB.First(&employee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "員工不存在"})
		return
	}

	// 綁定更新資料
	if err := c.ShouldBindJSON(&employee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 保存更新
	config.DB.Save(&employee)
	c.JSON(http.StatusOK, gin.H{"data": employee})
}

// DeleteEmployee 刪除員工 (軟刪除)
// DELETE /api/v1/employees/:id
func DeleteEmployee(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var employee models.Employee

	// 先查詢員工是否存在
	if err := config.DB.First(&employee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "員工不存在"})
		return
	}

	// 執行軟刪除
	config.DB.Delete(&employee)
	c.JSON(http.StatusOK, gin.H{"message": "員工刪除成功"})
}
