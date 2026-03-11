#!/bin/bash

# 测试 AI 记忆功能

# 启动服务（后台运行）
cd "$(dirname "$0")"
go run cmd/ha/main.go &
SERVER_PID=$!

# 等待服务启动
sleep 3

# 测试创建会话
echo "=== Testing session creation ==="
SESSION_RESPONSE=$(curl -s -X POST http://localhost:9680/ha/v1/ai/session -H "Content-Type: application/json")
SESSION_ID=$(echo $SESSION_RESPONSE | jq -r '.session_id')
echo "Created session: $SESSION_ID"

# 测试多轮对话（AI记忆功能）
echo "\n=== Testing multi-round conversation (AI memory) ==="

# 第一轮对话
echo "\n--- Round 1: Translate 'Hello' to Chinese ---"
curl -X POST http://localhost:9680/ha/v1/ai/chat \
  -H "Content-Type: application/json" \
  -d '{"session_id": "'"$SESSION_ID"'", "message": "Translate \"Hello\" to Chinese", "model": "translategemma:latest"}'

# 第二轮对话（上下文理解）
echo "\n--- Round 2: What about 'Goodbye' ---"
curl -X POST http://localhost:9680/ha/v1/ai/chat \
  -H "Content-Type: application/json" \
  -d '{"session_id": "'"$SESSION_ID"'", "message": "What about \"Goodbye\"", "model": "translategemma:latest"}'

# 第三轮对话（进一步上下文理解）
echo "\n--- Round 3: What about 'Thank you' ---"
curl -X POST http://localhost:9680/ha/v1/ai/chat \
  -H "Content-Type: application/json" \
  -d '{"session_id": "'"$SESSION_ID"'", "message": "What about \"Thank you\"", "model": "translategemma:latest"}'

# 测试获取会话历史
echo "\n=== Testing session history ==="
curl -X GET http://localhost:9680/ha/v1/ai/session/$SESSION_ID

# 停止服务
if ps -p $SERVER_PID > /dev/null; then
  kill $SERVER_PID
  # 等待服务停止
  sleep 2
fi

echo "\nMemory test completed!"