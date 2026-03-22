package api

import (
	"net/http"
	"strconv"

	"github.com/12yuan/bastion-hub/backend/internal/model"
	"github.com/12yuan/bastion-hub/backend/internal/ssh"
	"github.com/gin-gonic/gin"
)

// ListHosts 获取主机列表
func (s *Server) ListHosts(c *gin.Context) {
	userID := c.GetUint("user_id")

	var hosts []model.Host
	query := s.db.Model(&model.Host{})

	// 按分组筛选
	if groupID := c.Query("group_id"); groupID != "" {
		query = query.Where("group_id = ?", groupID)
	}

	// 搜索
	if search := c.Query("search"); search != "" {
		query = query.Where("name LIKE ? OR host LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	query = query.Order("created_at DESC")

	// 分页
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if pageSize > 100 {
		pageSize = 100
	}

	var total int64
	query.Count(&total)

	offset := (page - 1) * pageSize
	query = query.Preload("Group").Offset(offset).Limit(pageSize)

	if err := query.Find(&hosts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取主机列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  hosts,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
	_ = userID // 用于后续权限控制
}

// GetHost 获取主机详情
func (s *Server) GetHost(c *gin.Context) {
	id := c.Param("id")

	var host model.Host
	if err := s.db.Preload("Group").First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	c.JSON(http.StatusOK, host)
}

// CreateHost 创建主机
func (s *Server) CreateHost(c *gin.Context) {
	var host model.Host
	if err := c.ShouldBindJSON(&host); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
		return
	}

	// 默认值
	if host.Port == 0 {
		host.Port = 22
	}
	if host.AuthType == "" {
		host.AuthType = "password"
	}

	if err := s.db.Create(&host).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建主机失败"})
		return
	}

	c.JSON(http.StatusCreated, host)
}

// UpdateHost 更新主机
func (s *Server) UpdateHost(c *gin.Context) {
	id := c.Param("id")

	var host model.Host
	if err := s.db.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	var req model.Host
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	// 更新字段
	if req.Name != "" {
		host.Name = req.Name
	}
	if req.Host != "" {
		host.Host = req.Host
	}
	if req.Port != 0 {
		host.Port = req.Port
	}
	if req.User != "" {
		host.User = req.User
	}
	if req.AuthType != "" {
		host.AuthType = req.AuthType
	}
	if req.Password != "" {
		host.Password = req.Password
	}
	if req.PrivateKey != "" {
		host.PrivateKey = req.PrivateKey
	}
	if req.Passphrase != "" {
		host.Passphrase = req.Passphrase
	}
	if req.GroupID != nil {
		host.GroupID = req.GroupID
	}
	host.Description = req.Description

	s.db.Save(&host)
	c.JSON(http.StatusOK, host)
}

// DeleteHost 删除主机
func (s *Server) DeleteHost(c *gin.Context) {
	id := c.Param("id")

	result := s.db.Delete(&model.Host{}, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// TestHostConnection 测试主机连接
func (s *Server) TestHostConnection(c *gin.Context) {
	id := c.Param("id")

	var host model.Host
	if err := s.db.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	// 测试 SSH 连接
	client, err := ssh.Connect(&host, s.config.SSH.Timeout)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "连接失败: " + err.Error(),
		})
		return
	}
	defer client.Close()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "连接成功",
	})
}
