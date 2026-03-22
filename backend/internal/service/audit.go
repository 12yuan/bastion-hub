package service

import (
	"time"

	"github.com/12yuan/bastion-hub/backend/internal/model"
	"gorm.io/gorm"
)

// AuditService 审计服务
type AuditService struct {
	db *gorm.DB
}

// NewAuditService 创建审计服务
func NewAuditService(db *gorm.DB) *AuditService {
	return &AuditService{db: db}
}

// Log 记录审计日志
func (s *AuditService) Log(userID uint, action, detail, ip string) {
	log := model.AuditLog{
		UserID:    userID,
		Action:    action,
		Detail:    detail,
		IP:        ip,
		CreatedAt: time.Now(),
	}
	s.db.Create(&log)
}

// LogWithSession 记录带会话的审计日志
func (s *AuditService) LogWithSession(userID uint, sessionID uint, action, detail, ip string) {
	log := model.AuditLog{
		UserID:    userID,
		SessionID: &sessionID,
		Action:    action,
		Detail:    detail,
		IP:        ip,
		CreatedAt: time.Now(),
	}
	s.db.Create(&log)
}
