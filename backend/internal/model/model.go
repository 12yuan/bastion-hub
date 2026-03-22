package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Username  string         `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Password  string         `json:"-" gorm:"size:255;not null"` // 不返回给前端
	Nickname  string         `json:"nickname" gorm:"size:50"`
	Email     string         `json:"email" gorm:"size:100"`
	Role      string         `json:"role" gorm:"size:20;default:'user'"` // admin/user
	Status    int            `json:"status" gorm:"default:1"`            // 1:启用 0:禁用
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// Host 主机模型
type Host struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"size:100;not null"`
	Host        string         `json:"host" gorm:"size:255;not null"`
	Port        int            `json:"port" gorm:"default:22"`
	User        string         `json:"user" gorm:"size:50;not null"`
	AuthType    string         `json:"auth_type" gorm:"size:20;default:'password'"` // password/key
	Password    string         `json:"-" gorm:"size:255"`                            // 加密存储
	PrivateKey  string         `json:"-" gorm:"type:text"`                           // 私钥内容
	Passphrase  string         `json:"-" gorm:"size:255"`                            // 私钥密码
	GroupID     *uint          `json:"group_id"`
	Group       *Group         `json:"group,omitempty"`
	Description string         `json:"description" gorm:"size:500"`
	Status      int            `json:"status" gorm:"default:1"` // 1:启用 0:禁用
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// Group 主机分组模型
type Group struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"size:100;not null"`
	Description string         `json:"description" gorm:"size:500"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// Session SSH 会话记录
type Session struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id"`
	User      *User     `json:"user,omitempty"`
	HostID    uint      `json:"host_id"`
	Host      *Host     `json:"host,omitempty"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Status    string    `json:"status" gorm:"size:20"` // active/closed/error
}

// AuditLog 审计日志
type AuditLog struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id"`
	User      *User     `json:"user,omitempty"`
	SessionID *uint     `json:"session_id"`
	Action    string    `json:"action" gorm:"size:50"` // login/logout/command
	Detail    string    `json:"detail" gorm:"type:text"`
	IP        string    `json:"ip" gorm:"size:50"`
	CreatedAt time.Time `json:"created_at"`
}
