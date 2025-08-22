#!/bin/bash
set -e

# 构建函数
build_service() {
    local service_name=$1
    local service_path=$2
    echo "开始构建 $service_name..."
    cd $service_path
    
    # 手动构建 - 使用服务名称作为前缀
    mkdir -p bin
    if [ -f ./cmd/main.go ]; then
        echo "       CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/${service_name}-http ./cmd"
        CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/${service_name}-http ./cmd
    fi
    if [ -d ./cmd/http ]; then
        echo "       CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/${service_name}-http ./cmd/http"
        CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/${service_name}-http ./cmd/http
    fi
    # if [ -d ./cmd/grpc ]; then
    #     CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/${service_name}-grpc ./cmd/grpc
    # fi
    
    echo "$service_name 构建完成"
    cd - > /dev/null
}

# 构建所有服务
# build_service "auth-service" "services/auth-service"
# build_service "user-service" "services/user-service"
# build_service "course-service" "services/course-service"
# build_service "file-service" "services/file-service"
# build_service "order-service" "services/order-service"
# build_service "payment-service" "services/payment-service"
# build_service "message-service" "services/message-service"
# build_service "comment-service" "services/comment-service"
# build_service "collect-service" "services/collect-service"
# build_service "news-service" "services/news-service"
# build_service "notice-service" "services/notice-service"
# build_service "task-service" "services/task-service"
# build_service "relation-service" "services/relation-service"
# build_service "reminder-service" "services/reminder-service"
# build_service "like-service" "services/like-service"
# build_service "gateway-service" "services/trace-service"
# build_service "gateway-service" "services/gateway-service"

# # 收集所有二进制文件到统一目录
# mkdir -p bin
# # 使用find命令查找所有服务的二进制文件并复制到统一bin目录
# find services/ -name "*-http" -o -name "*-grpc" | xargs -I {} cp {} bin/

# 记录修改日志
# echo "$(date '+%Y-%m-%d %H:%M:%S') - 修改二进制文件名格式，添加服务名称前缀"
# echo "$(date '+%Y-%m-%d %H:%M:%S') - 修改二进制文件名格式，添加服务名称前缀" >> docs/global_fix_log.md

# 收集配置文件
mkdir -p configs
services_with_configs=("auth-service" "user-service" "course-service" "order-service" "payment-service" "gateway-service" "notice-service" "collect-service" "comment-service" "file-service" "like-service" "message-service" "relation-service" "reminder-service" "task-service" "news-service")
for service in "${services_with_configs[@]}"; do

    # 为每个服务创建独立配置目录    
    mkdir -p configs/$service/configs

    if [ -f "services/$service/configs/config.yaml" ]; then

        echo "
tracing:
  enabled: false
  service_name: "comment_service"
  trace_service: "http://localhost:8097"
  sampling_rate: 1.0
  batch_size: 10
  batch_timeout: "5s"
  enable_retry: true
  jwt_token: "your-jwt-token"
  debug: false" >> configs/$service/configs/config.yaml

        cp services/$service/configs/config.yaml configs/$service/configs/config.yaml
        # 修改配置文件mysql数据库配置 database: .* 为database: edu_plat
        sed -i '' 's/database: .*/database: edu_plat/' configs/$service/configs/config.yaml
        # 修改配置文件mysql数据库配置 username: .* 为username: root
        sed -i '' 's/username: .*/username: edu_plat/' configs/$service/configs/config.yaml
        # 修改配置文件mysql数据库配置 password: .* 为password: 123456
        sed -i '' 's/password: .*/password: NkKMRtRPdBrCrAii/' configs/$service/configs/config.yaml  
    fi
    # 复制bin文件到configs/$service/bin/
    # mkdir -p configs/$service/bin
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

# 生成启动脚本
# bash scripts/generate-start-scripts.sh

echo "所有服务构建完成！"