#!/bin/bash

# 用法: ./stop-service.sh <service_name> <service_type>

# 检查参数
if [ $# -ne 2 ]; then
    echo "用法: $0 <service_name> <service_type>"
    echo "  service_name: 服务名称，如 auth-service"
    echo "  service_type: http 或 grpc"
    exit 1
fi

SERVICE_NAME=$1
SERVICE_TYPE=$2

# 查找进程 - 使用服务名称前缀
pid=$(ps aux | grep "bin/${SERVICE_NAME}-${SERVICE_TYPE}" | grep -v grep | awk '{print $2}')

if [ -z "$pid" ]; then
    echo "未找到 $SERVICE_NAME 的 $SERVICE_TYPE 服务进程"
    exit 0
fi

# 停止进程
echo "正在停止 $SERVICE_NAME 的 $SERVICE_TYPE 服务，进程ID: $pid"
kill -TERM $pid

# 等待进程结束
timeout=30
count=0
while ps -p $pid > /dev/null; do
    if [ $count -ge $timeout ]; then
        echo "服务未能正常停止，强制终止进程..."
        kill -9 $pid
        break
    fi
    sleep 1
    ((count++))
done

if ! ps -p $pid > /dev/null; then
    echo "服务已成功停止"
else
    echo "服务停止失败"
    exit 1
fi