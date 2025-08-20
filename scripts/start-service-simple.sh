#!/bin/bash

# 简化版服务启动脚本
# 用于测试 trace 功能

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 启动单个服务
start_service() {
    local service_name=$1
    local port=$2
    
    log_info "启动 $service_name (端口: $port)..."
    
    # 检查服务是否已经在运行
    if curl -s "http://localhost:$port/health" > /dev/null 2>&1; then
        log_success "$service_name 已经在运行"
        return 0
    fi
    
    # 检查二进制文件是否存在
    local http_bin="bin/$service_name-http"
    local grpc_bin="bin/$service_name-grpc"
    
    if [ -f "$http_bin" ]; then
        log_info "启动 HTTP 服务: $http_bin"
        
        # 设置环境变量
        export CONFIG_FILE="configs/$service_name/config.yaml"
        export LOG_LEVEL="info"
        
        # 启动服务
        nohup "$http_bin" > "logs/$service_name.log" 2>&1 &
        local pid=$!
        
        log_info "$service_name 启动命令已执行 (PID: $pid)"
        
        # 等待服务启动
        local max_wait=30
        local wait_count=0
        while [ $wait_count -lt $max_wait ]; do
            if curl -s "http://localhost:$port/health" > /dev/null 2>&1; then
                log_success "$service_name 启动成功"
                return 0
            fi
            sleep 2
            wait_count=$((wait_count + 2))
        done
        
        log_error "$service_name 启动超时"
        return 1
        
    elif [ -f "$grpc_bin" ]; then
        log_info "启动 gRPC 服务: $grpc_bin"
        
        # 设置环境变量
        export CONFIG_FILE="configs/$service_name/config.yaml"
        export LOG_LEVEL="info"
        
        # 启动服务
        nohup "$grpc_bin" > "logs/$service_name.log" 2>&1 &
        local pid=$!
        
        log_info "$service_name 启动命令已执行 (PID: $pid)"
        
        # 等待服务启动
        local max_wait=30
        local wait_count=0
        while [ $wait_count -lt $max_wait ]; do
            if curl -s "http://localhost:$port/health" > /dev/null 2>&1; then
                log_success "$service_name 启动成功"
                return 0
            fi
            sleep 2
            wait_count=$((wait_count + 2))
        done
        
        log_error "$service_name 启动超时"
        return 1
        
    else
        log_error "$service_name 二进制文件不存在"
        return 1
    fi
}

# 主函数
main() {
    if [ $# -lt 2 ]; then
        echo "用法: $0 <服务名称> <端口>"
        echo "示例: $0 gateway-service 8080"
        exit 1
    fi
    
    local service_name=$1
    local port=$2
    
    log_info "开始启动服务: $service_name (端口: $port)"
    
    if start_service "$service_name" "$port"; then
        log_success "$service_name 启动完成"
    else
        log_error "$service_name 启动失败"
        exit 1
    fi
}

# 运行主函数
main "$@"
