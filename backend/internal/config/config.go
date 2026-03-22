package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	JWT      JWTConfig      `yaml:"jwt"`
	SSH      SSHConfig      `yaml:"ssh"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port string `yaml:"port"`
	Mode string `yaml:"mode"` // debug/release
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type     string `yaml:"type"`     // sqlite/postgres
	Path     string `yaml:"path"`     // sqlite 文件路径
	Host     string `yaml:"host"`     // postgres host
	Port     int    `yaml:"port"`     // postgres port
	User     string `yaml:"user"`     // postgres user
	Password string `yaml:"password"` // postgres password
	DBName   string `yaml:"dbname"`   // postgres database name
}

// JWTConfig JWT 配置
type JWTConfig struct {
	Secret string        `yaml:"secret"`
	Expire time.Duration `yaml:"expire"`
}

// SSHConfig SSH 连接配置
type SSHConfig struct {
	Timeout time.Duration `yaml:"timeout"`
}

// Load 加载配置文件
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port: "8080",
			Mode: "debug",
		},
		Database: DatabaseConfig{
			Type: "sqlite",
			Path: "./data/bastion.db",
		},
		JWT: JWTConfig{
			Secret: "bastion-hub-secret-key-change-in-production",
			Expire: 24 * time.Hour,
		},
		SSH: SSHConfig{
			Timeout: 30 * time.Second,
		},
	}

	// 尝试读取配置文件
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		// 配置文件不存在，使用默认值
		return cfg, nil
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
