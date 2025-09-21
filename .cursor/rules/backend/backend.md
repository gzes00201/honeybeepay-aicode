# HoneyBeePay 後端開發規範

## 技術棧
- **語言**: Golang
- **框架**: Gin
- **ORM**: GORM
- **資料庫**: PostgreSQL (開發) / SQLite (測試)
- **容器化**: Docker

## 專案結構
```
backend/
├── controllers/           # API 控制器 (CRUD 操作)
├── models/               # 資料模型 (Employee, Salary)
├── routes/               # 路由設定
├── config/               # 配置檔案 (資料庫連接)
├── migrations/           # 資料庫遷移
├── seed/                 # 種子資料
├── cmd/                  # 命令行工具
│   ├── migrate/         # 遷移工具
│   ├── seed/            # 種子工具
│   ├── status/          # 狀態檢查
│   └── docs/            # 文檔生成
├── main.go              # 主程式入口
├── go.mod               # Go 模組依賴
├── Makefile             # 建構腳本
└── Dockerfile           # Docker 配置
```

## 核心業務模型

### Employee (員工)
```go
type Employee struct {
    ID         uint      `json:"id" gorm:"primaryKey"`
    Name       string    `json:"name" gorm:"not null"`
    Email      string    `json:"email" gorm:"unique;not null"`
    Position   string    `json:"position"`
    Department string    `json:"department"`
    HireDate   time.Time `json:"hire_date"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
    DeletedAt  gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}
```

### Salary (薪資)
```go
type Salary struct {
    ID         uint      `json:"id" gorm:"primaryKey"`
    EmployeeID uint      `json:"employee_id" gorm:"not null"`
    Employee   Employee  `json:"employee" gorm:"foreignKey:EmployeeID"`
    Amount     float64   `json:"amount" gorm:"not null"`
    Currency   string    `json:"currency" gorm:"default:'TWD'"`
    PayPeriod  string    `json:"pay_period"` // monthly, weekly, etc.
    PayDate    time.Time `json:"pay_date"`
    Status     string    `json:"status" gorm:"default:'pending'"` // pending, paid, cancelled
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
    DeletedAt  gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}
```

## API 端點結構

### 員工管理 API
- `GET /api/v1/employees` - 獲取所有員工
- `GET /api/v1/employees/:id` - 獲取特定員工
- `POST /api/v1/employees` - 創建員工
- `PUT /api/v1/employees/:id` - 更新員工
- `DELETE /api/v1/employees/:id` - 刪除員工

### 薪資管理 API
- `GET /api/v1/salaries` - 獲取所有薪資記錄
- `GET /api/v1/salaries/:id` - 獲取特定薪資記錄
- `POST /api/v1/salaries` - 創建薪資記錄
- `PUT /api/v1/salaries/:id` - 更新薪資記錄
- `DELETE /api/v1/salaries/:id` - 刪除薪資記錄

### 系統 API
- `GET /api/v1/health` - 健康檢查

## 開發規範

### 1. 控制器規範
- 所有 API 邏輯放在 `controllers/` 目錄
- 使用 Gin 框架處理 HTTP 請求
- 統一的 JSON 回應格式
- 適當的錯誤處理和狀態碼

### 2. 模型規範
- 資料模型定義在 `models/` 目錄
- 使用 GORM 標籤進行資料庫映射
- 支援軟刪除功能
- 適當的 JSON 序列化標籤

### 3. 路由規範
- API 路由定義在 `routes/routes.go`
- 使用版本化 API (`/api/v1/`)
- 適當的中間件配置
- RESTful 設計原則

### 4. 配置管理
- 使用 `.env` 檔案管理環境變數
- 資料庫連接配置在 `config/database.go`
- 支援開發、測試、生產環境

### 5. 錯誤處理
- 使用統一的 JSON 錯誤回應格式
- 適當的 HTTP 狀態碼
- 詳細的錯誤訊息記錄

## 測試規範

### 1. 測試命令
- **標準測試**: `make test-clean` (必須使用)
- **覆蓋率測試**: `make test-coverage`
- **詳細報告**: `make test-verbose`
- **完整報告**: `make test-report`

### 2. 測試要求
- 測試覆蓋率目標 > 80%
- 測試檔案與被測試程式碼放在同一目錄
- 使用 `TestXxx` 格式命名測試函數
- 使用 SQLite 記憶體資料庫進行測試

### 3. 測試結構
```go
func TestXxx(t *testing.T) {
    // 設置測試資料庫
    db := setupTestDB()
    
    // 設置路由
    router := gin.New()
    router.GET("/api/v1/endpoint", func(c *gin.Context) {
        // 暫時替換全域 DB
        originalDB := config.DB
        config.DB = db
        defer func() { config.DB = originalDB }()
        
        ControllerFunction(c)
    })
    
    // 執行測試
    // 驗證結果
}
```

## 常用指令

### 開發環境
```bash
# 啟動後端開發服務器
./scripts/dev-backend.sh

# 或使用 Makefile
make run
```

### 測試命令
```bash
make test-clean             # 後端測試 (標準命令)
make test-coverage          # 後端測試 (含覆蓋率)
make test-report            # 生成測試報告
```

### 資料庫管理
```bash
make migrate                # 執行資料庫遷移
make seed                   # 初始化資料庫資料
make reset                  # 重置資料庫
make status                 # 檢查資料庫狀態
```

### 建構和部署
```bash
make build                  # 建構執行檔
make clean                  # 清理建構檔案
make docs                   # 啟動 API 文檔服務器
```

## 代碼風格

### 1. 命名規範
- 使用有意義的變數和函數名稱
- 遵循 Go 的命名慣例
- 公開函數使用大寫開頭
- 私有函數使用小寫開頭

### 2. 註釋規範
- 重要邏輯添加中文註釋
- 公開函數必須有註釋
- 使用 Go 文檔註釋格式

### 3. 格式化
- 使用 `go fmt` 格式化代碼
- 使用 `gofmt` 進行代碼檢查
- 遵循 Go 的縮排和空格規範

## 注意事項

1. 所有 API 回應使用統一的 JSON 格式
2. 資料庫操作使用 GORM 的軟刪除功能
3. 開發時使用熱重載提高效率
4. 生產環境需要適當的錯誤處理和日誌記錄
5. 使用 Docker 進行容器化部署
6. 支援水平擴展和負載均衡

## 依賴管理

### 主要依賴
- `github.com/gin-gonic/gin` - Web 框架
- `gorm.io/gorm` - ORM 框架
- `gorm.io/driver/postgres` - PostgreSQL 驅動
- `gorm.io/driver/sqlite` - SQLite 驅動 (測試用)
- `github.com/stretchr/testify` - 測試框架

### 開發依賴
- `github.com/swaggo/gin-swagger` - API 文檔
- `github.com/swaggo/swag` - Swagger 生成工具
