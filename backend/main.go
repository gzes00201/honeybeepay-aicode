package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"honeybeepay-backend/config"
	"honeybeepay-backend/migrations"
	"honeybeepay-backend/routes"
	"honeybeepay-backend/seed"
)

// main 主程式入口點
// 負責初始化資料庫、設定路由並啟動 HTTP 服務器
func main() {
	// 載入環境變數檔案
	if err := godotenv.Load(); err != nil {
		log.Println("未找到 .env 檔案")
	}

	// 初始化資料庫連接
	config.InitDB()

	// 執行資料庫遷移
	migrations.RunMigrations()

	// 初始化預設資料 (僅在開發環境)
	if os.Getenv("GIN_MODE") != "release" {
		seed.SeedData()
	}

	// 設定 Gin 路由器
	r := gin.Default()

	// 設定 API 路由
	routes.SetupRoutes(r)

	// 從環境變數獲取端口號，如果沒有則使用預設值 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("服務器啟動中，端口: %s", port)
	r.Run(":" + port)
}