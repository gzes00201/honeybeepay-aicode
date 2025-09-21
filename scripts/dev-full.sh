#!/bin/bash

# HoneyBeePay 完整開發環境腳本
# 用途: 同時啟動後端和前端開發環境

echo "🐝 HoneyBeePay 完整開發環境啟動中..."

# 檢查是否在正確的目錄
if [ ! -f "docker-compose.yml" ]; then
    echo "❌ 錯誤: 請在專案根目錄執行此腳本"
    exit 1
fi

# 啟動資料庫和後端
echo "📦 啟動資料庫和後端服務..."
docker-compose up -d postgres backend

# 等待服務啟動
echo "⏳ 等待服務啟動..."
sleep 10

# 檢查服務狀態
echo "📊 服務狀態:"
docker-compose ps

echo ""
echo "✅ 後端服務已啟動 (http://localhost:8080)"
echo "✅ 資料庫服務已啟動 (localhost:5432)"

# 啟動前端
echo ""
echo "🚀 啟動前端開發服務器..."
cd frontend/honeybeepay-frontend

# 檢查依賴
if [ ! -d "node_modules" ]; then
    echo "📦 安裝前端依賴..."
    npm install
fi

echo "💡 前端將在 http://localhost:4200 啟動"
echo "💡 自動使用代理配置解決 CORS 問題"
echo "💡 按 Ctrl+C 停止所有服務"
echo ""

# 啟動前端 (會阻塞，自動使用代理配置)
ng serve --open