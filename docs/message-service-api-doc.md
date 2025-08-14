# 消息服务API文档

## 概述
消息服务提供实时消息传输功能，支持私聊、群聊、消息管理、聊天室管理等功能。

## 基础信息
- **服务名称**: message-service
- **版本**: v1
- **基础路径**: `/api/v1`
- **认证方式**: JWT Token (Authorization header)

## 认证说明
所有API都需要在请求头中添加JWT Token：
```
Authorization: Bearer <your-jwt-token>
```

Token中需要包含用户ID，用于标识当前用户身份。

## 数据模型

### 消息模型 (Message)
```json
{
  "id": 1,
  "sender_id": 123,
  "chat_id": 456,
  "content": "Hello World",
  "type": "text",
  "reply_to": null,
  "is_deleted": false,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z",
  "sender": {
    "id": 123,
    "username": "user123",
    "nickname": "张三",
    "avatar": "https://example.com/avatar.jpg"
  }
}
```

### 聊天室模型 (Chat)
```json
{
  "id": 456,
  "name": "项目讨论群",
  "type": "group",
  "creator_id": 123,
  "avatar": "https://example.com/group-avatar.jpg",
  "is_deleted": false,
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z",
  "creator": {
    "id": 123,
    "username": "user123",
    "nickname": "张三",
    "avatar": "https://example.com/avatar.jpg"
  },
  "members": [...]
}
```

### 聊天成员模型 (ChatMember)
```json
{
  "id": 789,
  "chat_id": 456,
  "user_id": 123,
  "role": "owner",
  "is_deleted": false,
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

## API端点

### 1. 消息管理

#### 1.1 发送消息
**POST** `/api/v1/messages`

**请求体**:
```json
{
  "chat_id": 456,
  "content": "Hello World",
  "type": "text",
  "reply_to": 789
}
```

**响应**:
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "id": 1001,
    "sender_id": 123,
    "chat_id": 456,
    "content": "Hello World",
    "type": "text",
    "reply_to": 789,
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

#### 1.2 获取聊天消息
**GET** `/api/v1/messages/chat/{chat_id}`

**查询参数**:
- `before` (可选): 时间戳，获取此时间之前的消息
- `limit` (可选): 返回消息数量，默认20，最大100

**示例**:
```
GET /api/v1/messages/chat/456?before=2024-01-15T10:30:00Z&limit=20
```

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 1001,
      "sender_id": 123,
      "content": "Hello World",
      "type": "text",
      "created_at": "2024-01-15T10:30:00Z",
      "sender": {...}
    }
  ]
}
```

#### 1.3 删除消息
**DELETE** `/api/v1/messages/{id}`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "消息删除成功"
  }
}
```

#### 1.4 标记消息为已读
**POST** `/api/v1/messages/{id}/read`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "消息已标记为已读"
  }
}
```

### 2. 聊天室管理

#### 2.1 创建私聊
**POST** `/api/v1/chats/private`

**请求体**:
```json
{
  "user_id": 789
}
```

**响应**:
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "id": 456,
    "name": "",
    "type": "private",
    "creator_id": 123,
    "created_at": "2024-01-15T10:00:00Z"
  }
}
```

#### 2.2 创建群聊
**POST** `/api/v1/chats/group`

**请求体**:
```json
{
  "name": "项目讨论群",
  "members": [123, 456, 789],
  "avatar": "https://example.com/group-avatar.jpg"
}
```

**响应**:
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "id": 457,
    "name": "项目讨论群",
    "type": "group",
    "creator_id": 123,
    "avatar": "https://example.com/group-avatar.jpg",
    "created_at": "2024-01-15T11:00:00Z"
  }
}
```

#### 2.3 获取聊天室详情
**GET** `/api/v1/chats/{id}`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 456,
    "name": "项目讨论群",
    "type": "group",
    "creator_id": 123,
    "avatar": "https://example.com/group-avatar.jpg",
    "created_at": "2024-01-15T10:00:00Z",
    "members": [...]
  }
}
```

#### 2.4 获取用户聊天列表
**GET** `/api/v1/chats`

**查询参数**:
- `page` (可选): 页码，默认1
- `page_size` (可选): 每页数量，默认20

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 456,
      "name": "项目讨论群",
      "type": "group",
      "last_message": {...},
      "unread_count": 5
    }
  ]
}
```

#### 2.5 添加聊天成员
**POST** `/api/v1/chats/{id}/members`

**请求体**:
```json
{
  "user_id": 999
}
```

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "成员添加成功"
  }
}
```

#### 2.6 移除聊天成员
**DELETE** `/api/v1/chats/{id}/members/{user_id}`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "成员移除成功"
  }
}
```

#### 2.7 离开聊天室
**POST** `/api/v1/chats/{id}/leave`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "已离开聊天室"
  }
}
```

#### 2.8 删除聊天会话
**DELETE** `/api/v1/chats/{id}/session`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "聊天会话已删除"
  }
}
```

### 3. 统计信息

#### 3.1 获取聊天室未读消息数
**GET** `/api/v1/stats/unread/{chat_id}`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "count": 5
  }
}
```

#### 3.2 获取总未读消息数
**GET** `/api/v1/stats/unread/total`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "count": 15
  }
}
```

## 错误码说明

| 状态码 | 描述 |
|--------|------|
| 400    | 请求参数错误 |
| 401    | 未授权访问 |
| 403    | 权限不足 |
| 404    | 资源不存在 |
| 409    | 冲突（如用户已存在） |
| 500    | 服务器内部错误 |

## 消息类型说明

| 类型   | 描述 |
|--------|------|
| text   | 文本消息 |
| image  | 图片消息 |
| file   | 文件消息 |

## 聊天室类型说明

| 类型    | 描述 |
|---------|------|
| private | 私聊，最多2人 |
| group   | 群聊，多人聊天 |

## 成员角色说明

| 角色  | 权限 |
|-------|------|
| owner | 群主，拥有所有权限 |
| admin | 管理员，可管理成员 |
| member| 普通成员 |

## 使用示例

### 创建私聊并发送消息

1. 创建私聊：
```bash
curl -X POST http://localhost:8080/api/v1/chats/private \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"user_id": 456}'
```

2. 发送消息：
```bash
curl -X POST http://localhost:8080/api/v1/messages \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "chat_id": 123,
    "content": "你好！",
    "type": "text"
  }'
```

### 创建群聊

```bash
curl -X POST http://localhost:8080/api/v1/chats/group \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "开发团队",
    "members": [456, 789, 101],
    "avatar": "https://example.com/team.jpg"
  }'
```

## WebSocket支持

消息服务支持WebSocket实时通信，连接地址：
```
ws://localhost:8080/api/v1/ws?token=<jwt-token>
```

WebSocket消息格式：
```json
{
  "type": "message",
  "data": {
    "chat_id": 123,
    "content": "Hello",
    "type": "text"
  }
}
```