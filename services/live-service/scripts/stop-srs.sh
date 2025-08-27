#!/bin/bash

# SRS流媒体服务器停止脚本

echo "🛑 正在停止SRS流媒体服务器..."

# 停止SRS容器
if docker ps | grep -q "srs-server"; then
    echo "📦 停止SRS容器..."
    docker stop srs-server
    
    echo "🗑️ 删除SRS容器..."
    docker rm srs-server
    
    echo "✅ SRS流媒体服务器已停止"
else
    echo "ℹ️ SRS服务器未运行"
fi

# 显示清理选项
echo ""
read -p "是否清理SRS数据文件? (y/N): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "🧹 清理SRS数据文件..."
    rm -rf ./data/srs/html/*
    rm -rf ./data/srs/logs/*
    echo "✅ 数据文件已清理"
fi