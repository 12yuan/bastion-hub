#!/bin/bash

# Bastion Hub 启动脚本

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PID_DIR="$SCRIPT_DIR/.pids"
LOG_DIR="$SCRIPT_DIR/logs"

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 创建必要目录
mkdir -p "$PID_DIR" "$LOG_DIR"

# 检查环境
check_environment() {
    log_info "检查环境..."
    
    # 检查 Go
    if ! command -v go &> /dev/null; then
        log_error "Go 未安装，请先运行 ./install.sh"
        exit 1
    fi
    
    # 检查 Node.js
    if ! command -v node &> /dev/null; then
        log_error "Node.js 未安装，请先运行 ./install.sh"
        exit 1
    fi
    
    log_info "环境检查通过"
}

# 启动后端
start_backend() {
    log_info "启动后端服务..."
    
    cd "$SCRIPT_DIR/backend"
    
    # 安装依赖
    if [ ! -f "go.sum" ]; then
        log_info "安装 Go 依赖..."
        go mod tidy
    fi
    
    # 编译
    if [ ! -f "bastion-hub" ] || [ "main.go" -nt "bastion-hub" ]; then
        log_info "编译后端..."
        go build -o bastion-hub ./cmd/server
    fi
    
    # 启动后台运行
    nohup ./bastion-hub > "$LOG_DIR/backend.log" 2>&1 &
    echo $! > "$PID_DIR/backend.pid"
    
    log_info "后端服务已启动 (PID: $(cat $PID_DIR/backend.pid))"
}

# 启动前端
start_frontend() {
    log_info "启动前端服务..."
    
    cd "$SCRIPT_DIR/frontend"
    
    # 安装依赖
    if [ ! -d "node_modules" ]; then
        log_info "安装前端依赖..."
        npm install
    fi
    
    # 构建
    log_info "构建前端..."
    npm run build
    
    # 使用 serve 或静态服务器
    # 如果安装了 serve
    if command -v serve &> /dev/null; then
        nohup serve -s dist -l 3000 > "$LOG_DIR/frontend.log" 2>&1 &
    else
        # 使用 node 静态服务器
        npm install -g serve 2>/dev/null || true
        nohup npx serve -s dist -l 3000 > "$LOG_DIR/frontend.log" 2>&1 &
    fi
    echo $! > "$PID_DIR/frontend.pid"
    
    log_info "前端服务已启动 (PID: $(cat $PID_DIR/frontend.pid))"
}

# 等待服务启动
wait_for_services() {
    log_info "等待服务启动..."
    
    # 等待后端
    for i in {1..30}; do
        if curl -s http://localhost:8080/health > /dev/null 2>&1; then
            log_info "后端服务就绪"
            break
        fi
        sleep 1
    done
    
    # 等待前端
    for i in {1..30}; do
        if curl -s http://localhost:3000 > /dev/null 2>&1; then
            log_info "前端服务就绪"
            break
        fi
        sleep 1
    done
}

# 显示启动信息
show_info() {
    echo ""
    log_info "========================================="
    log_info "Bastion Hub 启动完成！"
    log_info "========================================="
    echo ""
    echo -e "前端地址: ${GREEN}http://localhost:3000${NC}"
    echo -e "后端地址: ${GREEN}http://localhost:8080${NC}"
    echo ""
    echo "日志目录: $LOG_DIR"
    echo ""
    echo "命令:"
    echo "  ./status.sh  - 查看服务状态"
    echo "  ./stop.sh    - 停止服务"
    echo ""
}

# 主函数
main() {
    log_info "========================================="
    log_info "Bastion Hub 启动脚本"
    log_info "========================================="
    
    check_environment
    start_backend
    start_frontend
    wait_for_services
    show_info
}

main "$@"
