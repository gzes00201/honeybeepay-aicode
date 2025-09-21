# HoneyBeePay - 小蜜蜂薪資管理系統

一個現代化的薪資管理系統，使用 Golang 後端和 Angular 前端開發。

## 專案結構

```
HoneyBeePay/
├── backend/          # Golang 後端
├── frontend/         # Angular 前端
├── docker-compose.yml
└── README.md
```

## 技術棧

### 後端
- **Golang** - 主要開發語言
- **Gin** - Web 框架
- **GORM** - ORM 框架
- **PostgreSQL** - 資料庫

### 前端
- **Angular** - 前端框架
- **Angular Material** - UI 組件庫
- **TypeScript** - 開發語言

## 快速開始

### 後端開發
```bash
cd backend
go mod tidy
go run main.go
```

### 前端開發
```bash
cd frontend
npm install
ng serve
```

### 使用 Docker
```bash
docker-compose up -d
```

## 開發環境

- Go 1.21+
- Node.js 18+
- Angular CLI 16+
- PostgreSQL 14+