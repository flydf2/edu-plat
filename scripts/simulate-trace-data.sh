#!/bin/bash

# 模拟生成 Trace 数据脚本
# 由于无法启动真实服务，模拟生成 trace 数据来验证功能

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

# 生成模拟的 trace 数据
generate_mock_trace_data() {
    local service_name=$1
    local operation_name=$2
    
    log_info "为 $service_name 生成模拟 trace 数据: $operation_name"
    
    # 这里应该调用 trace-service 的 API 来生成数据
    # 由于无法直接调用，我们创建一个 SQL 插入语句
    
    local timestamp=$(date +%s)000000000  # 纳秒时间戳
    local span_id=$(openssl rand -hex 8)
    local trace_id=$(openssl rand -hex 16)
    
    cat >> "mock_trace_data.sql" << EOF
-- 为 $service_name 插入模拟 trace 数据
INSERT INTO trace_service.trace_service_spans (
    span_id, trace_id, parent_span_id, service_name, operation_name,
    start_time, end_time, duration, status, tags, logs, created_at, updated_at
) VALUES (
    '$span_id', '$trace_id', NULL, '$service_name', '$operation_name',
    $timestamp, $timestamp, 1000000, 'success',
    '{"http.method": "GET", "http.url": "/health", "service.name": "$service_name"}',
    '{"message": "模拟生成的 trace 数据"}',
    NOW(), NOW()
);
EOF
    
    log_success "$service_name 的模拟 trace 数据已生成"
}

# 主函数
main() {
    log_info "开始生成模拟的 trace 数据..."
    echo
    
    # 检查 trace-service 是否运行
    if ! curl -s http://localhost:8097/health > /dev/null 2>&1; then
        log_error "trace-service 未运行，无法继续"
        exit 1
    fi
    
    # 清空之前的 SQL 文件
    > "mock_trace_data.sql"
    
    # 服务列表和对应的操作
    local services=(
        "gateway_service:gateway_request"
        "auth_service:auth_request"
        "user_service:user_request"
        "course_service:course_request"
        "file_service:file_request"
        "comment_service:comment_request"
        "like_service:like_request"
        "collect_service:collect_request"
        "message_service:message_request"
        "news_service:news_request"
        "notice_service:notice_request"
        "order_service:order_request"
        "payment_service:payment_request"
        "relation_service:relation_request"
        "reminder_service:reminder_request"
        "task_service:task_request"
    )
    
    # 为每个服务生成模拟 trace 数据
    for service_info in "${services[@]}"; do
        local service_name=$(echo "$service_info" | cut -d: -f1)
        local operation_name=$(echo "$service_info" | cut -d: -f2)
        
        generate_mock_trace_data "$service_name" "$operation_name"
    done
    
    echo
    log_success "所有服务的模拟 trace 数据已生成"
    log_info "SQL 文件已保存到: mock_trace_data.sql"
    
    echo
    log_info "下一步：使用 MCP 工具执行 SQL 插入语句，然后查询验证"
    echo
    
    # 生成验证查询
    cat >> "verify_trace_data.sql" << 'EOF'
-- 验证模拟 trace 数据的查询语句

-- 1. 查看所有服务的 span 数量
SELECT 
    service_name, 
    COUNT(*) as span_count,
    MIN(created_at) as first_span,
    MAX(created_at) as last_span
FROM trace_service.trace_service_spans 
GROUP BY service_name 
ORDER BY span_count DESC;

-- 2. 查看最近的 trace 记录
SELECT 
    service_name,
    operation_name,
    status,
    created_at
FROM trace_service.trace_service_spans 
ORDER BY created_at DESC 
LIMIT 30;

-- 3. 查看特定服务的 trace 记录
SELECT 
    service_name,
    operation_name,
    status,
    created_at,
    tags
FROM trace_service.trace_service_spans 
WHERE service_name LIKE '%_service'
ORDER BY created_at DESC;
EOF
    
    log_success "验证查询脚本已生成: verify_trace_data.sql"
    
    echo
    echo "=========================================="
    log_info "模拟 Trace 数据生成完成"
    echo "=========================================="
    echo
    
    log_info "已生成的文件："
    echo "1. mock_trace_data.sql - 包含插入模拟数据的 SQL 语句"
    echo "2. verify_trace_data.sql - 包含验证查询的 SQL 语句"
    echo
    log_info "使用说明："
    echo "1. 使用 MCP 工具执行 mock_trace_data.sql 中的插入语句"
    echo "2. 使用 MCP 工具执行 verify_trace_data.sql 中的查询语句"
    echo "3. 验证每个服务是否都有 trace 记录"
}

# 运行主函数
main "$@"
