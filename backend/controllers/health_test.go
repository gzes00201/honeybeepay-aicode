package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestHealthCheck 測試健康檢查端點
func TestHealthCheck(t *testing.T) {
	// 設置路由
	router := gin.New()
	router.GET("/api/v1/health", HealthCheck)

	// 創建請求
	req, _ := http.NewRequest("GET", "/api/v1/health", nil)
	w := httptest.NewRecorder()

	// 執行請求
	router.ServeHTTP(w, req)

	// 驗證響應
	assert.Equal(t, http.StatusOK, w.Code)

	// 驗證響應內容
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
	assert.Contains(t, response, "message")
	assert.Equal(t, "HoneyBeePay API 服務運行正常", response["message"])
}
