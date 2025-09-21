package controllers

import (
	"net/http"
	"strconv"

	"honeybeepay-backend/config"
	"honeybeepay-backend/models"

	"github.com/gin-gonic/gin"
)

// GetSalaries 獲取所有薪資記錄
// GET /api/v1/salaries
func GetSalaries(c *gin.Context) {
	var salaries []models.Salary
	config.DB.Find(&salaries)
	c.JSON(http.StatusOK, gin.H{"data": salaries})
}

// GetSalary 根據 ID 獲取特定薪資記錄
// GET /api/v1/salaries/:id
func GetSalary(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var salary models.Salary

	// 查詢薪資記錄，如果不存在則返回 404
	if err := config.DB.First(&salary, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "薪資記錄不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": salary})
}

// CreateSalary 創建新薪資記錄
// POST /api/v1/salaries
func CreateSalary(c *gin.Context) {
	var salary models.Salary

	// 綁定 JSON 資料到薪資結構體
	if err := c.ShouldBindJSON(&salary); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 創建薪資記錄
	config.DB.Create(&salary)
	c.JSON(http.StatusCreated, gin.H{"data": salary})
}

// UpdateSalary 更新薪資記錄
// PUT /api/v1/salaries/:id
func UpdateSalary(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var salary models.Salary

	// 先查詢薪資記錄是否存在
	if err := config.DB.First(&salary, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "薪資記錄不存在"})
		return
	}

	// 綁定更新資料
	if err := c.ShouldBindJSON(&salary); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 保存更新
	config.DB.Save(&salary)
	c.JSON(http.StatusOK, gin.H{"data": salary})
}

// DeleteSalary 刪除薪資記錄 (軟刪除)
// DELETE /api/v1/salaries/:id
func DeleteSalary(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var salary models.Salary

	// 先查詢薪資記錄是否存在
	if err := config.DB.First(&salary, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "薪資記錄不存在"})
		return
	}

	// 執行軟刪除
	config.DB.Delete(&salary)
	c.JSON(http.StatusOK, gin.H{"message": "薪資記錄刪除成功"})
}
