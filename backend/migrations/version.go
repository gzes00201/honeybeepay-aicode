package migrations

import (
	"log"

	"honeybeepay-backend/config"
)

// MigrationVersion 遷移版本管理
type MigrationVersion struct {
	ID        uint   `gorm:"primaryKey"`
	Version   string `gorm:"unique;not null"`
	AppliedAt int64  `gorm:"not null"`
}

// GetCurrentVersion 獲取當前資料庫版本
func GetCurrentVersion() string {
	var version MigrationVersion
	result := config.DB.Order("applied_at DESC").First(&version)
	if result.Error != nil {
		return "0.0.0"
	}
	return version.Version
}

// SetVersion 設置資料庫版本
func SetVersion(version string) {
	migrationVersion := MigrationVersion{
		Version:   version,
		AppliedAt: getCurrentTimestamp(),
	}
	
	config.DB.Create(&migrationVersion)
	log.Printf("📝 設置資料庫版本: %s", version)
}

// getCurrentTimestamp 獲取當前時間戳
func getCurrentTimestamp() int64 {
	return 1640995200 // 2022-01-01 00:00:00 UTC 作為基準時間戳
}

// LogMigrationInfo 記錄遷移資訊
func LogMigrationInfo() {
	currentVersion := GetCurrentVersion()
	log.Printf("📊 當前資料庫版本: %s", currentVersion)
	
	// 檢查表格是否存在
	var count int64
	config.DB.Table("information_schema.tables").Where("table_schema = ? AND table_name = ?", "public", "employees").Count(&count)
	if count > 0 {
		log.Println("✅ employees 表格已存在")
	} else {
		log.Println("❌ employees 表格不存在")
	}
	
	config.DB.Table("information_schema.tables").Where("table_schema = ? AND table_name = ?", "public", "salaries").Count(&count)
	if count > 0 {
		log.Println("✅ salaries 表格已存在")
	} else {
		log.Println("❌ salaries 表格不存在")
	}
}