package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// API 文檔服務器
// 提供 Swagger UI 和 OpenAPI 規格文件
func main() {
	log.Println("🐝 HoneyBeePay API 文檔服務器")
	log.Println("=====================================")

	// 設定 Gin 模式
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// 靜態文件服務
	docsPath := "./docs"
	if _, err := os.Stat(docsPath); os.IsNotExist(err) {
		log.Fatalf("文檔目錄不存在: %s", docsPath)
	}

	// 提供靜態文件
	r.Static("/docs", docsPath)
	r.StaticFile("/", filepath.Join(docsPath, "swagger-ui.html"))
	r.StaticFile("/swagger-ui", filepath.Join(docsPath, "swagger-ui.html"))
	r.StaticFile("/openapi.yaml", filepath.Join(docsPath, "openapi.yaml"))
	r.StaticFile("/swagger.yaml", filepath.Join(docsPath, "swagger.yaml"))

	// API 文檔路由
	r.GET("/api-docs", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger-ui")
	})

	// 健康檢查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "API 文檔服務器運行正常",
			"docs":    "http://localhost:8082/swagger-ui",
		})
	})

	// 啟動服務器
	port := "8082"
	log.Printf("📚 API 文檔服務器啟動中...")
	log.Printf("🌐 訪問地址:")
	log.Printf("   Swagger UI: http://localhost:%s/swagger-ui", port)
	log.Printf("   OpenAPI 規格: http://localhost:%s/openapi.yaml", port)
	log.Printf("   Swagger 規格: http://localhost:%s/swagger.yaml", port)
	log.Printf("   API 文檔: http://localhost:%s/api-docs", port)
	log.Println("=====================================")

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("服務器啟動失敗: %v", err)
	}
}