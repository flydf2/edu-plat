#!/bin/bash

# 确保SRS录制目录存在的脚本

echo "🔧 确保SRS录制目录存在..."

# 创建本地目录
mkdir -p ~/service-edt-plat/services/live-service/data/srs/html
mkdir -p ~/service-edt-plat/services/live-service/data/srs/html/record
mkdir -p ~/service-edt-plat/services/live-service/data/srs/logs

echo "✅ 本地目录创建完成"

# 检查SRS容器是否运行
if docker ps | grep -q "srs-server"; then
    echo "🐳 SRS容器正在运行，创建容器内录制目录..."
    docker exec srs-server mkdir -p /usr/local/srs/objs/nginx/html/record
    echo "✅ 容器内录制目录创建完成"
else
    echo "⚠️ SRS容器未运行，启动后再创建目录"
fi