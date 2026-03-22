#!/bin/bash

# Bastion Hub 停止脚本

set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PID_DIR="$SCRIPT_DIR/.pids"

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 停止服务
stop_service() {
    local name=$1
    local pid_file="$PID_DIR/${name}.pid"
    
    if [ -f "$pid_file" ]; then
        local pid=$(cat "$pid_file")
        
        if kill -0 "$pid" 2>/dev/null; then
            log_info "停止 $name 服务 (PID: $pid)..."
            kill "$pid"
            
            # 等待进程结束
            for i in {1..10}; do
                if ! kill -0 "$pid" 2>/dev/null; then
                    break
                fi
                sleep 1
            done
            
            # 强制杀死
            if kill -0 "$pid" 2>/dev/null; then
                log_warn "强制停止 $name..."
                kill -9 "$pid"
            fi
            
            log_info "$name 已停止"
        else
            log_warn "$name 进程不存在 (PID: $pid)"
        fi
        
        rm -f "$pid_file"
    else
        log_warn "$name PID 文件不存在"
    fi
}

# 清理残留进程
cleanup() {
    log_info "清理残留进程..."
    
    # 查找并杀死可能的残留进程
    pkill -f "bastion-hub" 2>/dev/null || true
    pkill -f "serve.*3000" 2>/dev/null || true
    pkill -f "vite" 2>/dev/null || true
    
    log_info "清理完成"
}

# 主函数
main() {
    log_info "========================================="
    log_info "Bastion Hub 停止脚本"
    log_info "========================================="
    
    stop_service "backend"
    stop_service "frontend"
    cleanup
    
    log_info "========================================="
    log_info "所有服务已停止"
    log_info "========================================="
}

main "$@"
