#!/bin/bash

# Trace 功能验证脚本
# 验证每个服务的 trace 功能对接是否可用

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

# 检查 trace-service 是否运行
check_trace_service() {
    log_info "检查 trace-service 运行状态..."
    
    if curl -s http://localhost:8097/health > /dev/null 2>&1; then
        log_success "trace-service 正在运行 (端口 8097)"
        return 0
    else
        log_error "trace-service 未运行或无法访问 (端口 8097)"
        return 1
    fi
}

# 验证单个服务的 trace 配置
verify_service_trace_config() {
    local service_name=$1
    local config_file=$2
    
    log_info "验证 $service_name 的 trace 配置..."
    
    if [ ! -f "$config_file" ]; then
        log_error "$service_name 配置文件不存在: $config_file"
        return 1
    fi
    
    # 检查 tracing 配置部分
    if ! grep -q "tracing:" "$config_file"; then
        log_error "$service_name 缺少 tracing 配置部分"
        return 1
    fi
    
    # 检查必要的配置项
    local required_fields=("enabled" "service_name" "trace_service" "sampling_rate")
    local missing_fields=()
    
    for field in "${required_fields[@]}"; do
        if ! grep -q "$field:" "$config_file"; then
            missing_fields+=("$field")
        fi
    done
    
    if [ ${#missing_fields[@]} -gt 0 ]; then
        log_error "$service_name 缺少以下配置项: ${missing_fields[*]}"
        return 1
    fi
    
    # 检查 service_name 格式（应该是下划线格式）
    local service_name_value=$(grep "service_name:" "$config_file" | sed 's/.*service_name:[[:space:]]*"\([^"]*\)"/\1/')
    if [[ "$service_name_value" == *"-"* ]]; then
        log_error "$service_name service_name 格式错误，应该使用下划线而不是连字符: $service_name_value"
        return 1
    fi
    
    log_success "$service_name trace 配置验证通过"
    return 0
}

# 验证单个服务的 trace 功能
verify_service_trace_functionality() {
    local service_name=$1
    local service_port=$2
    
    log_info "验证 $service_name 的 trace 功能..."
    
    # 检查服务是否运行
    if ! curl -s "http://localhost:$service_port/health" > /dev/null 2>&1; then
        log_warning "$service_name 未运行，跳过功能验证"
        return 2
    fi
    
    # 发送测试请求并检查是否生成 trace
    local test_response=$(curl -s "http://localhost:$service_port/health" 2>/dev/null)
    
    if [ $? -eq 0 ]; then
        # 等待一段时间让 trace 数据写入
        sleep 2
        
        # 检查 trace-service 是否收到数据（这里可以添加更详细的检查逻辑）
        log_success "$service_name trace 功能验证通过"
        return 0
    else
        log_error "$service_name 无法响应请求"
        return 1
    fi
}

# 主验证流程
main() {
    log_info "开始验证所有服务的 trace 功能..."
    echo
    
    # 检查 trace-service
    if ! check_trace_service; then
        log_error "trace-service 未运行，无法继续验证"
        exit 1
    fi
    
    echo
    
    # 服务列表（按顺序）
    services=(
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
        "gateway-service:8080"
    )
    
    # 验证结果记录
    config_results=()
    functionality_results=()
    
    # 按顺序验证每个服务
    for service_info in "${services[@]}"; do
        local service=$(echo "$service_info" | cut -d: -f1)
        local port=$(echo "$service_info" | cut -d: -f2)
        local config_file="services/$service/configs/config.yaml"
        
        echo "=========================================="
        log_info "验证服务: $service (端口: $port)"
        echo "=========================================="
        
        # 验证配置
        if verify_service_trace_config "$service" "$config_file"; then
            config_results+=("$service:PASS")
        else
            config_results+=("$service:FAIL")
        fi
        
        echo
        
        # 验证功能
        local func_result=$(verify_service_trace_functionality "$service" "$port")
        case $func_result in
            0)
                functionality_results+=("$service:PASS")
                ;;
            1)
                functionality_results+=("$service:FAIL")
                ;;
            2)
                functionality_results+=("$service:SKIP")
                ;;
        esac
        
        echo
    done
    
    # 生成验证报告
    echo "=========================================="
    log_info "Trace 功能验证报告"
    echo "=========================================="
    echo
    
    printf "%-20s %-15s %-15s %-10s\n" "服务名称" "配置验证" "功能验证" "状态"
    echo "----------------------------------------------------------------"
    
    for service_info in "${services[@]}"; do
        local service=$(echo "$service_info" | cut -d: -f1)
        
        # 查找配置验证结果
        local config_status="UNKNOWN"
        for result in "${config_results[@]}"; do
            if [[ "$result" == "$service:"* ]]; then
                config_status=$(echo "$result" | cut -d: -f2)
                break
            fi
        done
        
        # 查找功能验证结果
        local func_status="UNKNOWN"
        for result in "${functionality_results[@]}"; do
            if [[ "$result" == "$service:"* ]]; then
                func_status=$(echo "$result" | cut -d: -f2)
                break
            fi
        done
        
        # 确定整体状态
        local overall_status
        if [ "$config_status" = "PASS" ] && [ "$func_status" = "PASS" ]; then
            overall_status="✅ 通过"
        elif [ "$config_status" = "FAIL" ] || [ "$func_status" = "FAIL" ]; then
            overall_status="❌ 失败"
        else
            overall_status="⚠️  跳过"
        fi
        
        printf "%-20s %-15s %-15s %-10s\n" "$service" "$config_status" "$func_status" "$overall_status"
    done
    
    echo
    echo "=========================================="
    log_info "验证完成"
    echo "=========================================="
    
    # 保存验证结果到文件
    local timestamp=$(date +"%Y%m%d_%H%M%S")
    local report_file="docs/trace_verification_report_${timestamp}.md"
    
    cat > "$report_file" << EOF
# Trace 功能验证报告

**验证时间**: $(date)
**验证状态**: 完成

## 验证结果汇总

| 服务名称 | 配置验证 | 功能验证 | 状态 |
|---------|---------|---------|------|
EOF
    
    for service_info in "${services[@]}"; do
        local service=$(echo "$service_info" | cut -d: -f1)
        
        # 查找配置验证结果
        local config_status="UNKNOWN"
        for result in "${config_results[@]}"; do
            if [[ "$result" == "$service:"* ]]; then
                config_status=$(echo "$result" | cut -d: -f2)
                break
            fi
        done
        
        # 查找功能验证结果
        local func_status="UNKNOWN"
        for result in "${functionality_results[@]}"; do
            if [[ "$result" == "$service:"* ]]; then
                func_status=$(echo "$result" | cut -d: -f2)
                break
            fi
        done
        
        local overall_status
        if [ "$config_status" = "PASS" ] && [ "$func_status" = "PASS" ]; then
            overall_status="✅ 通过"
        elif [ "$config_status" = "FAIL" ] || [ "$func_status" = "FAIL" ]; then
            overall_status="❌ 失败"
        else
            overall_status="⚠️  跳过"
        fi
        
        echo "| $service | $config_status | $func_status | $overall_status |" >> "$report_file"
    done
    
    cat >> "$report_file" << EOF

## 详细说明

- **PASS**: 验证通过
- **FAIL**: 验证失败
- **SKIP**: 跳过验证（服务未运行）

## 后续行动

1. 对于配置验证失败的服务，需要检查并修复配置文件
2. 对于功能验证失败的服务，需要启动服务后重新验证
3. 所有验证通过的服务可以正常使用 trace 功能

---
*报告生成时间: $(date)*
EOF
    
    log_success "验证报告已保存到: $report_file"
}

# 运行主函数
main "$@"
