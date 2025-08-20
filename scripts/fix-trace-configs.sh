#!/bin/bash

# Trace 配置修复脚本
# 修复所有服务的 trace 配置问题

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

# 修复单个服务的配置
fix_service_config() {
    local service_name=$1
    local config_file=$2
    
    log_info "修复 $service_name 的 trace 配置..."
    
    if [ ! -f "$config_file" ]; then
        log_error "$service_name 配置文件不存在: $config_file"
        return 1
    fi
    
    # 备份原配置文件
    local backup_file="${config_file}.backup.$(date +%Y%m%d_%H%M%S)"
    cp "$config_file" "$backup_file"
    log_info "已备份原配置文件到: $backup_file"
    
    # 修复 service_name 格式（从连字符改为下划线）
    local corrected_service_name=$(echo "$service_name" | sed 's/-/_/g')
    
    # 使用 sed 替换 service_name 值
    sed -i.bak "s/service_name:[[:space:]]*\"[^\"]*\"/service_name: \"$corrected_service_name\"/" "$config_file"
    
    # 检查修复结果
    if grep -q "service_name:[[:space:]]*\"$corrected_service_name\"" "$config_file"; then
        log_success "$service_name service_name 已修复为: $corrected_service_name"
        return 0
    else
        log_error "$service_name service_name 修复失败"
        return 1
    fi
}

# 主修复流程
main() {
    log_info "开始修复所有服务的 trace 配置..."
    echo
    
    # 需要修复的服务列表
    local services_to_fix=(
        "user-service"
        "course-service"
        "file-service"
        "message-service"
        "reminder-service"
        "task-service"
        "gateway-service"
    )
    
    local success_count=0
    local fail_count=0
    
    # 修复每个服务
    for service in "${services_to_fix[@]}"; do
        local config_file="services/$service/configs/config.yaml"
        
        echo "=========================================="
        log_info "修复服务: $service"
        echo "=========================================="
        
        if fix_service_config "$service" "$config_file"; then
            success_count=$((success_count + 1))
        else
            fail_count=$((fail_count + 1))
        fi
        
        echo
    done
    
    # 生成修复报告
    echo "=========================================="
    log_info "修复完成报告"
    echo "=========================================="
    echo
    
    log_success "成功修复: $success_count 个服务"
    if [ $fail_count -gt 0 ]; then
        log_error "修复失败: $fail_count 个服务"
    fi
    
    echo
    echo "=========================================="
    log_info "修复完成"
    echo "=========================================="
    
    # 保存修复报告到文件
    local timestamp=$(date +"%Y%m%d_%H%M%S")
    local report_file="docs/trace_config_fix_report_${timestamp}.md"
    
    cat > "$report_file" << EOF
# Trace 配置修复报告

**修复时间**: $(date)
**修复状态**: 完成

## 修复结果汇总

| 服务名称 | 修复状态 | 说明 |
|---------|---------|------|
EOF
    
    for service in "${services_to_fix[@]}"; do
        local config_file="services/$service/configs/config.yaml"
        local status="UNKNOWN"
        local note=""
        
        if [ -f "$config_file" ]; then
            local corrected_service_name=$(echo "$service" | sed 's/-/_/g')
            if grep -q "service_name:[[:space:]]*\"$corrected_service_name\"" "$config_file"; then
                status="✅ 成功"
                note="service_name 已修复为 $corrected_service_name"
            else
                status="❌ 失败"
                note="修复未完成"
            fi
        else
            status="❌ 失败"
            note="配置文件不存在"
        fi
        
        echo "| $service | $status | $note |" >> "$report_file"
    done
    
    cat >> "$report_file" << EOF

## 修复内容

1. **service_name 格式修复**: 将所有服务的 service_name 从连字符格式（如 "user-service"）改为下划线格式（如 "user_service"）
2. **配置文件备份**: 修复前自动备份原配置文件

## 后续行动

1. 运行验证脚本确认所有配置问题已解决
2. 启动相关服务测试 trace 功能
3. 如有其他问题，根据具体错误信息进行修复

---
*报告生成时间: $(date)*
EOF
    
    log_success "修复报告已保存到: $report_file"
}

# 运行主函数
main "$@"
