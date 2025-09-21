package tests

import (
	"log"
	"os"
	"testing"

	"honeybeepay-backend/config"
	"honeybeepay-backend/migrations"
	"honeybeepay-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestDB 測試用資料庫實例
var TestDB *gorm.DB

// SetupTestDB 設置測試資料庫
func SetupTestDB() *gorm.DB {
	// 使用 SQLite 記憶體資料庫進行測試
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatalf("測試資料庫連接失敗: %v", err)
	}

	// 執行遷移
	db.AutoMigrate(
		&models.Employee{},
		&models.Salary{},
	)

	return db
}

// SetupTestData 設置測試數據
func SetupTestData(db *gorm.DB) {
	// 創建測試員工
	employees := []models.Employee{
		{
			Name:       "測試員工1",
			Email:      "test1@example.com",
			Position:   "軟體工程師",
			Department: "技術部",
		},
		{
			Name:       "測試員工2",
			Email:      "test2@example.com",
			Position:   "產品經理",
			Department: "產品部",
		},
	}

	for _, employee := range employees {
		db.Create(&employee)
	}

	// 創建測試薪資記錄
	salaries := []models.Salary{
		{
			EmployeeID: 1,
			Amount:     50000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			Status:     "paid",
		},
		{
			EmployeeID: 2,
			Amount:     60000,
			Currency:   "TWD",
			PayPeriod:  "monthly",
			Status:     "pending",
		},
	}

	for _, salary := range salaries {
		db.Create(&salary)
	}
}

// TestMain 測試主函數
func TestMain(m *testing.M) {
	// 設置測試環境
	gin.SetMode(gin.TestMode)
	
	// 設置測試資料庫
	TestDB = SetupTestDB()
	config.DB = TestDB
	
	// 設置測試數據
	SetupTestData(TestDB)
	
	// 運行測試
	code := m.Run()
	
	// 清理
	os.Exit(code)
}

// AssertEmployeeEqual 比較員工資料是否相等
func AssertEmployeeEqual(t *testing.T, expected, actual models.Employee) {
	assert.Equal(t, expected.Name, actual.Name)
	assert.Equal(t, expected.Email, actual.Email)
	assert.Equal(t, expected.Position, actual.Position)
	assert.Equal(t, expected.Department, actual.Department)
}

// AssertSalaryEqual 比較薪資資料是否相等
func AssertSalaryEqual(t *testing.T, expected, actual models.Salary) {
	assert.Equal(t, expected.EmployeeID, actual.EmployeeID)
	assert.Equal(t, expected.Amount, actual.Amount)
	assert.Equal(t, expected.Currency, actual.Currency)
	assert.Equal(t, expected.PayPeriod, actual.PayPeriod)
	assert.Equal(t, expected.Status, actual.Status)
}