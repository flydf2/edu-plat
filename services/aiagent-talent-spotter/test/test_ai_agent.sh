#!/bin/bash

# 测试 AI agent 功能

# 启动服务（后台运行）
cd "$(dirname "$0")/.."
go run cmd/ha/main.go &
SERVER_PID=$!

# 等待服务启动
sleep 3

# 测试 AI 对话接口
echo "Testing AI agent chat interface..."

# 首先创建会话
SESSION_ID=$(curl -s -X POST http://localhost:9680/ha/v1/ai/session | jq -r '.session_id')
echo "Created session: $SESSION_ID"

# 发送测试请求
curl -X POST http://localhost:9680/ha/v1/ai/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello, how are you?", "model": "llama2", "session_id": "'"$SESSION_ID"'"}'

# 停止服务
kill $SERVER_PID

# 等待服务停止
sleep 2

echo "Test completed!"
