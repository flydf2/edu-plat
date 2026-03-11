#!/bin/bash
set -e

# 定义服务列表
services=("aiagent-talent-spotter" "aiagent-tools" "aiagnt-service" "auth-service" "collect-service" "comment-service" "course-service" "etinstitu-service" "file-service" "gateway-service" "like-service" "live-service" "message-service" "news-service" "notice-service" "order-service" "payment-service" "relation-service" "reminder-service" "spider-service" "task-service" "trace-service" "user-service")

# 构建函数
build_service() {
    local service_name=$1
    local service_path=$2
    local platform=$3
    echo "开始构建 $service_name (平台: $platform)..."
    cd $service_path
    
    # 手动构建 - 使用服务名称作为前缀
    mkdir -p bin
    if [ -f ./cmd/main.go ]; then
        echo "       CGO_ENABLED=0 GOOS=$platform go build -a -installsuffix cgo -o bin/${service_name}-http ./cmd"
        CGO_ENABLED=0 GOOS=$platform go build -a -installsuffix cgo -o bin/${service_name}-http ./cmd
    fi
    if [ -d ./cmd/http ]; then
        echo "       CGO_ENABLED=0 GOOS=$platform go build -a -installsuffix cgo -o bin/${service_name}-http ./cmd/http"
        CGO_ENABLED=0 GOOS=$platform go build -a -installsuffix cgo -o bin/${service_name}-http ./cmd/http
    fi
    # 特殊处理 aiagent-talent-spotter
    if [ "$service_name" = "aiagent-talent-spotter" ] && [ -d ./cmd/ha ]; then
        echo "       CGO_ENABLED=0 GOOS=$platform go build -a -installsuffix cgo -o bin/${service_name}-http ./cmd/ha"
        CGO_ENABLED=0 GOOS=$platform go build -a -installsuffix cgo -o bin/${service_name}-http ./cmd/ha
    fi
    # if [ -d ./cmd/grpc ]; then
    #     CGO_ENABLED=0 GOOS=$platform go build -a -installsuffix cgo -o bin/${service_name}-grpc ./cmd/grpc
    # fi
    
    echo "$service_name 构建完成"
    cd - > /dev/null
}

# 构建所有服务
build_all() {
    local platform=$1
    echo "开始构建所有服务 (平台: $platform)..."
    for service in "${services[@]}"; do
        build_service "$service" "services/$service" "$platform"
    done
    echo "所有服务构建完成！"
}

# 收集二进制文件到统一目录
collect_binaries() {
    echo "收集所有二进制文件到统一目录..."
    mkdir -p bin
    # 使用find命令查找所有服务的二进制文件并复制到统一bin目录
    find services/ -name "*-http" -o -name "*-grpc" | xargs -I {} cp {} bin/
    echo "二进制文件收集完成！"
}

# 收集配置文件
collect_configs() {
    echo "收集配置文件..."
    mkdir -p configs
    
    # 使用环境变量或默认值
    DB_USER=${DB_USER:-edu_plat}
    DB_PASSWORD=${DB_PASSWORD:-NkKMRtRPdBrCrAii}
    
    for service in "${services[@]}"; do
        # 为每个服务创建独立配置目录    
        mkdir -p configs/$service
        
        # 为配置文件创建configs子目录
        mkdir -p configs/$service/configs

        if [ -f "services/$service/configs/config.yaml" ]; then
            # 先复制原始配置
            cp services/$service/configs/config.yaml configs/$service/configs/config.yaml
            
            # 然后追加tracing配置，使用服务名称作为service_name
            service_name_with_underscore=${service//-/_}
            echo "
tracing:
  enabled: false
  service_name: "$service_name_with_underscore"
  trace_service: "http://localhost:8097"
  sampling_rate: 1.0
  batch_size: 10
  batch_timeout: "5s"
  enable_retry: true
  jwt_token: "your-jwt-token"
  debug: false" >> configs/$service/configs/config.yaml

            # 修改配置文件mysql数据库配置
            sed -i '' 's/database: .*/database: edu_plat/' configs/$service/configs/config.yaml
            sed -i '' "s/username: .*/username: $DB_USER/" configs/$service/configs/config.yaml
            sed -i '' "s/password: .*/password: $DB_PASSWORD/" configs/$service/configs/config.yaml
            sed -i '' 's/6379\n  password:.*/6379\n  password: /' configs/$service/configs/config.yaml

            
            # 确保redis密码为空
            # sed -i '' 's/  password: .*/  password: /' configs/$service/configs/config.yaml  
        fi
        
        # 复制bin文件
        if [ -f "bin/$service-http" ]; then
            cp bin/$service-http configs/$service/
        else
            echo "       未找到 $service-http 二进制文件:bin/$service-http"
        fi
        
        if [ -f "bin/$service-grpc" ]; then
            cp bin/$service-grpc configs/$service/
        # else
            # echo "       未找到 $service-grpc 二进制文件:bin/$service-grpc"
        fi
        
        # 复制数据库迁移脚本(如适用)
        # if [ -d "services/$service/migrations" ]; then
        #     mkdir -p migrations/$service
        #     cp -r services/$service/migrations/* migrations/$service/
        # fi
    done
    
    echo "配置文件收集完成！"
}

# 记录修改日志
log_change() {
    echo "$(date '+%Y-%m-%d %H:%M:%S') - 修改二进制文件名格式，添加服务名称前缀"
    echo "$(date '+%Y-%m-%d %H:%M:%S') - 修改二进制文件名格式，添加服务名称前缀" >> docs/global_fix_log.md
}

# 主函数
main() {
    local action=$1
    local service
    local platform
    
    case "$action" in
        "build")
            service=${2:-all}
            platform=${3:-linux}
            if [ "$service" = "all" ]; then
                build_all "$platform"
            else
                build_service "$service" "services/$service" "$platform"
            fi
            collect_binaries
            ;;
        "copy")
            platform=${2:-linux}
            collect_binaries
            collect_configs
            ;;
        "all")
            platform=${2:-linux}
            build_all "$platform"
            collect_binaries
            collect_configs
            log_change
            ;;
        *)
            echo "用法: $0 [build [service|all] [platform]|copy [platform]|all [platform]]"
            echo "  build: 构建指定服务或所有服务并收集二进制文件"
            echo "    service: 服务名称或 'all' (默认: all)"
            echo "  copy: 收集二进制文件和配置文件"
            echo "  all: 执行所有操作（构建、收集、日志）"
            echo "  platform: 目标平台 (默认: linux, 支持: linux, darwin, windows)"
            exit 1
            ;;
    esac
    
    # 生成启动脚本
    # bash scripts/generate-start-scripts.sh
    
    echo "操作完成！"
}

# 执行主函数
main "$1" "$2"

