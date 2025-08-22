#!/bin/bash
set -e

# 生成所有服务的启动脚本

# 服务列表
services=("auth-service" "user-service" "course-service" "file-service" "order-service" "payment-service" "message-service" "comment-service" "collect-service" "news-service" "notice-service" "task-service" "relation-service" "reminder-service" "gateway-service")

# 脚本目录
SCRIPT_DIR="$(cd $(dirname $0) && pwd)"

# 为每个服务生成启动和停止脚本
for service in "${services[@]}"; do
    # 检查服务目录是否存在
    if [ -d "$SCRIPT_DIR/../services/$service" ]; then
        # 确保bin目录存在
        mkdir -p "$SCRIPT_DIR/../bin/$service/configs"

        # 复制配置文件到 bin/configs 目录
        cp "$SCRIPT_DIR/../configs/$service/config.yaml" "$SCRIPT_DIR/../bin/$service/configs/"
        #移动bin目录
        cp "$SCRIPT_DIR/../services/$service/bin/$service-http" "$SCRIPT_DIR/../bin/$service"
        cp "$SCRIPT_DIR/../services/$service/bin/$service-grpc" "$SCRIPT_DIR/../bin/$service"
    else
        echo "警告：服务目录 $SCRIPT_DIR/../services/$service 不存在"
    fi
done

echo "所有服务的启动脚本已生成到 $SCRIPT_DIR/../bin 目录"
