# HoneyBeePay 後端 Makefile
# 提供便捷的開發和部署命令

.PHONY: help build run seed migrate reset clean test status docs

# 預設目標
help:
	@echo "🐝 HoneyBeePay 後端開發命令"
	@echo "================================"
	@echo "make run     - 啟動開發服務器"
	@echo "make build   - 建構執行檔"
	@echo "make deps    - 安裝依賴"
	@echo "make migrate - 執行資料庫遷移"
	@echo "make seed    - 初始化資料庫資料"
	@echo "make reset   - 重置資料庫 (遷移 + 種子)"
	@echo "make status  - 檢查資料庫狀態"
	@echo "make docs    - 啟動 API 文檔服務器"
	@echo "make clean   - 清理建構檔案"
	@echo "make test    - 執行測試"
	@echo "================================"

# 安裝依賴
deps:
	@echo "📦 安裝 Go 依賴..."
	go mod tidy
	go mod download

# 建構執行檔
build:
	@echo "🔨 建構執行檔..."
	go build -o bin/honeybee-backend main.go

# 啟動開發服務器
run:
	@echo "🚀 啟動開發服務器..."
	go run main.go

# 執行資料庫遷移
migrate:
	@echo "🔄 執行資料庫遷移..."
	go run cmd/migrate/main.go -action=migrate

# 初始化資料庫資料
seed:
	@echo "🌱 初始化資料庫資料..."
	go run cmd/seed/main.go

# 重置資料庫 (遷移 + 種子)
reset:
	@echo "🔄 重置資料庫..."
	go run cmd/migrate/main.go -action=reset
	go run cmd/seed/main.go

# 清理建構檔案
clean:
	@echo "🧹 清理建構檔案..."
	rm -rf bin/
	go clean

# 檢查資料庫狀態
status:
	@echo "📊 檢查資料庫狀態..."
	go run cmd/status/main.go

# 啟動 API 文檔服務器
docs:
	@echo "📚 啟動 API 文檔服務器..."
	go run cmd/docs/main.go

# 執行測試
test:
	@echo "🧪 執行測試..."
	go test ./...

# 開發模式 (建構 + 運行)
dev: build run

# 完整重置 (清理 + 遷移 + 種子)
full-reset: clean migrate seed