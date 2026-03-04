#!/bin/bash

# 并发测试脚本

# 启动服务（后台运行）
cd "$(dirname "$0")"
go run cmd/ha/main.go &
SERVER_PID=$!

# 等待服务启动
sleep 3

# 创建多个会话
SESSIONS=()
for i in {1..5}; do
  SESSION_RESPONSE=$(curl -s -X POST http://localhost:9680/ha/v1/ai/session -H "Content-Type: application/json")
  SESSION_ID=$(echo $SESSION_RESPONSE | jq -r '.session_id')
  SESSIONS+=($SESSION_ID)
  echo "Created session $i: $SESSION_ID"
done

# 并发发送请求
echo "\n=== Testing concurrent requests ==="
for i in {1..5}; do
  for session_id in "${SESSIONS[@]}"; do
    curl -s -X POST http://localhost:9680/ha/v1/ai/chat \
      -H "Content-Type: application/json" \
      -d '{"session_id": "'"$session_id"'", "message": "Translate \"Hello $i\" to Chinese", "model": "translategemma:latest"}' &
  done
done

# 等待所有请求完成
sleep 10

# 验证会话历史
for session_id in "${SESSIONS[@]}"; do
  echo "\n=== Session history for $session_id ==="
  curl -s -X GET http://localhost:9680/ha/v1/ai/session/$session_id | jq '.messages | length'
done

# 停止服务
kill $SERVER_PID

# 等待服务停止
sleep 2

echo "\nConcurrent test completed!"