package api

import (
	"net/http"

	"github.com/12yuan/bastion-hub/backend/internal/config"
	"github.com/12yuan/bastion-hub/backend/internal/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Server API 服务器
type Server struct {
	config *config.Config
	db     *gorm.DB
	router *gin.Engine
}

// NewServer 创建新的服务器实例
func NewServer(cfg *config.Config, db *gorm.DB) *Server {
	s := &Server{
		config: cfg,
		db:     db,
		router: gin.Default(),
	}

	s.setupRoutes()
	return s
}

// setupRoutes 设置路由
func (s *Server) setupRoutes() {
	// CORS 配置
	s.router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 健康检查
	s.router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API 路由组
	api := s.router.Group("/api")
	{
		// 认证路由（无需认证）
		auth := api.Group("/auth")
		{
			auth.POST("/login", s.Login)
			auth.POST("/register", s.Register)
		}

		// 需要认证的路由
		protected := api.Group("")
		protected.Use(middleware.AuthRequired(s.config))
		{
			// 用户路由
			protected.GET("/user/info", s.GetUserInfo)
			protected.PUT("/user/password", s.ChangePassword)

			// 主机路由
			protected.GET("/hosts", s.ListHosts)
			protected.GET("/hosts/:id", s.GetHost)
			protected.POST("/hosts", s.CreateHost)
			protected.PUT("/hosts/:id", s.UpdateHost)
			protected.DELETE("/hosts/:id", s.DeleteHost)
			protected.POST("/hosts/:id/test", s.TestHostConnection)

			// 分组路由
			protected.GET("/groups", s.ListGroups)
			protected.POST("/groups", s.CreateGroup)
			protected.PUT("/groups/:id", s.UpdateGroup)
			protected.DELETE("/groups/:id", s.DeleteGroup)

			// 会话路由
			protected.GET("/sessions", s.ListSessions)

			// 审计日志路由
			protected.GET("/audit-logs", s.ListAuditLogs)
		}

		// 管理员路由
		admin := api.Group("/admin")
		admin.Use(middleware.AuthRequired(s.config))
		admin.Use(middleware.AdminRequired())
		{
			admin.GET("/users", s.ListUsers)
			admin.PUT("/users/:id", s.UpdateUser)
			admin.DELETE("/users/:id", s.DeleteUser)
		}
	}

	// WebSocket 路由
	s.router.GET("/api/ws/ssh/:host_id", middleware.AuthRequired(s.config), s.SSHWebSocket)
}

// Run 启动服务器
func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}
