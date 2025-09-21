package models

import (
	"time"

	"gorm.io/gorm"
)

// Salary 薪資資料模型
// 定義薪資記錄的資訊和與員工的關聯關係
type Salary struct {
	ID         uint           `json:"id" gorm:"primaryKey"`                    // 薪資記錄 ID (主鍵)
	EmployeeID uint           `json:"employee_id" gorm:"not null"`             // 員工 ID (外鍵，必填)
	Employee   Employee       `json:"employee" gorm:"foreignKey:EmployeeID"`   // 員工關聯 (一對一關係)
	Amount     float64        `json:"amount" gorm:"not null"`                   // 薪資金額 (必填)
	Currency   string         `json:"currency" gorm:"default:'TWD'"`           // 貨幣單位 (預設為台幣)
	PayPeriod  string         `json:"pay_period"`                               // 支付週期 (月薪、週薪等)
	PayDate    time.Time      `json:"pay_date"`                                 // 支付日期
	Status     string         `json:"status" gorm:"default:'pending'"`         // 支付狀態 (待處理、已支付、已取消)
	CreatedAt  time.Time      `json:"created_at"`                              // 創建時間
	UpdatedAt  time.Time      `json:"updated_at"`                              // 更新時間
	DeletedAt  gorm.DeletedAt `json:"deleted_at" gorm:"index"`               // 軟刪除時間戳
}