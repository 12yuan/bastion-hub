package api

import (
	"net/http"

	"github.com/12yuan/bastion-hub/backend/internal/model"
	"github.com/gin-gonic/gin"
)

// ListGroups 获取分组列表
func (s *Server) ListGroups(c *gin.Context) {
	var groups []model.Group
	s.db.Order("created_at DESC").Find(&groups)

	c.JSON(http.StatusOK, groups)
}

// CreateGroup 创建分组
func (s *Server) CreateGroup(c *gin.Context) {
	var group model.Group
	if err := c.ShouldBindJSON(&group); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if group.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "分组名称不能为空"})
		return
	}

	if err := s.db.Create(&group).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建分组失败"})
		return
	}

	c.JSON(http.StatusCreated, group)
}

// UpdateGroup 更新分组
func (s *Server) UpdateGroup(c *gin.Context) {
	id := c.Param("id")

	var group model.Group
	if err := s.db.First(&group, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "分组不存在"})
		return
	}

	var req model.Group
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if req.Name != "" {
		group.Name = req.Name
	}
	group.Description = req.Description

	s.db.Save(&group)
	c.JSON(http.StatusOK, group)
}

// DeleteGroup 删除分组
func (s *Server) DeleteGroup(c *gin.Context) {
	id := c.Param("id")

	// 检查分组下是否有主机
	var count int64
	s.db.Model(&model.Host{}).Where("group_id = ?", id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该分组下存在主机，无法删除"})
		return
	}

	result := s.db.Delete(&model.Group{}, id)
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "分组不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
