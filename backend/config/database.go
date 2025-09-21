package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB 全域資料庫連接實例
var DB *gorm.DB

// InitDB 初始化資料庫連接
// 從環境變數讀取資料庫配置並建立連接
func InitDB() {
	var err error
	
	// 從環境變數讀取資料庫主機地址，預設為 localhost
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	
	// 從環境變數讀取資料庫端口，預設為 5432
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}
	
	// 從環境變數讀取資料庫用戶名，預設為 postgres
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "postgres"
	}
	
	// 從環境變數讀取資料庫密碼，預設為 password
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		password = "password"
	}
	
	// 從環境變數讀取資料庫名稱，預設為 honeybeepay
	dbname := os.Getenv("DB_NAME")
	if dbname == "" {
		dbname = "honeybeepay"
	}

	// 構建 PostgreSQL 連接字串
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	// 建立資料庫連接
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("資料庫連接失敗:", err)
	}

	log.Println("資料庫連接成功")
}