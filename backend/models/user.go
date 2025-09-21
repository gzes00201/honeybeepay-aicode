package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用戶資料模型
// 用於系統登入和權限管理
type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`                    // 用戶 ID (主鍵)
	Username  string         `json:"username" gorm:"unique;not null"`         // 用戶名 (唯一且必填)
	Email     string         `json:"email" gorm:"unique;not null"`             // 電子郵件 (唯一且必填)
	Password  string         `json:"-" gorm:"not null"`                       // 密碼 (不返回給前端)
	Role      string         `json:"role" gorm:"default:'user'"`              // 角色 (admin, hr, manager, user)
	IsActive  bool           `json:"is_active" gorm:"default:true"`          // 是否啟用
	LastLogin *time.Time     `json:"last_login"`                              // 最後登入時間
	CreatedAt time.Time      `json:"created_at"`                              // 創建時間
	UpdatedAt time.Time      `json:"updated_at"`                              // 更新時間
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`               // 軟刪除時間戳
}