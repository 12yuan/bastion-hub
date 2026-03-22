package database

import (
	"fmt"

	"github.com/12yuan/bastion-hub/backend/internal/config"
	"github.com/12yuan/bastion-hub/backend/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Init 初始化数据库连接
func Init(cfg config.DatabaseConfig) (*gorm.DB, error) {
	var db *gorm.DB
	var err error

	gormConfig := &gorm.Config{}
	if cfg.Type == "" {
		cfg.Type = "sqlite"
	}

	switch cfg.Type {
	case "sqlite":
		// 确保 data 目录存在
		dbPath := cfg.Path
		if dbPath == "" {
			dbPath = "./data/bastion.db"
		}
		db, err = gorm.Open(sqlite.Open(dbPath), gormConfig)
	case "postgres":
		dsn := fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName,
		)
		db, err = gorm.Open(postgres.Open(dsn), gormConfig)
	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s", cfg.Type)
	}

	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	// 开发环境开启日志
	db.Logger = db.Logger.LogMode(logger.Info)

	// 自动迁移
	if err := autoMigrate(db); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	return db, nil
}

// autoMigrate 自动迁移数据库表结构
func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Host{},
		&model.Group{},
		&model.Session{},
		&model.AuditLog{},
	)
}
