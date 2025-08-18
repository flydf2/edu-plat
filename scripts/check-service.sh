#!/bin/bash

# 用法: ./check-service.sh <service_name> <service_type>

# 检查参数
if [ $# -ne 2 ]; then
    echo "用法: $0 <service_name> <service_type>"
    echo "  service_name: 服务名称，如 auth-service"
    echo "  service_type: http 或 grpc"
    exit 1
fi

SERVICE_NAME=$1
SERVICE_TYPE=$2

# 查找进程
pid=$(ps aux | grep "bin/$SERVICE_TYPE" | grep -v grep | awk '{print $2}')

if [ -z "$pid" ]; then
    echo "$SERVICE_NAME 的 $SERVICE_TYPE 服务未运行"
    exit 1
else
    echo "$SERVICE_NAME 的 $SERVICE_TYPE 服务正在运行，进程ID: $pid"
    exit 0
fi