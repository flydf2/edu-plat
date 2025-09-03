#!/bin/bash

# WebSocket连接测试脚本

echo "测试WebSocket推流连接..."

# 测试健康检查端点
echo "测试健康检查端点:"
curl -s http://localhost:8098/health

echo ""
echo "测试WebSocket端点（应该返回404，因为WebSocket端点只接受WebSocket协议）:"
curl -I http://localhost:8098/api/v1/live/ws/publish/test-stream-key

echo ""
echo "WebSocket端点信息："
echo "1. 推流端点: ws://localhost:8098/api/v1/live/ws/publish/{streamKey}"
echo "2. 观看端点: ws://localhost:8098/api/v1/live/ws/watch/{roomId}"

echo ""
echo "说明："
echo "1. 健康检查返回正常信息，说明服务正在运行"
echo "2. WebSocket端点返回404是正常的，因为它们只接受WebSocket协议的连接"
echo "3. 前端应用可以使用以上端点进行WebSocket推流和观看"
echo "4. 服务地址：http://localhost:8098"