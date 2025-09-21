package main

import (
	"log"

	"honeybeepay-backend/config"
	"honeybeepay-backend/seed"
)

// 獨立的種子數據腳本
// 用於手動初始化或重新初始化資料庫資料
func main() {
	log.Println("🐝 HoneyBeePay 資料庫種子數據腳本")
	log.Println("=====================================")

	// 初始化資料庫連接
	config.InitDB()

	// 執行種子數據初始化
	seed.SeedData()

	log.Println("=====================================")
	log.Println("種子數據腳本執行完成！")
}