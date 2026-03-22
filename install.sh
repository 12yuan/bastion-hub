#!/bin/bash

# Bastion Hub 环境安装脚本
# 支持 Ubuntu 22.04 及以上版本
# 注意：此脚本仅检查和安装系统依赖，Go 和 Node.js 需要预先安装

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查操作系统
check_os() {
    if [ -f /etc/os-release ]; then
        . /etc/os-release
        OS=$NAME
        VER=$VERSION_ID
    else
        log_error "无法检测操作系统"
        exit 1
    fi
    
    if [[ "$OS" != *"Ubuntu"* ]]; then
        log_warn "此脚本主要针对 Ubuntu 优化，其他系统可能需要调整"
    fi
    
    log_info "检测到系统: $OS $VER"
}

# 检查 Go 环境
check_go() {
    log_info "检查 Go 环境..."
    
    if command -v go &> /dev/null; then
        GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
        log_info "Go 已安装: $GO_VERSION"
        return 0
    else
        log_error "Go 未安装"
        log_info "请使用以下命令安装 Go 1.24+:"
        echo "  wget https://go.dev/dl/go1.24.0.linux-amd64.tar.gz"
        echo "  sudo tar -C /usr/local -xzf go1.24.0.linux-amd64.tar.gz"
        echo "  echo 'export PATH=\$PATH:/usr/local/go/bin' >> ~/.bashrc"
        echo "  source ~/.bashrc"
        return 1
    fi
}

# 检查 Node.js 环境
check_nodejs() {
    log_info "检查 Node.js 环境..."
    
    if command -v node &> /dev/null; then
        NODE_VERSION=$(node --version)
        log_info "Node.js 已安装: $NODE_VERSION"
        return 0
    else
        log_error "Node.js 未安装"
        log_info "请使用以下命令安装 Node.js 20+:"
        echo "  curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -"
        echo "  sudo apt-get install -y nodejs"
        return 1
    fi
}

# 安装系统依赖
install_dependencies() {
    log_info "安装系统依赖..."
    
    apt-get update
    apt-get install -y \
        git \
        curl \
        wget \
        build-essential \
        sqlite3 \
        libsqlite3-dev \
        ca-certificates \
        gnupg \
        lsb-release \
        net-tools
    
    log_info "系统依赖安装完成"
}

# 配置防火墙
configure_firewall() {
    log_info "配置防火墙..."
    
    if command -v ufw &> /dev/null; then
        ufw --force enable
        ufw allow 22/tcp
        ufw allow 8080/tcp
        ufw allow 3000/tcp
        ufw allow 80/tcp
        ufw allow 443/tcp
        log_info "防火墙配置完成"
    else
        log_warn "ufw 未安装，跳过防火墙配置"
    fi
}

# 创建目录结构
create_directories() {
    log_info "创建目录结构..."
    
    mkdir -p backend/data
    mkdir -p logs
    
    log_info "目录创建完成"
}

# 主函数
main() {
    log_info "========================================="
    log_info "Bastion Hub 环境安装脚本"
    log_info "========================================="
    
    check_os
    
    # 检查环境
    local env_ok=true
    
    if ! check_go; then
        env_ok=false
    fi
    
    if ! check_nodejs; then
        env_ok=false
    fi
    
    if [ "$env_ok" = false ]; then
        log_error "请先安装 Go 和 Node.js，然后重新运行此脚本"
        exit 1
    fi
    
    # 安装系统依赖
    install_dependencies
    configure_firewall
    create_directories
    
    log_info "========================================="
    log_info "环境检查完成！"
    log_info "========================================="
    log_info "请运行 ./start.sh 启动服务"
}

main "$@"
