# 通知服务 API 文档

## 概述
通知服务提供了用户通知的创建、获取、标记已读等功能，支持多种通知类型。

## 基础路径
所有API路径前缀：`/api/v1`

## 认证
除健康检查接口外，所有接口需要JWT认证，在请求头中添加：`Authorization: Bearer {token}`

## API 列表

### 健康检查
- **路径**: `/health`
- **方法**: `GET`
- **描述**: 检查服务是否健康
- **无需认证**
- **响应示例**:
  ```json
  {
    "status": "ok",
    "message": "Service is healthy"
  }
  ```

### 通知管理

#### 1. 获取用户通知列表
- **路径**: `/notifications`
- **方法**: `GET`
- **描述**: 获取当前用户的通知列表，支持分页
- **查询参数**:
  - `page`: 页码，默认为1
  - `pageSize`: 每页数量，默认为10
  - `type`: 通知类型，可选
  - `read`: 是否已读，可选 (true/false)
- **响应示例**:
  ```json
  {
    "total": 100,
    "page": 1,
    "pageSize": 10,
    "list": [
      {
        "id": 1,
        "userId": 1001,
        "title": "系统通知",
        "content": "您的账号已成功注册",
        "type": 1,
        "relatedId": "",
        "isRead": false,
        "createdAt": "2024-12-21T10:00:00Z"
      }
    ]
  }
  ```

#### 2. 获取通知详情
- **路径**: `/notifications/{id}`
- **方法**: `GET`
- **描述**: 获取通知的详细信息
- **路径参数**:
  - `id`: 通知ID
- **响应示例**:
  ```json
  {
    "id": 1,
    "userId": 1001,
    "title": "系统通知",
    "content": "您的账号已成功注册",
    "type": 1,
    "relatedId": "",
    "isRead": false,
    "createdAt": "2024-12-21T10:00:00Z"
  }
  ```

#### 3. 标记通知为已读
- **路径**: `/notifications/{id}/read`
- **方法**: `PUT`
- **描述**: 标记指定通知为已读
- **路径参数**:
  - `id`: 通知ID
- **响应示例**:
  ```json
  {
    "success": true,
    "message": "Notification marked as read"
  }
  ```

#### 4. 标记所有通知为已读
- **路径**: `/notifications/read-all`
- **方法**: `PUT`
- **描述**: 标记当前用户的所有通知为已读
- **响应示例**:
  ```json
  {
    "success": true,
    "count": 10,
    "message": "All notifications marked as read"
  }
  ```

#### 5. 删除通知
- **路径**: `/notifications/{id}`
- **方法**: `DELETE`
- **描述**: 删除指定通知
- **路径参数**:
  - `id`: 通知ID
- **响应示例**:
  ```json
  {
    "success": true,
    "message": "Notification deleted"
  }
  ```

## 通知类型
| 类型值 | 描述 |
|-------|------|
| 1 | 系统通知 |
| 2 | 活动通知 |
| 3 | 消息通知 |
| 4 | 提醒通知 |
| 5 | 警告通知 |
| 6 | 其他通知 |