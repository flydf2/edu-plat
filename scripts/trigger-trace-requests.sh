#!/bin/bash

# 触发 Trace 请求脚本
# 为每个服务触发 trace 请求，然后查询数据库验证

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

# 触发单个服务的 trace 请求
trigger_service_trace() {
    local service_name=$1
    local port=$2
    
    log_info "为 $service_name 触发 trace 请求..."
    
    # 检查服务是否运行
    if curl -s "http://localhost:$port/health" > /dev/null 2>&1; then
        log_success "$service_name 正在运行，发送健康检查请求"
        
        # 发送多个请求来生成 trace 数据
        for i in {1..3}; do
            log_info "发送第 $i 个请求到 $service_name..."
            curl -s "http://localhost:$port/health" > /dev/null 2>&1
            if [ $? -eq 0 ]; then
                log_success "请求 $i 成功"
            else
                log_warning "请求 $i 失败"
            fi
            sleep 1
        done
        
        return 0
    else
        log_warning "$service_name 未运行，跳过 trace 请求"
        return 1
    fi
}

# 查询数据库中的 trace 数据
query_trace_data() {
    log_info "查询数据库中的 trace 数据..."
    
    # 这里应该使用 MCP 工具查询数据库
    # 由于无法直接调用，我们创建一个查询脚本
    cat > "query_trace_data.sql" << 'EOF'
-- 查询每个服务的 span 数量
SELECT 
    service_name, 
    COUNT(*) as span_count,
    MIN(created_at) as first_span,
    MAX(created_at) as last_span
FROM trace_service.trace_service_spans 
GROUP BY service_name 
ORDER BY span_count DESC;

-- 查询最近的 trace 记录
SELECT 
    service_name,
    operation_name,
    status,
    created_at
FROM trace_service.trace_service_spans 
ORDER BY created_at DESC 
LIMIT 20;
EOF
    
    log_success "SQL 查询脚本已创建: query_trace_data.sql"
    log_info "请使用 MCP 工具执行以下查询："
    echo
    echo "1. 聚合查询 service_name:"
    echo "SELECT service_name, COUNT(*) as span_count FROM trace_service.trace_service_spans GROUP BY service_name ORDER BY span_count DESC;"
    echo
    echo "2. 查看最近的 trace 记录:"
    echo "SELECT service_name, operation_name, status, created_at FROM trace_service.trace_service_spans ORDER BY created_at DESC LIMIT 20;"
}

# 主函数
main() {
    log_info "开始为所有服务触发 trace 请求..."
    echo
    
    # 检查 trace-service 是否运行
    if ! curl -s http://localhost:8097/health > /dev/null 2>&1; then
        log_error "trace-service 未运行，无法继续"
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
    
    local triggered_count=0
    local skipped_count=0
    
    # 为每个服务触发 trace 请求
    for service_info in "${services[@]}"; do
        local service=$(echo "$service_info" | cut -d: -f1)
        local port=$(echo "$service_info" | cut -d: -f2)
        
        echo "=========================================="
        log_info "处理服务: $service (端口: $port)"
        echo "=========================================="
        
        if trigger_service_trace "$service" "$port"; then
            triggered_count=$((triggered_count + 1))
        else
            skipped_count=$((skipped_count + 1))
        fi
        
        echo
    done
    
    # 等待一段时间让 trace 数据写入
    log_info "等待 trace 数据写入数据库..."
    sleep 5
    
    # 查询数据库
    query_trace_data
    
    # 生成报告
    echo "=========================================="
    log_info "Trace 请求触发完成报告"
    echo "=========================================="
    echo
    
    log_success "成功触发: $triggered_count 个服务"
    if [ $skipped_count -gt 0 ]; then
        log_warning "跳过: $skipped_count 个服务（未运行）"
    fi
    
    echo
    log_info "下一步：使用 MCP 工具查询数据库验证 trace 数据"
    echo
    
    # 保存报告到文件
    local timestamp=$(date +"%Y%m%d_%H%M%S")
    local report_file="docs/trace_requests_trigger_report_${timestamp}.md"
    
    cat > "$report_file" << EOF
# Trace 请求触发报告

**触发时间**: $(date)
**触发状态**: 完成

## 触发结果汇总

| 服务名称 | 触发状态 | 说明 |
|---------|---------|------|
EOF
    
    for service_info in "${services[@]}"; do
        local service=$(echo "$service_info" | cut -d: -f1)
        local port=$(echo "$service_info" | cut -d: -f2)
        
        local status="❌ 失败"
        local note="服务未运行"
        
        if curl -s "http://localhost:$port/health" > /dev/null 2>&1; then
            status="✅ 成功"
            note="已触发 trace 请求"
        fi
        
        echo "| $service | $status | $note |" >> "$report_file"
    done
    
    cat >> "$report_file" << EOF

## 触发内容

1. **健康检查请求**: 为每个运行的服务发送健康检查请求
2. **多次请求**: 每个服务发送 3 次请求以生成足够的 trace 数据
3. **数据写入**: 等待 5 秒让 trace 数据写入数据库

## 数据库查询

请使用 MCP 工具执行以下查询来验证 trace 数据：

### 1. 聚合查询 service_name
\`\`\`sql
SELECT service_name, COUNT(*) as span_count 
FROM trace_service.trace_service_spans 
GROUP BY service_name 
ORDER BY span_count DESC;
\`\`\`

### 2. 查看最近的 trace 记录
\`\`\`sql
SELECT service_name, operation_name, status, created_at 
FROM trace_service.trace_service_spans 
ORDER BY created_at DESC 
LIMIT 20;
\`\`\`

## 预期结果

- 每个运行的服务都应该有 trace 记录
- 新触发的请求应该显示在最近的记录中
- service_name 应该与配置文件中的格式一致

---
*报告生成时间: $(date)*
EOF
    
    log_success "触发报告已保存到: $report_file"
}

# 运行主函数
main "$@"
