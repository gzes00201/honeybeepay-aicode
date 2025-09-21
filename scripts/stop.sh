#!/bin/bash

# HoneyBeePay 停止服務腳本
# 用途: 停止所有開發服務

echo "🛑 HoneyBeePay 服務停止中..."

# 檢查是否在正確的目錄
if [ ! -f "docker-compose.yml" ]; then
    echo "❌ 錯誤: 請在專案根目錄執行此腳本"
    exit 1
fi

# 停止 Docker 服務
echo "📦 停止 Docker 服務..."
docker-compose down

# 檢查是否有本機運行的服務
echo "🔍 檢查本機運行的服務..."

# 檢查後端端口
if lsof -i :8080 &> /dev/null; then
    echo "⚠️  檢測到端口 8080 被佔用，可能是本機後端服務"
    echo "💡 請手動停止後端服務 (Ctrl+C)"
fi

# 檢查前端端口
if lsof -i :4200 &> /dev/null; then
    echo "⚠️  檢測到端口 4200 被佔用，可能是本機前端服務"
    echo "💡 請手動停止前端服務 (Ctrl+C)"
fi

echo "✅ 服務停止完成"
echo ""
echo "💡 如需完全清理，請執行:"
echo "   docker-compose down -v  # 移除所有容器和資料"