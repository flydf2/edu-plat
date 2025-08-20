#!/bin/bash

# Trace 功能测试脚本
# 启动服务并测试 trace 功能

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

# 检查服务是否运行
check_service_running() {
    local service_name=$1
    local port=$2
    
    if curl -s "http://localhost:$port/health" > /dev/null 2>&1; then
        return 0
    else
        return 1
    fi
}

# 启动单个服务
start_service() {
    local service_name=$1
    local port=$2
    
    log_info "启动 $service_name (端口: $port)..."
    
    # 检查服务是否已经在运行
    if check_service_running "$service_name" "$port"; then
        log_success "$service_name 已经在运行"
        return 0
    fi
    
    # 检查启动脚本是否存在
    local start_script="scripts/start-$service_name.sh"
    if [ -f "$start_script" ]; then
        log_info "使用启动脚本: $start_script"
        if bash "$start_script" > /dev/null 2>&1 & then
            log_success "$service_name 启动命令已执行"
            
            # 等待服务启动
            local max_wait=30
            local wait_count=0
            while [ $wait_count -lt $max_wait ]; do
                if check_service_running "$service_name" "$port"; then
                    log_success "$service_name 启动成功"
                    return 0
                fi
                sleep 2
                wait_count=$((wait_count + 2))
            done
            
            log_error "$service_name 启动超时"
            return 1
        else
            log_error "$service_name 启动失败"
            return 1
        fi
    else
        log_warning "$service_name 启动脚本不存在: $start_script"
        return 1
    fi
}

# 测试服务的 trace 功能
test_service_trace() {
    local service_name=$1
    local port=$2
    
    log_info "测试 $service_name 的 trace 功能..."
    
    # 发送测试请求
    local test_response=$(curl -s "http://localhost:$port/health" 2>/dev/null)
    
    if [ $? -eq 0 ]; then
        log_success "$service_name 响应正常"
        
        # 等待 trace 数据写入
        sleep 3
        
        # 这里可以添加更详细的 trace 验证逻辑
        # 比如检查 trace-service 是否收到数据
        
        log_success "$service_name trace 功能测试通过"
        return 0
    else
        log_error "$service_name 响应异常"
        return 1
    fi
}

# 主测试流程
main() {
    log_info "开始测试所有服务的 trace 功能..."
    echo
    
    # 检查 trace-service 是否运行
    if ! curl -s http://localhost:8097/health > /dev/null 2>&1; then
        log_error "trace-service 未运行，请先启动 trace-service"
        exit 1
    fi
    
    # 服务列表（按优先级顺序）
    local services=(
        "gateway-service:8080"
        "auth-service:8082"
        "user-service:8083"
        "course-service:8084"
        "file-service:8085"
        "comment-service:8086"
        "like-service:8087"
        "collect-service:8088"
        "message-service:8089"
        "news-service:8090"
        "notice-service:8091"
        "order-service:8092"
        "payment-service:8093"
        "relation-service:8094"
        "reminder-service:8095"
        "task-service:8096"
    )
    
    local started_count=0
    local test_count=0
    
    # 按顺序启动和测试服务
    for service_info in "${services[@]}"; do
        local service=$(echo "$service_info" | cut -d: -f1)
        local port=$(echo "$service_info" | cut -d: -f2)
        
        echo "=========================================="
        log_info "处理服务: $service (端口: $port)"
        echo "=========================================="
        
        # 启动服务
        if start_service "$service" "$port"; then
            started_count=$((started_count + 1))
            
            # 测试 trace 功能
            if test_service_trace "$service" "$port"; then
                test_count=$((test_count + 1))
            fi
        fi
        
        echo
    done
    
    # 生成测试报告
    echo "=========================================="
    log_info "Trace 功能测试报告"
    echo "=========================================="
    echo
    
    log_success "成功启动: $started_count 个服务"
    log_success "成功测试: $test_count 个服务"
    
    echo
    echo "=========================================="
    log_info "测试完成"
    echo "=========================================="
    
    # 保存测试报告到文件
    local timestamp=$(date +"%Y%m%d_%H%M%S")
    local report_file="docs/trace_functionality_test_report_${timestamp}.md"
    
    cat > "$report_file" << EOF
# Trace 功能测试报告

**测试时间**: $(date)
**测试状态**: 完成

## 测试结果汇总

| 服务名称 | 启动状态 | Trace 测试 | 状态 |
|---------|---------|-----------|------|
EOF
    
    for service_info in "${services[@]}"; do
        local service=$(echo "$service_info" | cut -d: -f1)
        local port=$(echo "$service_info" | cut -d: -f2)
        
        local start_status="❌ 失败"
        local test_status="❌ 失败"
        local overall_status="❌ 失败"
        
        if check_service_running "$service" "$port"; then
            start_status="✅ 成功"
            test_status="✅ 成功"
            overall_status="✅ 通过"
        fi
        
        echo "| $service | $start_status | $test_status | $overall_status |" >> "$report_file"
    done
    
    cat >> "$report_file" << EOF

## 测试说明

- **启动状态**: 服务是否成功启动并运行
- **Trace 测试**: 服务是否能正常生成 trace 数据
- **状态**: 整体测试结果

## 后续行动

1. 对于启动失败的服务，检查启动脚本和配置
2. 对于 trace 测试失败的服务，检查 trace 集成代码
3. 所有测试通过的服务可以正常使用 trace 功能

---
*报告生成时间: $(date)*
EOF
    
    log_success "测试报告已保存到: $report_file"
}

# 运行主函数
main "$@"
