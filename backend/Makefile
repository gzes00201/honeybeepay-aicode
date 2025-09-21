# HoneyBeePay 後端 Makefile
# 提供便捷的開發和部署命令

.PHONY: help build run seed migrate reset clean test test-verbose test-clean test-coverage test-report status docs

# 預設目標
help:
	@echo "🐝 HoneyBeePay 後端開發命令"
	@echo "================================"
	@echo "make run           - 啟動開發服務器"
	@echo "make build         - 建構執行檔"
	@echo "make deps          - 安裝依賴"
	@echo "make migrate       - 執行資料庫遷移"
	@echo "make seed          - 初始化資料庫資料"
	@echo "make reset         - 重置資料庫 (遷移 + 種子)"
	@echo "make status        - 檢查資料庫狀態"
	@echo "make docs          - 啟動 API 文檔服務器"
	@echo "make clean         - 清理建構檔案"
	@echo "make test          - 執行測試 (基本)"
	@echo "make test-verbose  - 執行測試 (詳細報告)"
	@echo "make test-clean    - 執行測試 (乾淨輸出)"
	@echo "make test-coverage - 執行測試 (含覆蓋率)"
	@echo "make test-report   - 生成測試報告"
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

# 執行測試 (基本)
test:
	@echo "🧪 執行測試..."
	go test ./...

# 執行測試 (詳細報告)
test-verbose:
	@echo "🧪 執行測試 (詳細報告)..."
	@echo "================================"
	@GIN_MODE=release go test ./controllers/... -v
	@echo "================================"
	@echo "✅ 測試完成！"

# 執行測試 (乾淨輸出)
test-clean:
	@echo "🧪 執行測試 (乾淨輸出)..."
	@echo "================================"
	@GIN_MODE=release go test ./controllers/... -v 2>/dev/null | grep -E "(RUN|PASS|FAIL|ok|coverage)"
	@echo "================================"
	@echo "✅ 測試完成！"

# 執行測試 (含覆蓋率)
test-coverage:
	@echo "🧪 執行測試 (含覆蓋率)..."
	@echo "================================"
	go test ./controllers/... -v -cover
	@echo "================================"
	@echo "✅ 測試完成！"

# 生成測試報告
test-report:
	@echo "📊 生成測試報告..."
	@echo "================================"
	@echo "1. 執行測試並生成覆蓋率檔案..."
	go test ./controllers/... -coverprofile=coverage.out -covermode=atomic
	@echo ""
	@echo "2. 生成覆蓋率報告..."
	go tool cover -func=coverage.out
	@echo ""
	@echo "3. 生成 HTML 報告..."
	go tool cover -html=coverage.out -o coverage.html
	@echo ""
	@echo "4. 測試統計..."
	@echo "總測試數: $$(go test ./controllers/... -v 2>&1 | grep -c 'PASS\|FAIL')"
	@echo "通過測試: $$(go test ./controllers/... -v 2>&1 | grep -c 'PASS')"
	@echo "失敗測試: $$(go test ./controllers/... -v 2>&1 | grep -c 'FAIL')"
	@echo ""
	@echo "📁 報告檔案:"
	@echo "  - coverage.out (覆蓋率數據)"
	@echo "  - coverage.html (HTML 報告)"
	@echo "================================"
	@echo "✅ 測試報告生成完成！"

# 開發模式 (建構 + 運行)
dev: build run

# 完整重置 (清理 + 遷移 + 種子)
full-reset: clean migrate seed