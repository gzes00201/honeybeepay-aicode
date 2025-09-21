package models

import (
	"time"

	"gorm.io/gorm"
)

// Employee 員工資料模型
// 定義員工的基本資訊和資料庫結構
type Employee struct {
	ID         uint           `json:"id" gorm:"primaryKey"`                    // 員工 ID (主鍵)
	Name       string         `json:"name" gorm:"not null"`                     // 員工姓名 (必填)
	Email      string         `json:"email" gorm:"unique;not null"`             // 電子郵件 (唯一且必填)
	Position   string         `json:"position"`                                 // 職位
	Department string         `json:"department"`                               // 部門
	HireDate   time.Time      `json:"hire_date"`                               // 入職日期
	CreatedAt  time.Time      `json:"created_at"`                              // 創建時間
	UpdatedAt  time.Time      `json:"updated_at"`                              // 更新時間
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`                 // 軟刪除時間戳
}