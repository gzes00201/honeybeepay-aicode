package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthCheck 健康檢查端點
// 用於檢查 API 服務是否正常運行
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "HoneyBeePay API 服務運行正常",
	})
}