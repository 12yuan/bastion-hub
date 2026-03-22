package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/12yuan/bastion-hub/backend/internal/model"
	"github.com/12yuan/bastion-hub/backend/internal/ssh"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// 允许跨域
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// SSHWebSocket WebSocket SSH 终端
func (s *Server) SSHWebSocket(c *gin.Context) {
	hostID := c.Param("host_id")
	userID := c.GetUint("user_id")

	// 获取主机信息
	var host model.Host
	if err := s.db.First(&host, hostID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	// 升级为 WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// 创建会话记录
	session := model.Session{
		UserID:    userID,
		HostID:    host.ID,
		StartTime: time.Now(),
		Status:    "active",
	}
	s.db.Create(&session)

	// 记录审计日志
	auditLog := model.AuditLog{
		UserID:    userID,
		SessionID: &session.ID,
		Action:    "ssh_connect",
		Detail:    "连接到主机: " + host.Name + " (" + host.Host + ")",
		IP:        c.ClientIP(),
		CreatedAt: time.Now(),
	}
	s.db.Create(&auditLog)

	// 连接 SSH
	sshClient, err := ssh.Connect(&host, s.config.SSH.Timeout)
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte("连接失败: "+err.Error()+"\r\n"))
		session.Status = "error"
		session.EndTime = time.Now()
		s.db.Save(&session)
		return
	}
	defer sshClient.Close()

	// 启动 SSH 会话
	ssh.HandleSSHSession(sshClient, conn, &session, s.db)
}
