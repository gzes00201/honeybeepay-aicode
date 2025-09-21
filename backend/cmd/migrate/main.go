package main

import (
	"flag"
	"log"
	"os"

	"honeybeepay-backend/config"
	"honeybeepay-backend/migrations"
)

// 資料庫遷移管理工具
// 提供遷移、重置等資料庫管理功能
func main() {
	log.Println("🐝 HoneyBeePay 資料庫遷移工具")
	log.Println("=====================================")

	// 解析命令行參數
	var action = flag.String("action", "migrate", "執行動作: migrate, reset, drop")
	flag.Parse()

	// 初始化資料庫連接
	config.InitDB()

	// 根據參數執行相應操作
	switch *action {
	case "migrate":
		log.Println("📋 執行資料庫遷移...")
		migrations.RunMigrations()
	case "reset":
		log.Println("🔄 重置資料庫...")
		migrations.ResetDatabase()
	case "drop":
		log.Println("🗑️  刪除所有表格...")
		migrations.DropTables()
	default:
		log.Printf("❌ 未知的操作: %s", *action)
		log.Println("可用的操作:")
		log.Println("  migrate - 執行資料庫遷移")
		log.Println("  reset   - 重置資料庫 (刪除 + 重新遷移)")
		log.Println("  drop    - 刪除所有表格")
		os.Exit(1)
	}

	log.Println("=====================================")
	log.Println("遷移工具執行完成！")
}