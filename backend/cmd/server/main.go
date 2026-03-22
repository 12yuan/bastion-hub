package main

import (
	"log"

	"github.com/12yuan/bastion-hub/backend/internal/api"
	"github.com/12yuan/bastion-hub/backend/internal/config"
	"github.com/12yuan/bastion-hub/backend/internal/database"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化数据库
	db, err := database.Init(cfg.Database)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	// 启动服务器
	server := api.NewServer(cfg, db)
	log.Printf("服务器启动在 :%s", cfg.Server.Port)
	if err := server.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}
