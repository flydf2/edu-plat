#!/bin/bash

# 家教平台服务启动脚本
echo "🚀 启动家教平台微服务..."

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SERVICES_DIR="$PROJECT_ROOT/services"

# 导入配置读取工具
SCRIPT_DIR="$(dirname "${BASH_SOURCE[0]}")"
source "$SCRIPT_DIR/config_reader.sh"

# 初始化动态配置
echo "📋 从 config.yaml 加载服务配置..."
if ! init_dynamic_config; then
    echo "⚠️  配置文件读取失败，使用默认配置"
    # 备用静态配置
    SERVICE_NAMES=("auth-service" "user-service" "course-service" "order-service" "payment-service" "gateway-service" "notice-service" "collect-service" "comment-service" "file-service" "like-service" "message-service" "relation-service" "reminder-service" "task-service" "news-service")
    SERVICE_PORTS=(8082 8083 8084 8085 8086 8080 8087 8088 8089 8090 8091 8092 8093 8094 8095 8096)
fi

SERVICE_NAMES=("auth-service" "user-service" "course-service" "order-service" "payment-service" "gateway-service" "notice-service" "collect-service" "comment-service" "file-service" "like-service" "message-service" "relation-service" "reminder-service" "task-service" "news-service" "trace-service")
SERVICE_PORTS=(8082 8083 8084 8085 8086 8080 8087 8088 8089 8090 8091 8092 8093 8094 8095 8096 8097 8098)


#打印所有服务端口
echo "📋 所有服务端口:"
for i in "${!SERVICE_NAMES[@]}"; do
    if [ "${SERVICE_NAMES[$i]}" = "$service_name" ]; then
        echo "${SERVICE_NAMES[$i]} : ${SERVICE_PORTS[$i]}"
        echo "-----"
    fi
done

# 获取服务端口函数（优先使用动态配置）
get_service_port() {
    local service_name=$1
    
    # 直接调用config_reader.sh获取端口（跳过动态函数检查）
    local port=$($SCRIPT_DIR/config_reader.sh port "$service_name" 2>/dev/null)
    
    if [ -n "$port" ] && [ "$port" != "0" ]; then
        echo "$port"
        return
    fi
    
    # 回退到数组查找
    for i in "${!SERVICE_NAMES[@]}"; do
        if [ "${SERVICE_NAMES[$i]}" = "$service_name" ]; then
            echo "${SERVICE_PORTS[$i]}"
            return
        fi
    done
    echo "0"
}

# 日志目录
LOG_DIR="$PROJECT_ROOT/logs"
mkdir -p "$LOG_DIR"

# 检查端口是否被占用
check_port() {
    local port=$1
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null ; then
        echo "⚠️  端口 $port 已被占用"
        return 1
    fi
    return 0
}

# 启动单个服务
start_service() {
    local service_name=$1
    local port=$2
    local service_dir="$SERVICES_DIR/$service_name"
    
    if [ ! -d "$service_dir" ]; then
        echo "❌ 服务目录不存在: $service_dir"
        return 1
    fi
    
    echo "🔧 启动 $service_name (端口: $port)..."
    
    # 检查端口
    if ! check_port $port; then
        echo "❌ $service_name 启动失败 - 端口 $port 被占用"
        return 1
    fi
    
    # 进入服务目录
    cd "$service_dir"
    
    # 检查配置文件
    if [ ! -f "configs/config.yaml" ]; then
        echo "❌ 配置文件不存在: $service_dir/configs/config.yaml"
        return 1
    fi
    
    # 启动服务
    if [ "$service_name" = "gateway-service" ]; then
        # 网关服务
        go run cmd/main.go > "$LOG_DIR/$service_name.log" 2>&1 &
    elif [ -f "cmd/http/main.go" ]; then
        # HTTP服务
        go run cmd/http/main.go > "$LOG_DIR/$service_name.log" 2>&1 &
    elif [ -f "cmd/main.go" ]; then
        # 主入口
        go run cmd/main.go > "$LOG_DIR/$service_name.log" 2>&1 &
    else
        echo "❌ 未找到 $service_name 的启动文件"
        return 1
    fi
    
    local pid=$!
    
    # 创建PID文件并添加错误检查
    if echo "$pid" > "$LOG_DIR/$service_name.pid"; then
        echo "📝 PID文件已创建: $LOG_DIR/$service_name.pid ($pid)"
    else
        echo "⚠️  无法创建PID文件: $LOG_DIR/$service_name.pid"
    fi
    
    # 等待服务启动
    echo "⏳ 等待服务启动..."
    sleep 3
    
    # 检查服务是否正常启动 - 检查PID和端口
    local port_occupied=0
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null; then
        port_occupied=1
    fi
    
    if ps -p $pid > /dev/null; then
        echo "✅ $service_name 启动成功 (PID: $pid, 端口: $port)"
        return 0
    elif [ $port_occupied -eq 1 ]; then
        # 即使原始PID不存在，但端口被占用，说明服务可能以不同的进程运行
        local actual_pid=$(lsof -t -i:$port)
        echo "$actual_pid" > "$LOG_DIR/$service_name.pid"
        echo "✅ $service_name 启动成功 (端口: $port, 实际PID: $actual_pid)"
        return 0
    else
        echo "❌ $service_name 启动失败"
        # 清理PID文件
        rm -f "$LOG_DIR/$service_name.pid" 2>/dev/null
        return 1
    fi
}

# 检查服务健康状态
check_health() {
    local service_name=$1
    local port=$2
    
    echo "🔍 检查 $service_name 健康状态..."
    
    # 尝试连接服务 - 尝试多种常见的健康检查端点路径
    local health_endpoints=("/health" "/api/v1/health" "/api/health")
    local success=0
    
    for endpoint in "${health_endpoints[@]}"; do
        if curl -s "http://localhost:$port$endpoint" > /dev/null 2>&1; then
            echo "✅ $service_name 健康检查通过 (端点: $endpoint)"
            success=1
            break
        fi
    done
    
    if [ $success -eq 1 ]; then
        return 0
    else
        echo "⚠️  $service_name 健康检查失败 (尝试了: ${health_endpoints[*]})"
        return 1
    fi
}

# 停止单个服务
stop_service() {
    local service_name=$1
    local port=$(get_service_port "$service_name")
    
    echo "🛑 停止 $service_name (端口: $port)..."
    
    local pid_file="$LOG_DIR/$service_name.pid"
    local pid
    
    # 尝试从PID文件获取PID
    if [ -f "$pid_file" ]; then
        pid=$(cat "$pid_file")
        if ps -p $pid > /dev/null; then
            echo "🛑 停止 $service_name (PID: $pid)"
            kill $pid
            rm -f "$pid_file"
            echo "✅ $service_name 已停止"
            return 0
        else
            echo "⚠️ $service_name 未运行 (PID文件存在但进程不存在)"
            rm -f "$pid_file"
        fi
    fi
    
    # 如果PID文件不存在或进程已结束，尝试通过端口查找进程
    if [ -n "$port" ] && [ "$port" != "0" ]; then
        pid=$(lsof -t -i:$port)
        if [ -n "$pid" ]; then
            echo "🛑 发现 $service_name 进程在端口 $port 上运行 (PID: $pid)"
            kill $pid
            echo "✅ $service_name 已停止"
            return 0
        fi
    fi
    
    echo "⚠️ $service_name 未运行"
    return 1
}

# 停止所有服务
stop_all_services() {
    echo "🛑 停止所有服务..."
    
    for service_name in "${SERVICE_NAMES[@]}"; do
        stop_service "$service_name"
    done
    
    echo "✅ 所有服务已停止"
}

# 显示服务状态
show_status() {
    echo "📊 服务状态:"
    printf "%-20s %-8s %-8s %s\n" "服务名称" "端口" "PID" "状态"
    printf "%-20s %-8s %-8s %s\n" "--------" "----" "---" "----"
    
    for service_name in "${SERVICE_NAMES[@]}"; do
        local port=$(get_service_port "$service_name")
        local pid_file="$LOG_DIR/$service_name.pid"
        
        if [ -f "$pid_file" ]; then
            local pid=$(cat "$pid_file")
            if ps -p $pid > /dev/null; then
                printf "%-20s %-8s %-8s %s\n" "$service_name" "$port" "$pid" "运行中"
            else
                printf "%-20s %-8s %-8s %s\n" "$service_name" "$port" "-" "已停止"
                rm -f "$pid_file"
            fi
        else
            printf "%-20s %-8s %-8s %s\n" "$service_name" "$port" "-" "未启动"
        fi
    done
}

# 启动所有服务
start_all_services() {
    echo "🚀 开始启动所有服务..."
    
    # 启动顺序：先启动基础服务，然后是业务服务，最后启动网关
    local start_order=("auth-service" "user-service" "file-service" "course-service" "order-service" "payment-service" "collect-service" "comment-service" "like-service" "message-service" "notice-service" "relation-service" "reminder-service" "task-service" "gateway-service")
    
    for service_name in "${start_order[@]}"; do
        local port=$(get_service_port "$service_name")
        start_service "$service_name" "$port"
        
        # 启动间隔
        sleep 2
    done
    
    echo ""
    echo "⏳ 等待所有服务完全启动..."
    sleep 10
    
    echo ""
    echo "🔍 检查服务健康状态..."
    for service_name in "${SERVICE_NAMES[@]}"; do
        if [ "$service_name" != "gateway-service" ]; then
            local port=$(get_service_port "$service_name")
            check_health "$service_name" "$port"
        fi
    done
    
    echo ""
    show_status
    
    echo ""
    echo "🎉 所有服务启动完成!"
    echo "🌐 网关地址: http://localhost:8080"
    echo "📋 查看日志: tail -f $LOG_DIR/*.log"
    echo "📊 查看状态: $0 status"
    echo "🛑 停止服务: $0 stop"
}

# 主函数
main() {
    case "${1:-start}" in
        "start")
            start_all_services
            ;;
        "stop")
            stop_all_services
            ;;
        "restart")
            stop_all_services
            sleep 5
            start_all_services
            ;;
        "status")
            show_status
            ;;
        "logs")
            if [ -n "$2" ]; then
                tail -f "$LOG_DIR/$2.log"
            else
                echo "📋 可用的日志文件:"
                ls -la "$LOG_DIR"/*.log 2>/dev/null || echo "暂无日志文件"
            fi
            ;;
        "start-service")
            if [ -n "$2" ]; then
                local service_name=$2
                local port=$(get_service_port "$service_name")
                if [ "$port" != "0" ]; then
                    start_service "$service_name" "$port"
                else
                    echo "❌ 无效的服务名称: $service_name"
                    echo "可用的服务: ${SERVICE_NAMES[*]}"
                    exit 1
                fi
            else
                echo "❌ 请指定服务名称"
                echo "用法: $0 start-service [service_name]"
                echo "可用的服务: ${SERVICE_NAMES[*]}"
                exit 1
            fi
            ;;
        "stop-service")
            if [ -n "$2" ]; then
                local service_name=$2
                local port=$(get_service_port "$service_name")
                if [ "$port" != "0" ]; then
                    stop_service "$service_name"
                else
                    echo "❌ 无效的服务名称: $service_name"
                    echo "可用的服务: ${SERVICE_NAMES[*]}"
                    exit 1
                fi
            else
                echo "❌ 请指定服务名称"
                echo "用法: $0 stop-service [service_name]"
                echo "可用的服务: ${SERVICE_NAMES[*]}"
                exit 1
            fi
            ;;
        *)
            echo "用法: $0 {start|stop|restart|status|logs [service_name]|start-service [service_name]|stop-service [service_name]}"
            echo ""
            echo "命令说明:"
            echo "  start             - 启动所有服务"
            echo "  stop              - 停止所有服务"
            echo "  restart           - 重启所有服务"
            echo "  status            - 显示服务状态"
            echo "  logs [service_name] - 查看日志 (可指定服务名)"
            echo "  start-service [service_name] - 启动单个服务"
            echo "  stop-service [service_name]  - 停止单个服务"
            echo "可用的服务: ${SERVICE_NAMES[*]}"
            exit 1
            ;;
    esac
}

# 捕获Ctrl+C信号
trap 'stop_all_services; exit 0' INT

# 执行主函数
main "$@"