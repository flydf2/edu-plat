#!/bin/bash

# 配置文件读取工具
# 用于从 gateway-service 的 config.yaml 文件中动态读取服务配置

# 获取项目根目录
get_project_root() {
    local script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
    echo "$(dirname "$script_dir")"
}

# 获取配置文件路径
get_config_file() {
    local project_root=$(get_project_root)
    echo "$project_root/services/gateway-service/configs/config.yaml"
}

# 检查配置文件是否存在
check_config_file() {
    local config_file=$(get_config_file)
    if [ ! -f "$config_file" ]; then
        echo "❌ 错误: 配置文件不存在: $config_file" >&2
        return 1
    fi
    return 0
}

# 从 config.yaml 解析所有服务名称
get_all_service_names() {
    local config_file=$(get_config_file)
    if ! check_config_file; then
        return 1
    fi
    
    # 解析服务名称（在 upstream.services 节点下）
    awk '
    /^upstream:/ { in_upstream = 1; next }
    /^[^ ]/ && in_upstream { in_upstream = 0 }
    in_upstream && /^  services:/ { in_services = 1; next }
    in_upstream && in_services && /^  [^ ]/ && !/^    / { in_services = 0 }
    in_upstream && in_services && /^    [a-zA-Z]/ {
        gsub(/:$/, ""); 
        gsub(/^    /, ""); 
        print $1
    }
    ' "$config_file"
}

# 从 config.yaml 解析指定服务的端口
get_service_port() {
    local service_name="$1"
    local config_file=$(get_config_file)
    
    if [ -z "$service_name" ]; then
        echo "❌ 错误: 请提供服务名称" >&2
        return 1
    fi
    
    if ! check_config_file; then
        return 1
    fi
    
    # 解析指定服务的端口号
    awk -v service="$service_name" '
    /^upstream:/ { in_upstream = 1; next }
    /^[^ ]/ && in_upstream { in_upstream = 0 }
    in_upstream && /^  services:/ { in_services = 1; next }
    in_upstream && in_services && /^  [^ ]/ && !/^    / { in_services = 0 }
    in_upstream && in_services && $0 ~ "^    " service ":" { 
        in_target_service = 1; next 
    }
    in_upstream && in_services && in_target_service && /^    [a-zA-Z]/ && !/^      / { 
        in_target_service = 0 
    }
    in_target_service && /url:/ {
        if (match($0, /localhost:[0-9]+/)) {
            url = substr($0, RSTART, RLENGTH)
            gsub(/.*localhost:/, "", url)
            print url
        }
        exit
    }
    ' "$config_file"
}

# 获取所有服务和端口的映射
get_all_services_with_ports() {
    local config_file=$(get_config_file)
    if ! check_config_file; then
        return 1
    fi
    
    # 解析所有服务和对应端口
    awk '
    /^upstream:/ { in_upstream = 1; next }
    /^[^ ]/ && in_upstream { in_upstream = 0 }
    in_upstream && /^  services:/ { in_services = 1; next }
    in_upstream && in_services && /^  [^ ]/ && !/^    / { in_services = 0 }
    in_upstream && in_services && /^    [a-zA-Z]/ {
        gsub(/:$/, ""); 
        gsub(/^    /, ""); 
        current_service = $1
        next
    }
    in_upstream && in_services && current_service && /url:/ {
        if (match($0, /localhost:[0-9]+/)) {
            url = substr($0, RSTART, RLENGTH)
            gsub(/.*localhost:/, "", url)
            print current_service ":" url
        }
        current_service = ""
    }
    ' "$config_file"
}

# 生成服务名称数组（用于shell脚本）
generate_service_names_array() {
    local services=($(get_all_service_names))
    if [ ${#services[@]} -eq 0 ]; then
        echo "❌ 错误: 未找到服务配置" >&2
        return 1
    fi
    
    echo "SERVICE_NAMES=(\"${services[*]}\")"
}

# 生成服务端口数组（用于shell脚本）
generate_service_ports_array() {
    local service_port_map=$(get_all_services_with_ports)
    local services=($(get_all_service_names))
    local ports=()
    
    for service in "${services[@]}"; do
        local port=$(echo "$service_port_map" | grep "^$service:" | cut -d: -f2)
        if [ -n "$port" ]; then
            ports+=("$port")
        else
            echo "⚠️ 警告: 服务 $service 未找到端口配置，使用默认端口 0" >&2
            ports+=("0")
        fi
    done
    
    if [ ${#ports[@]} -eq 0 ]; then
        echo "❌ 错误: 未找到端口配置" >&2
        return 1
    fi
    
    echo "SERVICE_PORTS=(${ports[*]})"
}

# 检查服务是否存在
service_exists() {
    local service_name="$1"
    local services=($(get_all_service_names))
    
    for service in "${services[@]}"; do
        if [ "$service" = "$service_name" ]; then
            return 0
        fi
    done
    return 1
}

# 显示所有服务配置
show_services_config() {
    echo "📋 服务配置列表 (从 config.yaml 读取):"
    printf "%-20s %-8s\n" "服务名称" "端口"
    printf "%-20s %-8s\n" "--------" "----"
    
    local service_port_map=$(get_all_services_with_ports)
    echo "$service_port_map" | while IFS=: read -r service port; do
        printf "%-20s %-8s\n" "$service" "$port"
    done
}

# 验证配置文件
validate_config() {
    echo "🔍 验证配置文件..."
    
    if ! check_config_file; then
        return 1
    fi
    
    local config_file=$(get_config_file)
    echo "✅ 配置文件路径: $config_file"
    
    local services=($(get_all_service_names))
    echo "✅ 找到 ${#services[@]} 个服务配置"
    
    local invalid_count=0
    for service in "${services[@]}"; do
        local port=$(get_service_port "$service")
        if [ -z "$port" ] || [ "$port" = "0" ]; then
            echo "❌ 服务 $service 端口配置无效"
            ((invalid_count++))
        fi
    done
    
    if [ $invalid_count -eq 0 ]; then
        echo "✅ 所有服务配置验证通过"
        return 0
    else
        echo "❌ 发现 $invalid_count 个服务配置错误"
        return 1
    fi
}

# 获取服务端口（动态版本）
get_service_port_dynamic() {
    local service_name="$1"
    get_service_port "$service_name"
}

# 获取所有服务名称（动态版本）
get_all_service_names_dynamic() {
    get_all_service_names
}

# 初始化动态配置数组
init_dynamic_config() {
    if ! validate_config > /dev/null 2>&1; then
        echo "❌ 配置文件验证失败，使用静态配置" >&2
        return 1
    fi
    
    # 动态生成配置数组
    eval "$(generate_service_names_array)"
    eval "$(generate_service_ports_array)"
    
    echo "✅ 已从 config.yaml 加载 ${#SERVICE_NAMES[@]} 个服务配置" >&2
    return 0
}

# 导出函数供其他脚本使用
export_functions() {
    cat << 'EOF'
# 从 config.yaml 动态读取服务配置的函数
source "$(dirname "${BASH_SOURCE[0]}")/config_reader.sh"

# 获取服务端口（动态版本）
get_service_port_dynamic() {
    local service_name="$1"
    get_service_port "$service_name"
}

# 获取所有服务名称（动态版本）
get_all_service_names_dynamic() {
    get_all_service_names
}

# 初始化动态配置数组
init_dynamic_config() {
    if ! validate_config > /dev/null 2>&1; then
        echo "❌ 配置文件验证失败，使用静态配置" >&2
        return 1
    fi
    
    # 动态生成配置数组
    eval "$(generate_service_names_array)"
    eval "$(generate_service_ports_array)"
    
    echo "✅ 已从 config.yaml 加载 ${#SERVICE_NAMES[@]} 个服务配置" >&2
    return 0
}
EOF
}

# 主函数
main() {
    case "${1:-help}" in
        "list"|"show")
            show_services_config
            ;;
        "port")
            if [ -n "$2" ]; then
                local port=$(get_service_port "$2")
                if [ -n "$port" ]; then
                    echo "$port"
                else
                    echo "❌ 服务 $2 未找到" >&2
                    exit 1
                fi
            else
                echo "❌ 请提供服务名称" >&2
                echo "用法: $0 port <service_name>" >&2
                exit 1
            fi
            ;;
        "names")
            get_all_service_names
            ;;
        "validate")
            validate_config
            ;;
        "export")
            export_functions
            ;;
        "generate-arrays")
            echo "# 自动生成的服务配置数组 ($(date))"
            generate_service_names_array
            generate_service_ports_array
            ;;
        "help"|*)
            echo "配置文件读取工具 - 从 gateway-service config.yaml 动态读取服务配置"
            echo ""
            echo "用法: $0 <command> [arguments]"
            echo ""
            echo "命令说明:"
            echo "  list, show           - 显示所有服务配置"
            echo "  port <service_name>  - 获取指定服务的端口"
            echo "  names               - 获取所有服务名称"
            echo "  validate            - 验证配置文件"
            echo "  generate-arrays     - 生成shell数组格式的配置"
            echo "  export              - 输出可导入的函数定义"
            echo "  help                - 显示此帮助信息"
            echo ""
            echo "示例:"
            echo "  $0 list                    # 显示所有服务和端口"
            echo "  $0 port auth-service       # 获取认证服务端口"
            echo "  $0 validate               # 验证配置文件"
            ;;
    esac
}

# 如果脚本被直接执行，运行主函数
if [ "${BASH_SOURCE[0]}" = "${0}" ]; then
    main "$@"
fi
