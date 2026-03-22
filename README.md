# Bastion Hub - SSH 跳板机管理系统

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Vue Version](https://img.shields.io/badge/Vue-3.5+-4FC08D?style=flat&logo=vue.js)](https://vuejs.org/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

一个轻量级的 SSH 跳板机管理平台，支持 Web Terminal、多用户权限控制、操作审计。

## ✨ 功能特性

- 🔐 **用户认证** - JWT 登录鉴权，支持管理员/普通用户角色
- 🖥️ **主机管理** - SSH 主机 CRUD，支持密码 & 私钥认证
- 💻 **Web Terminal** - 基于 xterm.js 的浏览器内 SSH 终端
- 📋 **操作审计** - 记录用户登录、操作命令
- 🗂️ **分组管理** - 主机按项目/环境分组

## 🚀 快速开始

### 环境要求

- Ubuntu 22.04+（推荐）
- Go 1.24+
- Node.js 20+
- npm 10+

### 一键部署

```bash
# 1. 安装环境依赖
./install.sh

# 2. 启动服务
./start.sh

# 3. 查看状态
./status.sh

# 4. 停止服务
./stop.sh
```

### 手动启动

**后端：**
```bash
cd backend
go mod tidy
go run cmd/server/main.go
```

**前端：**
```bash
cd frontend
npm install
npm run dev
```

## 📁 项目结构

```
bastion-hub/
├── backend/                # Go 后端
│   ├── cmd/server/         # 入口文件
│   ├── internal/
│   │   ├── api/           # HTTP handlers
│   │   ├── model/          # 数据模型
│   │   ├── service/        # 业务逻辑
│   │   ├── ssh/            # SSH 代理核心
│   │   ├── middleware/     # 中间件（JWT等）
│   │   ├── config/         # 配置管理
│   │   └── database/       # 数据库连接
│   └── go.mod
├── frontend/               # Vue3 前端
│   ├── src/
│   │   ├── views/          # 页面组件
│   │   ├── components/     # 通用组件
│   │   ├── api/            # API 请求封装
│   │   ├── router/         # 路由配置
│   │   └── stores/         # Pinia 状态管理
│   └── package.json
├── scripts/                # 部署脚本
│   ├── install.sh
│   ├── start.sh
│   ├── stop.sh
│   └── status.sh
├── docs/                   # 文档
├── .github/workflows/      # CI/CD
├── README.md
├── LICENSE
└── docker-compose.yml
```

## 🔧 配置说明

### 后端配置

创建 `backend/config.yaml`：

```yaml
server:
  port: 8080
  mode: debug  # debug/release

database:
  type: sqlite  # sqlite/postgres
  path: ./data/bastion.db

jwt:
  secret: your-secret-key
  expire: 24h

ssh:
  timeout: 30s
```

### 前端配置

创建 `frontend/.env`：

```env
VITE_API_BASE_URL=http://localhost:8080/api
```

## 📖 API 文档

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/auth/login` | 用户登录 |
| POST | `/api/auth/logout` | 用户登出 |
| GET | `/api/hosts` | 获取主机列表 |
| POST | `/api/hosts` | 创建主机 |
| GET | `/api/hosts/:id` | 获取主机详情 |
| PUT | `/api/hosts/:id` | 更新主机 |
| DELETE | `/api/hosts/:id` | 删除主机 |
| GET | `/api/ws/ssh/:host_id` | WebSocket SSH 连接 |

## 🤝 贡献指南

欢迎提交 Issue 和 Pull Request！

1. Fork 本仓库
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'feat: add amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

## 📝 License

[MIT](LICENSE)

## 👤 作者

- GitHub: [@12yuan](https://github.com/12yuan)
