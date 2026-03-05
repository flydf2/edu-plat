# translategemma:latest 模型测试方案

## 1. 测试目的

验证系统在使用 translategemma:latest 模型时的功能正确性和性能表现，确保：
- 会话管理功能正常工作
- AI记忆功能正常工作
- 多人同时在线使用时系统稳定
- translategemma:latest 模型能够正确处理翻译相关的请求

## 2. 测试环境

### 2.1 硬件环境
- CPU：至少4核
- 内存：至少8GB
- 磁盘：至少50GB可用空间

### 2.2 软件环境
- 操作系统：Linux/macOS
- Go版本：1.24.0+
- Ollama服务：已安装并运行
- translategemma:latest 模型：已下载

### 2.3 网络环境
- 本地网络，确保服务间通信正常
- 网络延迟：低于100ms

## 3. 测试用例

### 3.1 功能测试

#### 3.1.1 会话管理测试
- **测试用例ID**：TC-001
- **测试名称**：创建会话
- **测试步骤**：
  1. 发送 POST 请求到 /ha/v1/ai/session
  2. 验证响应状态码为 200
  3. 验证响应中包含有效的会话ID
- **预期结果**：成功创建会话，返回会话ID

- **测试用例ID**：TC-002
- **测试名称**：获取会话历史
- **测试步骤**：
  1. 先创建一个会话
  2. 发送 GET 请求到 /ha/v1/ai/session/{session_id}
  3. 验证响应状态码为 200
  4. 验证响应中包含会话信息和消息列表
- **预期结果**：成功获取会话历史

#### 3.1.2 AI对话测试
- **测试用例ID**：TC-003
- **测试名称**：单轮对话
- **测试步骤**：
  1. 先创建一个会话
  2. 发送 POST 请求到 /ha/v1/ai/chat，使用 translategemma:latest 模型
  3. 验证响应状态码为 200
  4. 验证响应中包含AI的回答
- **预期结果**：成功获取AI的回答

- **测试用例ID**：TC-004
- **测试名称**：多轮对话（AI记忆功能）
- **测试步骤**：
  1. 先创建一个会话
  2. 发送第一个请求："Translate 'Hello' to Chinese"
  3. 发送第二个请求："What about 'Goodbye'"
  4. 验证AI能够理解上下文，正确翻译'Goodbye'
- **预期结果**：AI能够记住之前的对话内容，提供连贯的回答

- **测试用例ID**：TC-005
- **测试名称**：翻译功能测试
- **测试步骤**：
  1. 先创建一个会话
  2. 发送多个翻译请求，测试不同语言对的翻译
  3. 验证翻译结果的准确性
- **预期结果**：translategemma:latest 模型能够正确处理翻译请求

#### 3.1.3 多人同时在线测试
- **测试用例ID**：TC-006
- **测试名称**：多用户并发测试
- **测试步骤**：
  1. 同时创建多个会话（至少5个）
  2. 并行发送对话请求
  3. 验证所有请求都能成功处理
  4. 验证会话信息相互隔离
- **预期结果**：系统能够处理多个并发用户的请求，会话信息不混淆

### 3.2 性能测试

- **测试用例ID**：TC-007
- **测试名称**：响应时间测试
- **测试步骤**：
  1. 发送多个对话请求
  2. 记录每个请求的响应时间
  3. 计算平均响应时间
- **预期结果**：平均响应时间不超过5秒

- **测试用例ID**：TC-008
- **测试名称**：并发性能测试
- **测试步骤**：
  1. 使用压测工具（如ab、jmeter）发送并发请求
  2. 逐渐增加并发数，直到系统性能下降
  3. 记录系统能够处理的最大并发数
- **预期结果**：系统能够处理至少10个并发用户

## 4. 测试步骤

### 4.1 准备工作
1. 确保Ollama服务已启动
2. 确保translategemma:latest模型已下载
3. 启动AI Agent服务

### 4.2 执行测试
1. 执行会话管理测试（TC-001, TC-002）
2. 执行AI对话测试（TC-003, TC-004, TC-005）
3. 执行多人同时在线测试（TC-006）
4. 执行性能测试（TC-007, TC-008）

### 4.3 测试工具
- **HTTP客户端**：curl、Postman
- **压测工具**：ab (Apache Benchmark)、JMeter
- **日志分析**：tail、grep

## 5. 预期结果

| 测试用例ID | 预期结果 |
|-----------|----------|
| TC-001    | 成功创建会话，返回会话ID |
| TC-002    | 成功获取会话历史 |
| TC-003    | 成功获取AI的回答 |
| TC-004    | AI能够记住之前的对话内容，提供连贯的回答 |
| TC-005    | translategemma:latest 模型能够正确处理翻译请求 |
| TC-006    | 系统能够处理多个并发用户的请求，会话信息不混淆 |
| TC-007    | 平均响应时间不超过5秒 |
| TC-008    | 系统能够处理至少10个并发用户 |

## 6. 测试报告模板

### 6.1 测试摘要
- 测试时间：
- 测试环境：
- 测试人员：
- 测试结果：

### 6.2 测试详情

| 测试用例ID | 测试名称 | 测试结果 | 响应时间 | 备注 |
|-----------|----------|----------|----------|------|
| TC-001    | 创建会话 |  |  |  |
| TC-002    | 获取会话历史 |  |  |  |
| TC-003    | 单轮对话 |  |  |  |
| TC-004    | 多轮对话（AI记忆功能） |  |  |  |
| TC-005    | 翻译功能测试 |  |  |  |
| TC-006    | 多用户并发测试 |  |  |  |
| TC-007    | 响应时间测试 |  |  |  |
| TC-008    | 并发性能测试 |  |  |  |

### 6.3 问题记录

| 问题ID | 问题描述 | 严重程度 | 状态 | 备注 |
|--------|----------|----------|------|------|

### 6.4 测试结论

## 7. 测试脚本

### 7.1 基本测试脚本

```bash
#!/bin/bash

# 测试 translategemma:latest 模型功能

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

# 测试单轮对话
echo "\n=== Testing single round conversation ==="
curl -X POST http://localhost:9680/ha/v1/ai/chat \
  -H "Content-Type: application/json" \
  -d '{"session_id": "'"$SESSION_ID"'", "message": "Translate \"Hello\" to Chinese", "model": "translategemma:latest"}'

# 测试多轮对话
echo "\n=== Testing multi-round conversation ==="
curl -X POST http://localhost:9680/ha/v1/ai/chat \
  -H "Content-Type: application/json" \
  -d '{"session_id": "'"$SESSION_ID"'", "message": "What about \"Goodbye\"", "model": "translategemma:latest"}'

# 测试获取会话历史
echo "\n=== Testing session history ==="
curl -X GET http://localhost:9680/ha/v1/ai/session/$SESSION_ID

# 停止服务
kill $SERVER_PID

# 等待服务停止
sleep 2

echo "\nTest completed!"
```

### 7.2 并发测试脚本

```bash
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
```

## 8. 注意事项

1. 确保Ollama服务已正确安装并运行
2. 确保translategemma:latest模型已下载
3. 测试过程中监控系统资源使用情况
4. 测试完成后及时清理测试数据
5. 记录测试过程中的异常情况

## 9. 测试结果分析

1. **功能测试**：验证系统的核心功能是否正常工作
2. **性能测试**：评估系统的响应时间和并发处理能力
3. **稳定性测试**：验证系统在长时间运行下的稳定性
4. **兼容性测试**：验证系统与translategemma:latest模型的兼容性

通过以上测试，可以全面评估系统在使用translategemma:latest模型时的表现，确保系统能够满足用户的需求。