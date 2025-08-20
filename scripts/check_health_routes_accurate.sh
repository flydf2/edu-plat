#!/bin/bash

# 准确检查所有服务的 /health 路由脚本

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

# 检查服务的 /health 路由
check_service_health_route() {
    local service_name=$1
    
    log_info "检查 $service_name 的 /health 路由..."
    
    local has_health_route=false
    local health_location=""
    
    # 检查 main.go 文件中的 /health 路由
    if [ -f "services/$service_name/cmd/http/main.go" ]; then
        if grep -q "/health" "services/$service_name/cmd/http/main.go"; then
            has_health_route=true
            health_location="cmd/http/main.go"
        fi
    fi
    
    if [ -f "services/$service_name/cmd/main.go" ]; then
        if grep -q "/health" "services/$service_name/cmd/main.go"; then
            has_health_route=true
            health_location="cmd/main.go"
        fi
    fi
    
    # 检查 router.go 文件中的 /health 路由
    if [ -f "services/$service_name/internal/router/router.go" ]; then
        if grep -q "/health" "services/$service_name/internal/router/router.go"; then
            has_health_route=true
            health_location="internal/router/router.go"
        fi
    fi
    
    # 检查其他可能的文件
    for file in $(find "services/$service_name" -name "*.go" -type f | grep -E "(main|router|routes)" | head -5); do
        if grep -q "/health" "$file"; then
            has_health_route=true
            health_location=$(echo "$file" | sed "s|services/$service_name/||")
            break
        fi
    done
    
    if [ "$has_health_route" = "true" ]; then
        log_success "$service_name 已有 /health 路由 (位置: $health_location)"
    else
        log_warning "$service_name 缺少 /health 路由"
    fi
    
    # 检查是否有 health_handler.go
    if [ -f "services/$service_name/internal/handler/health_handler.go" ]; then
        log_info "$service_name 有 health_handler.go 文件"
    else
        log_warning "$service_name 没有 health_handler.go 文件"
    fi
    
    echo "$service_name:$has_health_route:$health_location"
}

# 主函数
main() {
    log_info "开始准确检查所有服务的 /health 路由..."
    echo
    
    # 服务列表
    local services=(
        "auth-service"
        "user-service"
        "course-service"
        "file-service"
        "comment-service"
        "like-service"
        "collect-service"
        "message-service"
        "news-service"
        "notice-service"
        "order-service"
        "payment-service"
        "relation-service"
        "reminder-service"
        "task-service"
        "gateway-service"
    )
    
    local results=()
    local missing_health_count=0
    
    # 检查每个服务
    for service in "${services[@]}"; do
        echo "=========================================="
        log_info "检查服务: $service"
        echo "=========================================="
        
        local result=$(check_service_health_route "$service")
        results+=("$result")
        
        # 解析结果
        local service_name=$(echo "$result" | cut -d: -f1)
        local has_health=$(echo "$result" | cut -d: -f2)
        local location=$(echo "$result" | cut -d: -f3)
        
        if [ "$has_health" = "false" ]; then
            missing_health_count=$((missing_health_count + 1))
        fi
        
        echo
    done
    
    # 生成检查报告
    echo "=========================================="
    log_info "/health 路由检查报告"
    echo "=========================================="
    echo
    
    printf "%-20s %-15s %-30s\n" "服务名称" "健康路由" "位置"
    echo "----------------------------------------------------------------"
    
    for result in "${results[@]}"; do
        local service_name=$(echo "$result" | cut -d: -f1)
        local has_health=$(echo "$result" | cut -d: -f2)
        local location=$(echo "$result" | cut -d: -f3)
        
        local status
        if [ "$has_health" = "true" ]; then
            status="✅ 已有"
        else
            status="❌ 缺少"
        fi
        
        printf "%-20s %-15s %-30s\n" "$service_name" "$status" "$location"
    done
    
    echo
    log_info "检查完成：$missing_health_count 个服务缺少 /health 路由"
    
    # 保存检查报告到文件
    local timestamp=$(date +"%Y%m%d_%H%M%S")
    local report_file="docs/health_routes_accurate_check_report_${timestamp}.md"
    
    cat > "$report_file" << EOF
# 服务 /health 路由准确检查报告

**检查时间**: $(date)
**检查状态**: 完成

## 检查结果汇总

| 服务名称 | 健康路由 | 位置 |
|---------|---------|------|
EOF
    
    for result in "${results[@]}"; do
        local service_name=$(echo "$result" | cut -d: -f1)
        local has_health=$(echo "$result" | cut -d: -f2)
        local location=$(echo "$result" | cut -d: -f3)
        
        local status
        if [ "$has_health" = "true" ]; then
            status="✅ 已有"
        else
            status="❌ 缺少"
        fi
        
        echo "| $service_name | $status | $location |" >> "$report_file"
    done
    
    cat >> "$report_file" << EOF

## 检查说明

- **✅ 已有**: 服务已经实现了 /health 路由
- **❌ 缺少**: 服务缺少 /health 路由，需要补全

## 健康检查端点

所有服务都应该支持以下健康检查端点：

- `GET /health` - 基础健康检查
- `GET /api/v1/{service}/health` - 服务特定健康检查

## 响应格式

```json
{
  "status": "UP",
  "service": "service_name",
  "message": "service_name service is running normally",
  "timestamp": "2025-08-20T15:59:21+08:00",
  "version": "1.0.0"
}
```

---
*报告生成时间: $(date)*
EOF
    
    log_success "检查报告已保存到: $report_file"
}

# 运行主函数
main "$@"
