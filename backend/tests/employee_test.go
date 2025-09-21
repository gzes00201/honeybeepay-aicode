package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"honeybeepay-backend/controllers"
	"honeybeepay-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestGetEmployees 測試獲取所有員工
func TestGetEmployees(t *testing.T) {
	// 設置路由
	router := gin.New()
	router.GET("/api/v1/employees", controllers.GetEmployees)

	// 創建請求
	req, _ := http.NewRequest("GET", "/api/v1/employees", nil)
	w := httptest.NewRecorder()

	// 執行請求
	router.ServeHTTP(w, req)

	// 驗證響應
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// 驗證響應結構
	assert.Contains(t, response, "data")
	data := response["data"].([]interface{})
	assert.GreaterOrEqual(t, len(data), 2) // 至少應該有 2 個測試員工
}

// TestGetEmployee 測試獲取特定員工
func TestGetEmployee(t *testing.T) {
	// 設置路由
	router := gin.New()
	router.GET("/api/v1/employees/:id", controllers.GetEmployee)

	// 測試存在的員工
	req, _ := http.NewRequest("GET", "/api/v1/employees/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response, "data")

	// 測試不存在的員工
	req, _ = http.NewRequest("GET", "/api/v1/employees/999", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestCreateEmployee 測試創建員工
func TestCreateEmployee(t *testing.T) {
	// 設置路由
	router := gin.New()
	router.POST("/api/v1/employees", controllers.CreateEmployee)

	// 準備測試數據
	newEmployee := models.Employee{
		Name:       "新測試員工",
		Email:      "newtest@example.com",
		Position:   "測試工程師",
		Department: "測試部",
	}

	jsonData, _ := json.Marshal(newEmployee)
	req, _ := http.NewRequest("POST", "/api/v1/employees", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 驗證響應
	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response, "data")

	// 驗證創建的員工資料
	employeeData := response["data"].(map[string]interface{})
	assert.Equal(t, newEmployee.Name, employeeData["name"])
	assert.Equal(t, newEmployee.Email, employeeData["email"])
	assert.Equal(t, newEmployee.Position, employeeData["position"])
	assert.Equal(t, newEmployee.Department, employeeData["department"])
}

// TestCreateEmployeeInvalidData 測試創建員工 - 無效數據
func TestCreateEmployeeInvalidData(t *testing.T) {
	// 設置路由
	router := gin.New()
	router.POST("/api/v1/employees", controllers.CreateEmployee)

	// 準備無效數據 (缺少必填欄位)
	invalidEmployee := map[string]interface{}{
		"name": "無效員工",
		// 缺少 email
	}

	jsonData, _ := json.Marshal(invalidEmployee)
	req, _ := http.NewRequest("POST", "/api/v1/employees", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 驗證響應
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestUpdateEmployee 測試更新員工
func TestUpdateEmployee(t *testing.T) {
	// 設置路由
	router := gin.New()
	router.PUT("/api/v1/employees/:id", controllers.UpdateEmployee)

	// 準備更新數據
	updatedEmployee := models.Employee{
		Name:       "更新後的員工",
		Email:      "test1@example.com", // 保持相同 email
		Position:   "資深軟體工程師",
		Department: "技術部",
	}

	jsonData, _ := json.Marshal(updatedEmployee)
	req, _ := http.NewRequest("PUT", "/api/v1/employees/1", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 驗證響應
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response, "data")

	// 驗證更新後的資料
	employeeData := response["data"].(map[string]interface{})
	assert.Equal(t, updatedEmployee.Name, employeeData["name"])
	assert.Equal(t, updatedEmployee.Position, employeeData["position"])
}

// TestUpdateEmployeeNotFound 測試更新員工 - 不存在
func TestUpdateEmployeeNotFound(t *testing.T) {
	// 設置路由
	router := gin.New()
	router.PUT("/api/v1/employees/:id", controllers.UpdateEmployee)

	// 準備更新數據
	updatedEmployee := models.Employee{
		Name:  "不存在的員工",
		Email: "notfound@example.com",
	}

	jsonData, _ := json.Marshal(updatedEmployee)
	req, _ := http.NewRequest("PUT", "/api/v1/employees/999", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 驗證響應
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestDeleteEmployee 測試刪除員工
func TestDeleteEmployee(t *testing.T) {
	// 設置路由
	router := gin.New()
	router.DELETE("/api/v1/employees/:id", controllers.DeleteEmployee)

	// 測試刪除存在的員工
	req, _ := http.NewRequest("DELETE", "/api/v1/employees/2", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response, "message")
	assert.Equal(t, "員工刪除成功", response["message"])

	// 測試刪除不存在的員工
	req, _ = http.NewRequest("DELETE", "/api/v1/employees/999", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}