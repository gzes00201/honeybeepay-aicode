#!/bin/bash

# HoneyBeePay Docker 開發環境腳本
# 用途: 使用 Docker Compose 啟動所有服務

echo "🐝 HoneyBeePay Docker 開發環境啟動中..."

# 檢查是否在正確的目錄
if [ ! -f "docker-compose.yml" ]; then
    echo "❌ 錯誤: 請在專案根目錄執行此腳本"
    exit 1
fi

# 檢查 Docker 是否運行
if ! docker info &> /dev/null; then
    echo "❌ 錯誤: Docker 未運行，請先啟動 Docker"
    exit 1
fi

# 啟動所有服務
echo "📦 啟動所有服務 (資料庫、後端、前端)..."
docker-compose up -d

# 等待服務啟動
echo "⏳ 等待服務啟動..."
sleep 15

# 顯示服務狀態
echo "📊 服務狀態:"
docker-compose ps

echo ""
echo "✅ 所有服務已啟動:"
echo "   🌐 前端: http://localhost:4200"
echo "   🔧 後端: http://localhost:8080"
echo "   🗄️  資料庫: localhost:5432"
echo ""
echo "💡 使用 'docker-compose logs -f' 查看日誌"
echo "💡 使用 'docker-compose down' 停止服務"
echo ""

# 顯示日誌選項
read -p "是否要查看服務日誌? (y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "📋 顯示服務日誌 (按 Ctrl+C 退出):"
    docker-compose logs -f
fi