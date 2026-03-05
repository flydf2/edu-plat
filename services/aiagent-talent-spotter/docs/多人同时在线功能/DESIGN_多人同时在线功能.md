# 多人同时在线功能设计文档

## 1. 整体架构图

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant API as API层
    participant Service as 服务层
    participant Store as 存储层
    participant Ollama as Ollama AI服务

    Client->>API: POST /ha/v1/ai/chat (会话ID, 消息)
    API->>Service: AgentService.Chat(会话ID, 消息)
    Service->>Store: 获取会话历史
    Store-->>Service: 返回对话历史
    Service->>Service: 构建完整对话上下文
    Service->>Ollama: 发送包含历史的请求
    Ollama-->>Service: 返回AI响应
    Service->>Store: 存储新的对话
    Store-->>Service: 确认存储成功
    Service-->>API: 返回AI响应
    API-->>Client: 200 OK { "message": "...", "session_id": "..." }
```

## 2. 分层设计和核心组件

### 2.1 分层设计
- **API层**：处理HTTP请求，参数验证，响应格式化
- **服务层**：业务逻辑处理，会话管理，AI交互
- **存储层**：数据持久化，会话和消息存储

### 2.2 核心组件
1. **会话管理组件**：
   - 负责会话的创建、查询和管理
   - 生成唯一会话ID
   - 维护会话状态

2. **对话历史组件**：
   - 存储和检索对话历史
   - 构建对话上下文
   - 确保对话的连贯性

3. **AI交互组件**：
   - 与Ollama服务通信
   - 构建包含历史的请求
   - 处理AI响应

## 3. 模块依赖关系图

```mermaid
graph TD
    A[API层] --> B[服务层]
    B --> C[存储层]
    B --> D[Ollama服务]
    C --> E[数据库]
```

## 4. 接口契约定义

### 4.1 API接口

#### 4.1.1 创建会话
- **路径**：`POST /ha/v1/ai/session`
- **请求**：无
- **响应**：
  ```json
  {
    "session_id": "uuid",
    "created_at": "2026-03-04T12:00:00Z"
  }
  ```

#### 4.1.2 对话接口
- **路径**：`POST /ha/v1/ai/chat`
- **请求**：
  ```json
  {
    "session_id": "uuid",
    "message": "你的问题",
    "model": "llama3"
  }
  ```
- **响应**：
  ```json
  {
    "message": "AI的回答",
    "model": "llama3",
    "time": "2026-03-04T12:00:00Z",
    "session_id": "uuid"
  }
  ```

#### 4.1.3 获取会话历史
- **路径**：`GET /ha/v1/ai/session/{session_id}`
- **响应**：
  ```json
  {
    "session_id": "uuid",
    "created_at": "2026-03-04T12:00:00Z",
    "messages": [
      {
        "role": "user",
        "content": "你的问题",
        "created_at": "2026-03-04T12:00:00Z"
      },
      {
        "role": "assistant",
        "content": "AI的回答",
        "created_at": "2026-03-04T12:00:05Z"
      }
    ]
  }
  ```

### 4.2 服务层接口

#### 4.2.1 AgentService
- **CreateSession()**：创建新会话
- **Chat(sessionID, message, model)**：处理对话请求
- **GetSessionHistory(sessionID)**：获取会话历史

### 4.3 存储层接口

#### 4.3.1 SessionStore
- **Create(session)**：创建会话
- **Get(sessionID)**：获取会话
- **Delete(sessionID)**：删除会话

#### 4.3.2 MessageStore
- **Create(message)**：创建消息
- **GetBySessionID(sessionID)**：获取会话的所有消息

## 5. 数据流向图

```mermaid
graph LR
    A[客户端请求] --> B[API层]
    B --> C[服务层]
    C --> D[存储层]
    D --> E[数据库]
    C --> F[Ollama服务]
    F --> C
    C --> D
    D --> C
    C --> B
    B --> A
```

## 6. 异常处理策略

### 6.1 错误类型
- **会话不存在**：404 Not Found
- **参数错误**：400 Bad Request
- **内部错误**：500 Internal Server Error
- **Ollama服务错误**：503 Service Unavailable

### 6.2 错误处理流程
1. 捕获错误
2. 记录错误日志
3. 返回适当的HTTP状态码和错误信息
4. 对于Ollama服务错误，实现重试机制

## 7. 数据模型设计

### 7.1 会话表（sessions）
| 字段名 | 数据类型 | 描述 |
|-------|---------|------|
| id | VARCHAR(36) | 会话ID（UUID） |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |

### 7.2 对话记录表（messages）
| 字段名 | 数据类型 | 描述 |
|-------|---------|------|
| id | INT | 自增ID |
| session_id | VARCHAR(36) | 会话ID |
| role | VARCHAR(20) | 角色（user/assistant） |
| content | TEXT | 消息内容 |
| created_at | DATETIME | 创建时间 |

## 8. 设计原则

- **严格按照任务范围**：只实现会话管理和AI记忆功能
- **确保与现有系统架构一致**：复用现有的分层架构
- **复用现有组件**：使用现有的数据库连接和配置
- **性能考虑**：优化数据库查询，减少不必要的数据库操作
- **可扩展性**：设计时考虑未来的功能扩展