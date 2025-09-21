#!/bin/bash

# HoneyBeePay 後端開發腳本
# 用途: 啟動後端開發環境

echo "🐝 HoneyBeePay 後端開發環境啟動中..."

# 檢查是否在正確的目錄
if [ ! -f "backend/main.go" ]; then
    echo "❌ 錯誤: 請在專案根目錄執行此腳本"
    exit 1
fi

# 啟動資料庫 (如果還沒啟動)
echo "📦 啟動 PostgreSQL 資料庫..."
docker-compose up -d postgres

# 等待資料庫啟動
echo "⏳ 等待資料庫啟動..."
sleep 5

# 檢查資料庫是否啟動成功
if ! docker-compose ps postgres | grep -q "Up"; then
    echo "❌ 資料庫啟動失敗"
    exit 1
fi

echo "✅ 資料庫已啟動"

# 進入後端目錄
cd backend

# 檢查 .env 檔案
if [ ! -f ".env" ]; then
    if [ -f ".env.example" ]; then
        echo "📝 創建環境變數檔案..."
        cp .env.example .env
    else
        echo "⚠️  警告: 找不到 .env.example 檔案，請手動建立 .env 檔案"
    fi
fi

# 安裝依賴
echo "📦 安裝 Go 依賴..."
go mod tidy

# 檢查是否有 Makefile，如果有則使用 make
if [ -f "Makefile" ]; then
    echo "🔧 使用 Makefile 管理依賴..."
    make deps
else
    echo "📦 直接使用 go mod tidy..."
fi

# 啟動後端服務
echo "🚀 啟動後端服務 (http://localhost:8080)..."
echo "💡 按 Ctrl+C 停止服務"
echo ""

go run main.go