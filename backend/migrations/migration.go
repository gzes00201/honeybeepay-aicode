package migrations

import (
	"log"

	"honeybeepay-backend/config"
	"honeybeepay-backend/models"
)

// RunMigrations 執行資料庫遷移
// 自動創建和更新資料庫表格結構
func RunMigrations() {
	log.Println("🔄 開始執行資料庫遷移...")

	// 首先遷移版本管理表格
	err := config.DB.AutoMigrate(&MigrationVersion{})
	if err != nil {
		log.Fatalf("遷移版本管理表格失敗: %v", err)
	}

	// 自動遷移所有模型
	err = config.DB.AutoMigrate(
		&models.Employee{}, // 員工表格
		&models.Salary{},   // 薪資表格
	)

	if err != nil {
		log.Fatalf("資料庫遷移失敗: %v", err)
	}

	// 設置當前版本
	SetVersion("1.0.0")

	log.Println("✅ 資料庫遷移完成")
	log.Println("📋 已創建/更新的表格:")
	log.Println("   - migration_versions (遷移版本管理)")
	log.Println("   - employees (員工表格)")
	log.Println("   - salaries (薪資表格)")
	
	// 記錄遷移資訊
	LogMigrationInfo()
}

// DropTables 刪除所有表格 (僅用於開發環境)
func DropTables() {
	log.Println("⚠️  警告: 即將刪除所有資料庫表格...")

	err := config.DB.Migrator().DropTable(
		&models.Salary{},   // 先刪除有外鍵的表格
		&models.Employee{}, // 再刪除主表格
	)

	if err != nil {
		log.Fatalf("刪除表格失敗: %v", err)
	}

	log.Println("🗑️  所有表格已刪除")
}

// ResetDatabase 重置資料庫 (刪除表格 + 重新遷移)
func ResetDatabase() {
	log.Println("🔄 重置資料庫...")
	DropTables()
	RunMigrations()
	log.Println("✅ 資料庫重置完成")
}