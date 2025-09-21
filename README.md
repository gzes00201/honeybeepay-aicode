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

### 🚀 使用開發腳本 (推薦)

我們提供了便捷的 shell 腳本來簡化開發流程：

#### 方法一：混合開發模式 (推薦用於開發)
```bash
# 啟動後端開發環境 (資料庫 + 後端在 Docker，支援熱重載)
./scripts/dev-backend.sh

# 在另一個終端啟動前端開發環境 (本機運行，支援熱重載，使用代理解決 CORS)
./scripts/dev-frontend.sh
```

#### 方法二：完整開發環境
```bash
# 同時啟動後端和前端 (資料庫 + 後端在 Docker，前端在本機)
./scripts/dev-full.sh
```

#### 方法三：完全 Docker 模式
```bash
# 所有服務都在 Docker 中運行 (適合測試)
./scripts/dev-docker.sh
```

#### 停止所有服務
```bash
# 停止所有開發服務
./scripts/stop.sh
```

### 📋 手動啟動方式

#### 混合開發模式 (推薦)
```bash
# 1. 啟動資料庫和後端
docker-compose up -d postgres backend

# 2. 本機開發前端 (自動使用代理解決 CORS)
cd frontend/honeybeepay-frontend
npm install
ng serve
```

#### 完全 Docker 模式
```bash
# 啟動所有服務
docker-compose up -d

# 查看服務狀態
docker-compose ps

# 停止所有服務
docker-compose down
```

## 訪問應用程式

- **前端應用**: http://localhost:4200
- **後端 API**: http://localhost:8080
- **API 文檔**: http://localhost:8080/api/v1/health

## 開發腳本說明

### 📜 腳本功能對比

| 腳本 | 用途 | 資料庫 | 後端 | 前端 | 適用場景 |
|------|------|--------|------|------|----------|
| `dev-backend.sh` | 後端開發 | Docker | 本機 | - | 專注後端開發 |
| `dev-frontend.sh` | 前端開發 | - | - | 本機 | 專注前端開發 |
| `dev-full.sh` | 完整開發 | Docker | Docker | 本機 | 全端開發 |
| `dev-docker.sh` | Docker 測試 | Docker | Docker | Docker | 測試環境 |
| `stop.sh` | 停止服務 | 停止 | 停止 | 停止 | 清理環境 |

### 🎯 推薦開發流程

1. **後端開發**: `./scripts/dev-backend.sh`
2. **前端開發**: `./scripts/dev-frontend.sh` (在另一個終端)
3. **停止服務**: `./scripts/stop.sh`

## 常用開發指令

### Docker 服務管理
```bash
# 進入後端容器
docker-compose exec backend sh

# 進入前端容器
docker-compose exec frontend sh

# 連接到資料庫
docker-compose exec postgres psql -U postgres -d honeybeepay

# 查看特定服務日誌
docker-compose logs -f backend
docker-compose logs -f frontend
docker-compose logs -f postgres

# 重啟特定服務
docker-compose restart backend
docker-compose restart frontend

# 只啟動特定服務
docker-compose up -d postgres backend  # 只啟動資料庫和後端
docker-compose up -d postgres          # 只啟動資料庫
```

### 本機開發指令

#### 前端開發 (本機)
```bash
cd frontend/honeybeepay-frontend

# 安裝依賴
npm install

# 開發模式運行 (支援熱重載)
ng serve

# 建構生產版本
ng build --prod

# 運行測試
ng test

# 程式碼檢查
ng lint
```

#### 後端開發 (本機)
```bash
cd backend

# 安裝/更新依賴
go mod tidy

# 開發模式運行
go run main.go

# 運行測試
go test ./...

# 建構執行檔
go build -o honeybee-backend main.go

# 使用 Makefile (推薦)
make deps    # 安裝依賴
make build   # 建構執行檔
make run     # 啟動開發服務器
make migrate # 執行資料庫遷移
make seed    # 初始化資料庫資料
make status  # 檢查資料庫狀態
make test    # 執行測試
```

### 資料庫操作
```bash
# 連接到 PostgreSQL
docker-compose exec postgres psql -U postgres -d honeybeepay

# 查看資料庫表格
\dt

# 查看員工資料
SELECT * FROM employees;

# 查看薪資資料
SELECT * FROM salaries;

# 退出資料庫
\q
```

### 資料庫遷移管理
```bash
cd backend

# 執行資料庫遷移 (自動創建/更新表格結構)
make migrate

# 檢查資料庫狀態
make status

# 重置資料庫 (刪除 + 遷移 + 種子數據)
make reset

# 手動執行遷移工具
go run cmd/migrate/main.go -action=migrate  # 遷移
go run cmd/migrate/main.go -action=reset    # 重置
go run cmd/migrate/main.go -action=drop     # 刪除表格
```

### 種子數據 (Mock 資料)
```bash
# 後端啟動時會自動執行遷移和初始化預設資料 (僅開發環境)
# 包含 8 個員工和 16 筆薪資記錄

# 手動初始化種子數據
cd backend
make seed

# 或直接執行
go run cmd/seed/main.go
```

**預設資料包含：**
- **8 個員工**: 不同部門和職位
- **16 筆薪資記錄**: 包含已支付、待處理等不同狀態
- **多月份資料**: 1月、2月、3月的薪資記錄

**遷移功能：**
- **自動遷移**: 啟動時自動執行資料庫結構遷移
- **版本管理**: 追蹤資料庫遷移版本
- **表格管理**: 自動創建/更新 employees 和 salaries 表格
- **狀態檢查**: 檢查資料庫連接和表格狀態

### API 文檔
```bash
cd backend

# 啟動 API 文檔服務器
make docs

# 或直接執行
go run cmd/docs/main.go
```

**文檔服務器功能：**
- **Swagger UI**: 互動式 API 文檔界面
- **OpenAPI 規格**: 完整的 API 規格文件
- **在線測試**: 直接在瀏覽器中測試 API
- **自動更新**: 文檔與代碼同步更新

**使用方式：**

#### 方法一：使用文檔服務器 (推薦)
```bash
cd backend
make docs
# 訪問: http://localhost:8082/swagger-ui
```

#### 方法二：直接打開 HTML 文件
```bash
# 雙擊打開 backend/docs/swagger-ui.html
# 自動檢測本地文件模式，使用內嵌規格
```

**訪問地址：**
- Swagger UI: http://localhost:8082/swagger-ui
- OpenAPI 規格: http://localhost:8082/openapi.yaml
- API 文檔: http://localhost:8082/api-docs
- 本地文件: 直接雙擊 `swagger-ui.html`

## 故障排除

### 常見問題

1. **CORS 跨域問題**
   ```bash
   # 錯誤訊息: "strict-origin-when-cross-origin"
   # 解決方案: Angular 已自動配置代理
   
   # 前端啟動時自動使用代理 (angular.json 已配置)
   ./scripts/dev-frontend.sh
   
   # 或直接使用 ng serve (代理配置已內建)
   ng serve
   ```

2. **服務啟動失敗**
   ```bash
   # 查看所有服務狀態
   docker-compose ps
   
   # 查看服務日誌
   docker-compose logs
   
   # 重新建構並啟動
   docker-compose up -d --build
   ```

3. **端口被佔用**
   ```bash
   # 查看端口使用情況
   lsof -i :8080  # 後端端口
   lsof -i :4200  # 前端端口
   lsof -i :5432  # 資料庫端口
   
   # 停止所有服務
   docker-compose down
   ```

4. **資料庫連接問題**
   ```bash
   # 檢查資料庫服務狀態
   docker-compose logs postgres
   
   # 重啟資料庫服務
   docker-compose restart postgres
   ```

5. **Material Icons 不顯示**
   ```bash
   # 問題: mat-icon 組件顯示為空白或文字
   # 解決方案: 確保 Material Icons 字體已載入
   
   # 檢查 index.html 是否包含字體連結
   grep "Material+Icons" frontend/honeybeepay-frontend/src/index.html
   
   # 檢查網路連接是否正常載入字體
   # 瀏覽器開發者工具 -> Network -> 查看 fonts.googleapis.com 請求
   ```

6. **API 調用失敗**
   ```bash
   # 檢查後端服務是否正常
   curl http://localhost:8080/api/v1/health
   
   # 檢查前端代理配置
   cat frontend/honeybeepay-frontend/proxy.conf.json
   ```

7. **清除所有容器和資料**
   ```bash
   # 停止並移除所有容器
   docker-compose down -v
   
   # 重新啟動
   docker-compose up -d
   ```

## 開發環境需求

### 最小需求 (使用 Docker)
- **Docker**: 20+
- **Docker Compose**: 2.0+

### 本機開發需求 (可選)
- **Go**: 1.21+
- **Node.js**: 18+
- **Angular CLI**: 16+

> **建議**: 使用混合模式開發 - 資料庫用 Docker，前端在本機開發以獲得更好的開發體驗 (熱重載、除錯等)