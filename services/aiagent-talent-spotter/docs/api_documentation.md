# AI Agent Talent Spotter 接口文档

## 1. 项目概述

- **项目名称**：AI Agent Talent Spotter
- **版本**：1.0.0
- **基础路径**：`/ha/v1`
- **服务地址**：`localhost:9680`
- **API 文档**：`http://localhost:9680/swagger/index.html`

## 2. 接口分类

### 2.1 基础接口

| 接口路径 | 方法 | 功能描述 |
|---------|------|----------|
| `/ping` | GET | 健康检查 |
| `/init/step` | GET | 获取初始化状态步骤 |
| `/login-type` | GET | 获取登录方式 |
| `/version` | GET | 获取版本信息 |

### 2.2 AI 接口

| 接口路径 | 方法 | 功能描述 |
|---------|------|----------|
| `/ai/session` | POST | 创建会话 |
| `/ai/session/:session_id` | GET | 获取会话历史 |
| `/ai/chat` | POST | AI 对话 |
| `/ai/ws` | GET | WebSocket 连接 |

## 3. 详细接口说明

### 3.1 基础接口

#### 3.1.1 健康检查
- **接口路径**：`/ping`
- **方法**：GET
- **功能描述**：检查服务是否正常运行
- **请求参数**：无
- **响应示例**：
  ```json
  "pong"
  ```

#### 3.1.2 获取初始化状态步骤
- **接口路径**：`/init/step`
- **方法**：GET
- **功能描述**：获取系统初始化状态步骤
- **请求参数**：无
- **响应示例**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "step": 1,
      "status": "completed"
    }
  }
  ```

#### 3.1.3 获取登录方式
- **接口路径**：`/login-type`
- **方法**：GET
- **功能描述**：获取系统支持的登录方式
- **请求参数**：无
- **响应示例**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "types": ["password", "oauth"]
    }
  }
  ```

#### 3.1.4 获取版本信息
- **接口路径**：`/version`
- **方法**：GET
- **功能描述**：获取系统版本信息
- **请求参数**：无
- **响应示例**：
  ```json
  {
    "code": 200,
    "message": "success",
    "data": {
      "version": "1.0.0",
      "build_time": "2026-03-04 12:00:00"
    }
  }
  ```



### 3.2 AI 接口

#### 3.2.1 创建会话
- **接口路径**：`/ai/session`
- **方法**：POST
- **功能描述**：创建新的 AI 会话
- **请求参数**：
  | 参数名 | 类型 | 必需 | 描述 |
  |-------|------|------|------|
  | name | string | 否 | 会话名称 |
  | model | string | 否 | AI 模型名称 |
- **请求示例**：
  ```json
  {
    "name": "技术咨询",
    "model": "llama3"
  }
  ```
- **响应示例**：
  ```json
  {
    "code": 200,
    "message": "会话创建成功",
    "data": {
      "session_id": "1234567890",
      "name": "技术咨询",
      "model": "llama3",
      "created_at": "2026-03-04 12:00:00"
    }
  }
  ```

#### 3.2.2 获取会话历史
- **接口路径**：`/ai/session/:session_id`
- **方法**：GET
- **功能描述**：获取指定会话的历史记录
- **请求参数**：
  | 参数名 | 类型 | 必需 | 描述 |
  |-------|------|------|------|
  | session_id | string | 是 | 会话 ID |
- **响应示例**：
  ```json
  {
    "code": 200,
    "message": "获取成功",
    "data": {
      "session_id": "1234567890",
      "name": "技术咨询",
      "messages": [
        {
          "role": "user",
          "content": "什么是 Golang？",
          "timestamp": "2026-03-04 12:00:00"
        },
        {
          "role": "assistant",
          "content": "Golang 是一种开源的编程语言，由 Google 开发...",
          "timestamp": "2026-03-04 12:00:01"
        }
      ]
    }
  }
  ```

#### 3.2.3 AI 对话
- **接口路径**：`/ai/chat`
- **方法**：POST
- **功能描述**：与 AI 进行对话
- **请求参数**：
  | 参数名 | 类型 | 必需 | 描述 |
  |-------|------|------|------|
  | session_id | string | 是 | 会话 ID |
  | message | string | 是 | 对话内容 |
- **请求示例**：
  ```json
  {
    "session_id": "1234567890",
    "message": "Golang 有什么优势？"
  }
  ```
- **响应示例**：
  ```json
  {
    "code": 200,
    "message": "对话成功",
    "data": {
      "session_id": "1234567890",
      "response": "Golang 的优势包括：编译速度快、内存管理高效、并发处理能力强...",
      "timestamp": "2026-03-04 12:01:00"
    }
  }
  ```

#### 3.2.4 WebSocket 连接
- **接口路径**：`/ai/ws`
- **方法**：GET
- **功能描述**：建立 WebSocket 连接，用于实时 AI 对话
- **请求参数**：
  | 参数名 | 类型 | 必需 | 描述 |
  |-------|------|------|------|
  | session_id | string | 是 | 会话 ID |
- **连接示例**：
  ```
  ws://localhost:9680/ha/v1/ai/ws?session_id=1234567890
  ```
- **消息格式**：
  - 客户端发送：
    ```json
    {
      "type": "message",
      "content": "你好，AI！"
    }
    ```
  - 服务器响应：
    ```json
    {
      "type": "message",
      "content": "你好！我是 AI 助手，有什么可以帮助你的吗？",
      "timestamp": "2026-03-04 12:02:00"
    }
    ```

## 4. 错误处理

### 4.1 错误响应格式

```json
{
  "code": 400,
  "message": "错误信息"
}
```

### 4.2 常见错误码

| 错误码 | 描述 |
|-------|------|
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 4. 速率限制

- **API 速率限制**：每个 IP 每分钟最多 60 次请求
- **WebSocket 连接限制**：每个用户最多 5 个并发连接

## 5. 最佳实践

1. **会话管理**：为每个会话创建独立的上下文，避免会话混淆
2. **错误处理**：合理处理 API 错误，根据错误码进行相应处理
3. **WebSocket 连接**：使用心跳机制保持连接活跃
4. **性能优化**：对于频繁调用的接口，考虑使用缓存
5. **安全性**：不要在客户端存储敏感信息

## 6. 版本控制

- **当前版本**：v1
- **版本路径**：`/ha/v1`
- **版本兼容性**：后续版本会保持向后兼容

## 7. 联系与支持

- **API 文档**：`http://localhost:9680/swagger/index.html`
- **技术支持**：support@aiagent.com
- **问题反馈**：github.com/aiagent/talent-spotter/issues