#!/bin/bash

# 检查和补全所有服务的 /health 路由脚本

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
    
    local main_file=""
    local has_health_route=false
    
    # 查找 main.go 文件
    if [ -f "services/$service_name/cmd/http/main.go" ]; then
        main_file="services/$service_name/cmd/http/main.go"
    elif [ -f "services/$service_name/cmd/main.go" ]; then
        main_file="services/$service_name/cmd/main.go"
    else
        log_warning "$service_name 没有找到 main.go 文件"
        return 1
    fi
    
    # 检查是否已经有 /health 路由
    if grep -q "/health" "$main_file"; then
        log_success "$service_name 已有 /health 路由"
        has_health_route=true
    else
        log_warning "$service_name 缺少 /health 路由"
    fi
    
    # 检查是否有 health_handler.go
    if [ -f "services/$service_name/internal/handler/health_handler.go" ]; then
        log_info "$service_name 有 health_handler.go 文件"
    else
        log_warning "$service_name 没有 health_handler.go 文件"
    fi
    
    echo "$service_name:$has_health_route:$main_file"
}

# 为服务添加 /health 路由
add_health_route() {
    local service_name=$1
    local main_file=$2
    
    log_info "为 $service_name 添加 /health 路由..."
    
    # 备份原文件
    local backup_file="${main_file}.backup.$(date +%Y%m%d_%H%M%S)"
    cp "$main_file" "$backup_file"
    log_info "已备份原文件到: $backup_file"
    
    # 检查是否已经有 gin 导入
    if ! grep -q "net/http" "$main_file"; then
        log_error "$service_name main.go 文件格式不符合预期"
        return 1
    fi
    
    # 查找路由设置的位置
    local router_line=$(grep -n "router.*:=" "$main_file" | head -1 | cut -d: -f1)
    if [ -z "$router_line" ]; then
        log_error "$service_name 没有找到路由设置位置"
        return 1
    fi
    
    # 在路由设置后添加健康检查路由
    local insert_line=$((router_line + 5))
    
    # 创建临时文件
    local temp_file="${main_file}.tmp"
    
    # 复制前 insert_line 行
    head -n "$insert_line" "$main_file" > "$temp_file"
    
    # 添加健康检查路由
    cat >> "$temp_file" << 'EOF'

	// 健康检查端点
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
			"version":   "1.0.0",
			"service":   "'$service_name'",
		})
	})

EOF
    
    # 复制剩余行
    tail -n +$((insert_line + 1)) "$main_file" >> "$temp_file"
    
    # 替换原文件
    mv "$temp_file" "$main_file"
    
    log_success "$service_name /health 路由添加成功"
}

# 创建 health_handler.go 文件
create_health_handler() {
    local service_name=$1
    
    log_info "为 $service_name 创建 health_handler.go..."
    
    local handler_dir="services/$service_name/internal/handler"
    local handler_file="$handler_dir/health_handler.go"
    
    # 确保目录存在
    mkdir -p "$handler_dir"
    
    # 创建 health_handler.go 文件
    cat > "$handler_file" << EOF
package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// HealthHandler 健康检查处理器
type HealthHandler struct{}

// NewHealthHandler 创建健康检查处理器实例
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// RegisterRoutes 注册健康检查路由
func (h *HealthHandler) RegisterRoutes(router *gin.RouterGroup) {
	// 公开的健康检查端点
	router.GET("/health", h.HealthCheck)
	router.GET("/api/v1/${service_name//-/_}/health", h.HealthCheck)
}

// HealthCheck 健康检查处理函数
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "UP",
		"service":   "${service_name//-/_}",
		"message":   "${service_name//-/_} service is running normally",
		"timestamp": time.Now().Format(time.RFC3339),
		"version":   "1.0.0",
	})
}
EOF
    
    log_success "$service_name health_handler.go 创建成功"
}

# 主函数
main() {
    log_info "开始检查所有服务的 /health 路由..."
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
        local main_file=$(echo "$result" | cut -d: -f3)
        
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
    
    printf "%-20s %-15s %-15s\n" "服务名称" "健康路由" "状态"
    echo "------------------------------------------------"
    
    for result in "${results[@]}"; do
        local service_name=$(echo "$result" | cut -d: -f1)
        local has_health=$(echo "$result" | cut -d: -f2)
        local main_file=$(echo "$result" | cut -d: -f3)
        
        local status
        if [ "$has_health" = "true" ]; then
            status="✅ 已有"
        else
            status="❌ 缺少"
        fi
        
        printf "%-20s %-15s %-15s\n" "$service_name" "$status" "$main_file"
    done
    
    echo
    log_info "检查完成：$missing_health_count 个服务缺少 /health 路由"
    
    if [ $missing_health_count -gt 0 ]; then
        echo
        log_info "是否要为缺少 /health 路由的服务自动补全？(y/n)"
        read -r response
        
        if [ "$response" = "y" ] || [ "$response" = "Y" ]; then
            echo
            log_info "开始补全缺少的 /health 路由..."
            
            for result in "${results[@]}"; do
                local service_name=$(echo "$result" | cut -d: -f1)
                local has_health=$(echo "$result" | cut -d: -f2)
                local main_file=$(echo "$result" | cut -d: -f3)
                
                if [ "$has_health" = "false" ]; then
                    echo "=========================================="
                    log_info "补全服务: $service_name"
                    echo "=========================================="
                    
                    # 创建 health_handler.go
                    create_health_handler "$service_name"
                    
                    # 添加 /health 路由到 main.go
                    if [ -n "$main_file" ]; then
                        add_health_route "$service_name" "$main_file"
                    fi
                    
                    echo
                fi
            done
            
            log_success "所有缺少的 /health 路由已补全完成"
        fi
    fi
    
    # 保存检查报告到文件
    local timestamp=$(date +"%Y%m%d_%H%M%S")
    local report_file="docs/health_routes_check_report_${timestamp}.md"
    
    cat > "$report_file" << EOF
# 服务 /health 路由检查报告

**检查时间**: $(date)
**检查状态**: 完成

## 检查结果汇总

| 服务名称 | 健康路由 | 状态 | 文件路径 |
|---------|---------|------|----------|
EOF
    
    for result in "${results[@]}"; do
        local service_name=$(echo "$result" | cut -d: -f1)
        local has_health=$(echo "$result" | cut -d: -f2)
        local main_file=$(echo "$result" | cut -d: -f3)
        
        local status
        if [ "$has_health" = "true" ]; then
            status="✅ 已有"
        else
            status="❌ 缺少"
        fi
        
        echo "| $service_name | $status | $main_file |" >> "$report_file"
    done
    
    cat >> "$report_file" << EOF

## 检查说明

- **✅ 已有**: 服务已经实现了 /health 路由
- **❌ 缺少**: 服务缺少 /health 路由，需要补全

## 补全内容

对于缺少 /health 路由的服务，已自动补全：

1. **health_handler.go**: 创建健康检查处理器
2. **main.go**: 在路由设置中添加 /health 端点

## 健康检查端点

所有服务现在都支持以下健康检查端点：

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
