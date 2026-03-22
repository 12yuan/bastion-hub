#!/bin/bash

# Bastion Hub 状态检查脚本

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

# 检查进程状态
check_process() {
    local name=$1
    local pid_file="$PID_DIR/${name}.pid"
    local port=$2
    
    echo ""
    echo "========================================="
    echo " $name 服务状态"
    echo "========================================="
    
    # 检查 PID 文件
    if [ ! -f "$pid_file" ]; then
        echo -e "状态: ${RED}未运行${NC} (无 PID 文件)"
        return 1
    fi
    
    local pid=$(cat "$pid_file")
    
    # 检查进程是否存在
    if ! kill -0 "$pid" 2>/dev/null; then
        echo -e "状态: ${RED}已停止${NC} (进程不存在)"
        return 1
    fi
    
    # 获取进程信息
    local cpu=$(ps -p "$pid" -o %cpu --no-headers 2>/dev/null | tr -d ' ')
    local mem=$(ps -p "$pid" -o %mem --no-headers 2>/dev/null | tr -d ' ')
    local uptime=$(ps -p "$pid" -o etime --no-headers 2>/dev/null | tr -d ' ')
    
    echo -e "状态: ${GREEN}运行中${NC}"
    echo "PID: $pid"
    echo "CPU: ${cpu}%"
    echo "内存: ${mem}%"
    echo "运行时间: $uptime"
    
    # 检查端口
    if [ -n "$port" ]; then
        if netstat -tuln 2>/dev/null | grep -q ":$port "; then
            echo -e "端口 $port: ${GREEN}监听中${NC}"
        else
            echo -e "端口 $port: ${RED}未监听${NC}"
        fi
    fi
    
    # 健康检查
    if [ "$name" = "backend" ]; then
        if curl -s http://localhost:8080/health > /dev/null 2>&1; then
            echo -e "健康检查: ${GREEN}正常${NC}"
        else
            echo -e "健康检查: ${RED}异常${NC}"
        fi
    fi
    
    return 0
}

# 检查日志大小
check_logs() {
    echo ""
    echo "========================================="
    echo " 日志文件"
    echo "========================================="
    
    if [ -d "$LOG_DIR" ]; then
        for log in "$LOG_DIR"/*.log; do
            if [ -f "$log" ]; then
                local size=$(du -h "$log" | cut -f1)
                local name=$(basename "$log")
                echo "$name: $size"
            fi
        done
    else
        echo "日志目录不存在"
    fi
}

# 显示最近日志
show_recent_logs() {
    echo ""
    echo "========================================="
    echo " 最近日志 (后端)"
    echo "========================================="
    
    if [ -f "$LOG_DIR/backend.log" ]; then
        tail -n 10 "$LOG_DIR/backend.log"
    else
        echo "无日志文件"
    fi
}

# 系统资源
check_system() {
    echo ""
    echo "========================================="
    echo " 系统资源"
    echo "========================================="
    
    echo "CPU 使用率: $(top -bn1 | grep "Cpu(s)" | awk '{print $2}')%"
    echo "内存使用: $(free -m | awk 'NR==2{printf "%.1f%%", $3*100/$2}')"
    echo "磁盘使用: $(df -h / | awk 'NR==2{print $5}')"
}

# 主函数
main() {
    echo "========================================="
    echo " Bastion Hub 服务状态"
    echo "========================================="
    
    check_process "backend" 8080
    check_process "frontend" 3000
    check_logs
    check_system
    
    echo ""
    echo "========================================="
    echo " 检查完成"
    echo "========================================="
}

main "$@"
