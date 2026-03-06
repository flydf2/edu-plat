# AI Agent Talent Spotter 前端接口文档

## 简介

本文档为前端开发人员提供AI Agent Talent Spotter系统的API接口说明，包括会话管理、AI对话、模型管理等功能的接口调用方法和数据格式。

## 基础信息

### 基础URL

假设API服务运行在 `http://localhost:9680`，所有API路径均基于此基础URL，并且包含 `/ha/v1` 前缀。

例如：完整的API路径为 `http://localhost:9680/ha/v1/ai/v2/session`

### 请求格式

- 所有请求均使用 `Content-Type: application/json`
- 响应格式为 JSON

### 错误处理

当请求失败时，API会返回相应的HTTP状态码和错误信息：

| 状态码 | 描述 | 示例响应 |
|-------|------|----------|
| 400 | 请求参数错误 | `{"error": "Invalid request parameters"}` |
| 500 | 内部服务错误 | `{"error": "Internal server error message"}` |

## AI 接口

### 1. 创建会话

**接口**：`POST /ha/v1/ai/v2/session`

**功能**：创建一个新的对话会话

**请求参数**：无

**响应**：

```json
{
  "session_id": "会话ID",
  "created_at": "2023-10-01T12:00:00Z"
}
```

### 2. 获取会话历史

**接口**：`GET /ha/v1/ai/v2/session/:session_id`

**功能**：获取指定会话的历史消息

**请求参数**：
- `session_id`：会话ID（路径参数）
- `limit`：限制返回消息数量，默认为50（查询参数）
- `offset`：偏移量，默认为0（查询参数）

**响应**：

```json
{
  "session_id": "会话ID",
  "messages": [
    {
      "role": "user",
      "content": "用户消息",
      "timestamp": "2023-10-01T12:00:00Z"
    },
    {
      "role": "assistant",
      "content": "AI回复",
      "timestamp": "2023-10-01T12:00:01Z"
    }
  ]
}
```

### 3. 获取所有会话列表

**接口**：`GET /ha/v1/ai/v2/sessions`

**功能**：获取所有会话的基本信息列表，支持分页

**请求参数**：
- `page`：页码，默认为1（查询参数）
- `page_size`：每页条数，默认为10（查询参数）
- `sort`：排序字段，默认为updated_at（查询参数）
- `order`：排序方向，默认为desc（查询参数）

**响应**：

```json
{
  "list": [
    {
      "session_id": "会话ID",
      "title": "会话标题",
      "created_at": "2023-10-01T12:00:00Z",
      "updated_at": "2023-10-01T12:05:00Z"
    }
  ],
  "total": 10,
  "page": 1,
  "size": 10,
  "sort": "updated_at",
  "order": "desc"
}
```

### 4. AI 对话

**接口**：`POST /ha/v1/ai/v2/chat`

**功能**：发送消息到AI模型并获取响应

**请求参数**：

```json
{
  "session_id": "会话ID",
  "message": "用户输入消息",
  "model": "模型名称",
  "conversation_id": "对话ID（可选）",
  "temperature": 0.7,
  "max_tokens": 1000
}
```

**响应**：

```json
{
  "message": "模型响应消息",
  "model": "使用的模型名称",
  "server": "使用的服务器地址",
  "response_time": 1500,
  "time": "2023-10-01T12:00:01Z",
  "session_id": "会话ID",
  "conversation_id": "对话ID"
}
```

### 5. 更新会话信息

**接口**：`PUT /ha/v1/ai/v2/session/:session_id`

**功能**：更新指定会话的信息，如标题等

**请求参数**：
- `session_id`：会话ID（路径参数）

**请求体**：

```json
{
  "title": "新的会话标题",
  "description": "会话描述（可选）"
}
```

**响应**：

```json
{
  "message": "Session updated successfully"
}
```

### 6. 删除会话

**接口**：`DELETE /ha/v1/ai/v2/session/:session_id`

**功能**：删除指定的会话及其所有消息

**请求参数**：
- `session_id`：会话ID（路径参数）

**响应**：

```json
{
  "message": "Session deleted successfully"
}
```

### 7. 获取模型列表

**接口**：`GET /ha/v1/ai/v2/models`

**功能**：获取所有可用的AI模型列表

**响应**：

```json
{
  "models": [
    {
      "name": "模型名称",
      "description": "模型描述",
      "is_default": true
    }
  ]
}
```

### 8. 获取会话统计信息

**接口**：`GET /ha/v1/ai/v2/stats`

**功能**：获取系统会话的统计信息

**响应**：

```json
{
  "total_sessions": 100,
  "total_messages": 500,
  "average_response_time": 1200
}
```

### 9. 无需会话ID的AI对话

**接口**：`POST /ha/v1/ai/v2/chat-without-session`

**功能**：直接调用AI大数据的接口，不需要会话ID，不需要记忆功能，但会存储AI响应

**请求参数**：

```json
{
  "message": "用户输入消息",
  "model": "模型名称（可选）",
  "conversation_id": "对话ID（可选）"
}
```

**支持的模型**：
- "qwen3.5:0.8b"
- "qwen3.5:2b"
- "lfm2.5-thinking:latest"
- "Hituzip/gemma3-tools:4b"
- "gemma3:latest"
- "llama3.2:latest"

**响应**：

```json
{
  "message": "模型响应消息",
  "model": "使用的模型名称",
  "server": "使用的服务器地址",
  "response_time": 1500,
  "time": "2023-10-01T12:00:01Z",
  "session_id": "临时会话ID",
  "conversation_id": "对话ID"
}
```

## WebSocket 接口

**接口**：`GET /ha/v1/ai/v2/ws`

**功能**：建立WebSocket连接，支持流式输出

**连接参数**：
- `session_id`：会话ID
- `model`：模型名称（可选）

**消息格式**：

发送消息：
```json
{
  "type": "chat",
  "session_id": "会话ID",
  "message": "用户输入消息",
  "model": "模型名称（可选）",
  "stream": true
}
```

接收消息（流式）：
```json
{
  "type": "chat",
  "session_id": "会话ID",
  "message_type": "REASONING",
  "message": "AI思考内容",
  "model": "使用的模型名称",
  "stream": true
}
```

```json
{
  "type": "chat",
  "session_id": "会话ID",
  "message_type": "CONTENT",
  "message": "AI回复内容",
  "model": "使用的模型名称",
  "stream": true
}
```

完成消息：
```json
{
  "type": "chat",
  "session_id": "会话ID",
  "message": "",
  "model": "使用的模型名称",
  "stream": false
}
```

## 接口调用逻辑

### 基本调用流程

1. **创建会话**：首先调用 `POST /ai/v2/session` 创建一个新的会话，获取会话ID
2. **发送消息**：使用获取的会话ID，调用 `POST /ai/v2/chat` 发送消息并获取AI响应
3. **获取历史**：需要查看历史消息时，调用 `GET /ai/v2/session/:session_id` 获取会话历史
4. **管理会话**：可以更新会话标题（`PUT /ai/v2/session/:session_id`）或删除会话（`DELETE /ai/v2/session/:session_id`）
5. **获取模型**：调用 `GET /ai/v2/models` 获取可用的AI模型列表
6. **获取统计**：调用 `GET /ai/v2/stats` 获取系统会话统计信息
7. **直接对话**：不需要会话ID时，调用 `POST /ai/v2/chat-without-session` 直接与AI对话

### 前端调用示例

#### 创建会话

```javascript
async function createSession() {
  try {
    const response = await fetch('/ha/v1/ai/v2/session', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      }
    });
    
    if (!response.ok) {
      throw new Error('Failed to create session');
    }
    
    const data = await response.json();
    return data.session_id;
  } catch (error) {
    console.error('Error creating session:', error);
    throw error;
  }
}
```

#### 发送消息

```javascript
async function sendMessage(sessionId, message, model = 'gpt-4') {
  try {
    const response = await fetch('/ha/v1/ai/v2/chat', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        session_id: sessionId,
        message: message,
        model: model
      })
    });
    
    if (!response.ok) {
      throw new Error('Failed to send message');
    }
    
    const data = await response.json();
    return data;
  } catch (error) {
    console.error('Error sending message:', error);
    throw error;
  }
}
```

#### 获取会话历史

```javascript
async function getSessionHistory(sessionId, limit = 50, offset = 0) {
  try {
    const response = await fetch(`/ha/v1/ai/v2/session/${sessionId}?limit=${limit}&offset=${offset}`);
    
    if (!response.ok) {
      throw new Error('Failed to get session history');
    }
    
    const data = await response.json();
    return data;
  } catch (error) {
    console.error('Error getting session history:', error);
    throw error;
  }
}
```

#### 获取会话列表

```javascript
async function getSessions(page = 1, pageSize = 10, sort = 'updated_at', order = 'desc') {
  try {
    const response = await fetch(`/ha/v1/ai/v2/sessions?page=${page}&page_size=${pageSize}&sort=${sort}&order=${order}`);
    
    if (!response.ok) {
      throw new Error('Failed to get sessions');
    }
    
    const data = await response.json();
    return data;
  } catch (error) {
    console.error('Error getting sessions:', error);
    throw error;
  }
}
```

#### 更新会话

```javascript
async function updateSession(sessionId, title, description = '') {
  try {
    const response = await fetch(`/ha/v1/ai/v2/session/${sessionId}`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        title: title,
        description: description
      })
    });
    
    if (!response.ok) {
      throw new Error('Failed to update session');
    }
    
    const data = await response.json();
    return data;
  } catch (error) {
    console.error('Error updating session:', error);
    throw error;
  }
}
```

#### 删除会话

```javascript
async function deleteSession(sessionId) {
  try {
    const response = await fetch(`/ha/v1/ai/v2/session/${sessionId}`, {
      method: 'DELETE'
    });
    
    if (!response.ok) {
      throw new Error('Failed to delete session');
    }
    
    const data = await response.json();
    return data;
  } catch (error) {
    console.error('Error deleting session:', error);
    throw error;
  }
}
```

#### 获取模型列表

```javascript
async function getModels() {
  try {
    const response = await fetch('/ha/v1/ai/v2/models');
    
    if (!response.ok) {
      throw new Error('Failed to get models');
    }
    
    const data = await response.json();
    return data.models;
  } catch (error) {
    console.error('Error getting models:', error);
    throw error;
  }
}
```

#### WebSocket 连接示例

```javascript
function connectWebSocket(sessionId, model = 'gpt-4') {
  const ws = new WebSocket(`ws://localhost:9680/ha/v1/ai/v2/ws?session_id=${sessionId}&model=${model}`);
  
  ws.onopen = function() {
    console.log('WebSocket connected');
  };
  
  ws.onmessage = function(event) {
    const data = JSON.parse(event.data);
    
    if (data.type === 'chat') {
      if (data.stream) {
        // 处理流式输出
        if (data.message_type === 'REASONING') {
          // 处理AI思考内容
          console.log('AI reasoning:', data.message);
        } else if (data.message_type === 'CONTENT') {
          // 处理AI回复内容
          console.log('AI response:', data.message);
        }
      } else {
        // 处理完成消息
        console.log('Message finished');
      }
    } else if (data.type === 'error') {
      // 处理错误消息
      console.error('WebSocket error:', data.message);
    } else if (data.type === 'session') {
      // 处理会话创建消息
      console.log('Session created:', data.session_id);
    }
  };
  
  ws.onclose = function() {
    console.log('WebSocket disconnected');
  };
  
  ws.onerror = function(error) {
    console.error('WebSocket error:', error);
  };
  
  return ws;
}

// 发送消息
function sendWebSocketMessage(ws, sessionId, message, stream = true) {
  ws.send(JSON.stringify({
    type: 'chat',
    session_id: sessionId,
    message: message,
    stream: stream
  }));
}
```

#### 直接对话（无需会话ID）

```javascript
async function chatWithoutSession(message, model = '') {
  try {
    const response = await fetch('/ha/v1/ai/v2/chat-without-session', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        message: message,
        model: model
      })
    });
    
    if (!response.ok) {
      throw new Error('Failed to send message');
    }
    
    const data = await response.json();
    return data;
  } catch (error) {
    console.error('Error sending message:', error);
    throw error;
  }
}
```

## 最佳实践

1. **会话管理**：
   - 首次访问时创建新会话
   - 保存会话ID到本地存储，以便后续使用
   - 提供会话列表页面，展示用户的所有会话
   - 对于一次性查询，使用 `chat-without-session` 接口，无需管理会话ID

2. **消息处理**：
   - 使用WebSocket接口获取实时响应，提升用户体验
   - 实现消息发送状态管理（发送中、已发送、失败等）
   - 对长消息进行适当的UI处理，如滚动加载
   - 处理WebSocket消息时，注意区分`message_type`字段，`REASONING`表示AI思考内容，`CONTENT`表示AI回复内容

3. **错误处理**：
   - 对所有API调用进行错误捕获和处理
   - 提供友好的错误提示给用户
   - 实现请求超时和重试机制

4. **性能优化**：
   - 使用WebSocket进行实时通信，减少HTTP请求
   - 对会话历史进行分页加载，避免一次性加载过多数据
   - 实现消息缓存，减少重复请求

5. **用户体验**：
   - 提供模型选择功能，让用户可以选择不同的AI模型
   - 实现消息打字效果，提升对话体验
   - 支持会话标题编辑，方便用户管理多个会话

## 总结

本文档提供了AI Agent Talent Spotter系统的完整API接口说明，前端开发人员可以根据这些接口实现与后端的交互，构建完整的AI对话应用。所有接口均使用v2版本，提供了丰富的功能和灵活的参数设置。