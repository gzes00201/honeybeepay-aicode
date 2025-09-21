#!/bin/bash

# HoneyBeePay 前端開發腳本
# 用途: 啟動前端開發環境

echo "🐝 HoneyBeePay 前端開發環境啟動中..."

# 檢查是否在正確的目錄
if [ ! -d "frontend/honeybeepay-frontend" ]; then
    echo "❌ 錯誤: 請在專案根目錄執行此腳本"
    exit 1
fi

# 進入前端目錄
cd frontend/honeybeepay-frontend

# 檢查 node_modules
if [ ! -d "node_modules" ]; then
    echo "📦 安裝 Node.js 依賴..."
    npm install
else
    echo "✅ Node.js 依賴已安裝"
fi

# 檢查 Angular CLI
if ! command -v ng &> /dev/null; then
    echo "📦 安裝 Angular CLI..."
    npm install -g @angular/cli
fi

# 啟動前端開發服務器 (自動使用代理配置)
echo "🚀 啟動前端開發服務器 (http://localhost:4200)..."
echo "💡 按 Ctrl+C 停止服務"
echo "💡 支援熱重載 - 修改代碼會自動重新編譯"
echo "💡 自動使用代理配置解決 CORS 問題"
echo ""

ng serve --open