package main

import (
	"log"

	"honeybeepay-backend/config"
	"honeybeepay-backend/migrations"
)

// 資料庫狀態檢查工具
// 顯示資料庫連接狀態、表格資訊、版本等
func main() {
	log.Println("🐝 HoneyBeePay 資料庫狀態檢查")
	log.Println("=====================================")

	// 初始化資料庫連接
	config.InitDB()

	// 檢查資料庫連接
	log.Println("🔗 資料庫連接狀態:")
	if config.DB != nil {
		sqlDB, err := config.DB.DB()
		if err != nil {
			log.Printf("❌ 無法獲取資料庫實例: %v", err)
			return
		}
		
		if err := sqlDB.Ping(); err != nil {
			log.Printf("❌ 資料庫連接失敗: %v", err)
			return
		}
		log.Println("✅ 資料庫連接正常")
	} else {
		log.Println("❌ 資料庫實例為空")
		return
	}

	log.Println("")

	// 檢查遷移版本
	log.Println("📊 遷移版本資訊:")
	migrations.LogMigrationInfo()

	log.Println("")

	// 檢查表格記錄數量
	log.Println("📈 資料統計:")
	
	var employeeCount int64
	config.DB.Model(&struct{}{}).Table("employees").Count(&employeeCount)
	log.Printf("   員工數量: %d", employeeCount)
	
	var salaryCount int64
	config.DB.Model(&struct{}{}).Table("salaries").Count(&salaryCount)
	log.Printf("   薪資記錄數量: %d", salaryCount)

	log.Println("")
	log.Println("=====================================")
	log.Println("狀態檢查完成！")
}