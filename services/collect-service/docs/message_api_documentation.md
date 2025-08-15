# 消息服务API文档

## 基础信息
- **Base URL**: `http://localhost:8080/api/v1`
- **认证方式**: JWT Token (Header: `Authorization: Bearer <token>`)
- **响应格式**: JSON
- **编码**: UTF-8

## 认证中间件
所有API都需要认证，认证信息通过HTTP Header传递：
```
Authorization: Bearer <jwt_token>
```

## 消息相关接口

### 发送消息
**POST** `/collects`

发送一条新消息到指定聊天室。

#### 请求参数
```json
{
  "chat_id": 123,
  "content": "Hello, World!",
  "type": "text"
}
```

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "id": 1,
    "chat_id": 123,
    "sender_id": 1,
    "content": "Hello, World!",
    "type": "text",
    "created_at": "2024-01-20T10:30:00Z"
  }
}
```

### 获取聊天消息
**GET** `/collects/chat/{chat_id}`

获取指定聊天室的历史消息，支持分页。

#### 查询参数
- `before` (可选): 获取此时间之前的消息，ISO 8601格式
- `limit` (可选): 每页消息数量，默认20，最大100

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": [
    {
      "id": 3,
      "chat_id": 123,
      "sender_id": 2,
      "content": "你好！",
      "type": "text",
      "created_at": "2024-01-20T10:35:00Z",
      "is_read": true
    },
    {
      "id": 2,
      "chat_id": 123,
      "sender_id": 1,
      "content": "Hello",
      "type": "text",
      "created_at": "2024-01-20T10:32:00Z",
      "is_read": true
    }
  ]
}
```

### 删除消息
**DELETE** `/collects/{id}`

删除指定消息（仅消息发送者可删除）。

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "collect": "消息删除成功"
  }
}
```

### 标记消息已读
**POST** `/collects/{id}/read`

标记指定消息为已读状态。

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "collect": "标记已读成功"
  }
}
```

## 聊天室相关接口

### 创建私聊
**POST** `/chats/private`

创建两人私聊会话。

#### 请求参数
```json
{
  "user_id": 2
}
```

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "id": 1,
    "name": "User1和User2的聊天",
    "type": "private",
    "description": "",
    "created_by": 1,
    "created_at": "2024-01-20T10:30:00Z"
  }
}
```

### 创建群聊
**POST** `/chats/group`

创建多人群聊会话。

#### 请求参数
```json
{
  "name": "项目讨论群",
  "description": "讨论项目相关事宜",
  "member_ids": [2, 3, 4]
}
```

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "id": 2,
    "name": "项目讨论群",
    "type": "group",
    "description": "讨论项目相关事宜",
    "created_by": 1,
    "created_at": "2024-01-20T10:30:00Z"
  }
}
```

### 获取聊天室详情
**GET** `/chats/{id}`

获取指定聊天室的详细信息。

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "id": 1,
    "name": "项目讨论群",
    "type": "group",
    "description": "讨论项目相关事宜",
    "created_by": 1,
    "created_at": "2024-01-20T10:30:00Z",
    "members": [
      {
        "id": 1,
        "username": "user1",
        "nickname": "张三",
        "role": "admin"
      },
      {
        "id": 2,
        "username": "user2",
        "nickname": "李四",
        "role": "member"
      }
    ]
  }
}
```

### 获取用户聊天列表
**GET** `/chats`

获取当前用户的所有聊天会话列表，支持分页。

#### 查询参数
- `page` (可选): 页码，默认1
- `pageSize` (可选): 每页数量，默认10

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "chats": [
      {
        "id": 1,
        "name": "项目讨论群",
        "type": "group",
        "last_collect": "大家好",
        "last_collect_time": "2024-01-20T10:35:00Z",
        "unread_count": 3
      },
      {
        "id": 2,
        "name": "User1和User2的聊天",
        "type": "private",
        "last_collect": "你好",
        "last_collect_time": "2024-01-20T10:32:00Z",
        "unread_count": 0
      }
    ],
    "total": 2,
    "page": 1,
    "pageSize": 10
  }
}
```

### 添加聊天成员
**POST** `/chats/{id}/members`

向群聊添加新成员（仅群管理员可操作）。

#### 请求参数
```json
{
  "user_id": 5
}
```

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "collect": "添加成员成功"
  }
}
```

### 移除聊天成员
**DELETE** `/chats/{id}/members/{user_id}`

从群聊移除成员（仅群管理员可操作）。

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "collect": "移除成员成功"
  }
}
```

### 离开聊天室
**POST** `/chats/{id}/leave`

用户主动离开聊天室。

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "collect": "离开聊天室成功"
  }
}
```

### 删除聊天会话
**DELETE** `/chats/{id}/session`

用户删除聊天会话（删除者无法查看历史消息，其他人不受影响）。

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "collect": "删除会话成功"
  }
}
```

## 统计相关接口

### 获取未读消息数量
**GET** `/stats/unread/{chat_id}`

获取指定聊天室的未读消息数量。

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "unread_count": 5
  }
}
```

### 获取总未读消息数量
**GET** `/stats/unread/total`

获取用户所有聊天室的总未读消息数量。

#### 响应示例
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "total_unread_count": 12
  }
}
```

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 400 | 请求参数错误 |
| 401 | 未授权访问 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 使用示例

### 创建私聊并发送消息
```bash
# 1. 创建私聊
curl -X POST http://localhost:8080/api/v1/chats/private \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"user_id": 2}'

# 2. 发送消息
curl -X POST http://localhost:8080/api/v1/collects \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"chat_id": 1, "content": "你好！", "type": "text"}'

# 3. 获取消息列表
curl -X GET http://localhost:8080/api/v1/collects/chat/1 \
  -H "Authorization: Bearer <token>"
```

### 创建群聊
```bash
# 创建群聊并添加成员
curl -X POST http://localhost:8080/api/v1/chats/group \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "项目讨论群",
    "description": "讨论项目相关事宜",
    "member_ids": [2, 3, 4]
  }'
```