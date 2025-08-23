# Notice Service API 接口文档

## 服务概述
Notice Service 是一个微服务，负责处理系统中的所有通知相关功能，包括创建、查询、管理通知等。

## 基础信息
- **服务名称**: notice-service
- **服务端口**: 8093
- **API版本**: v1
- **基础路径**: `/api/v1`

## 认证方式
所有需要认证的接口都需要在请求头中包含JWT Token：
```
Authorization: Bearer <your-jwt-token>
```

## API接口列表

### 1. 健康检查

#### GET /health
检查服务健康状态

**请求参数**: 无

**响应示例**:
```json
{
  "status": "ok",
  "timestamp": "2025-08-23T11:00:00Z",
  "version": "1.0.0",
  "service": "notice-service"
}
```

### 2. 通知管理

#### POST /api/v1/notifications
创建新的通知

**认证**: 需要JWT认证

**请求参数**:
```json
{
  "user_id": 1,
  "target_user_id": 101,
  "title": "来自用户的咨询",
  "content": "联系方式:message-咨询科目:数学-咨询内容:我想咨询一下数学课程的具体安排",
  "type": "course",
  "target_id": 101,
  "target_type": "teacher"
}
```

**字段说明**:
- `user_id` (uint, 必填): 发送通知的用户ID
- `target_user_id` (uint, 必填): 接收通知的用户ID
- `title` (string, 必填, 最大255字符): 通知标题
- `content` (string, 必填): 通知内容
- `type` (string, 必填): 通知类型，支持的值见下方
- `target_id` (uint, 必填): 相关目标的ID
- `target_type` (string, 必填, 最大50字符): 相关目标的类型

**支持的通知类型**:
- `system`: 系统通知
- `activity`: 活动通知
- `course`: 课程通知
- `comment`: 评论通知
- `like`: 点赞通知
- `collect`: 收藏通知
- `follow`: 关注通知
- `block`: 屏蔽通知
- `comment_reply`: 评论回复通知
- `like_reply`: 点赞回复通知

**响应示例**:
```json
{
  "code": 201,
  "notice": "success",
  "data": {
    "success": true,
    "message": "通知发送成功",
    "data": {
      "id": 1,
      "created_at": "2025-08-23T11:00:00Z"
    }
  }
}
```

**错误响应**:
```json
{
  "code": 400,
  "notice": "参数验证失败",
  "data": {
    "error": "具体错误信息"
  }
}
```

#### GET /api/v1/notifications
获取用户通知列表

**认证**: 需要JWT认证

**查询参数**:
- `page` (int, 可选): 页码，默认为1
- `page_size` (int, 可选): 每页数量，默认为10，最大100
- `type` (string, 可选): 通知类型过滤
- `read` (bool, 可选): 是否已读过滤

**查询逻辑**:
该接口会返回两种类型的通知：
1. **全局通知**: `target_user_id = 0` 的通知，所有人可见
2. **用户专属通知**: `target_user_id = 当前登录用户ID` 的通知，专门发给当前用户

**响应示例**:
```json
{
  "code": 200,
  "notice": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "user_id": 1,
        "target_user_id": 0,
        "title": "系统维护通知",
        "content": "系统将于今晚进行维护升级",
        "type": "system",
        "target_id": 0,
        "target_type": "system",
        "is_read": false,
        "created_at": "2025-08-23T11:00:00Z",
        "updated_at": "2025-08-23T11:00:00Z"
      },
      {
        "id": 2,
        "user_id": 1,
        "target_user_id": 101,
        "title": "来自用户的咨询",
        "content": "联系方式:message-咨询科目:数学-咨询内容:我想咨询一下数学课程的具体安排",
        "type": "course",
        "target_id": 101,
        "target_type": "teacher",
        "is_read": false,
        "created_at": "2025-08-23T11:00:00Z",
        "updated_at": "2025-08-23T11:00:00Z"
      }
    ],
    "total": 2,
    "page": 1,
    "page_size": 10
  }
}
```

#### GET /api/v1/notifications/:id
获取通知详情

**认证**: 需要JWT认证

**路径参数**:
- `id` (uint): 通知ID

**响应示例**:
```json
{
  "code": 200,
  "notice": "success",
  "data": {
    "id": 1,
    "user_id": 1,
    "target_user_id": 101,
    "title": "来自用户的咨询",
    "content": "联系方式:message-咨询科目:数学-咨询内容:我想咨询一下数学课程的具体安排",
    "type": "course",
    "target_id": 101,
    "target_type": "teacher",
    "is_read": false,
    "created_at": "2025-08-23T11:00:00Z",
    "updated_at": "2025-08-23T11:00:00Z"
  }
}
```

#### PUT /api/v1/notifications/:id/read
标记通知为已读

**认证**: 需要JWT认证

**路径参数**:
- `id` (uint): 通知ID

**响应示例**:
```json
{
  "code": 200,
  "notice": "success",
  "data": {
    "success": true,
    "message": "通知已标记为已读"
  }
}
```

#### POST /api/v1/notifications/batch-read
批量标记通知为已读

**认证**: 需要JWT认证

**请求参数**:
```json
{
  "ids": [1, 2, 3]
}
```

**响应示例**:
```json
{
  "code": 200,
  "notice": "success",
  "data": {
    "notice": "通知已批量标记为已读",
    "count": 3
  }
}
```

#### DELETE /api/v1/notifications/:id
删除通知

**认证**: 需要JWT认证

**路径参数**:
- `id` (uint): 通知ID

**响应示例**:
```json
{
  "code": 200,
  "notice": "success",
  "data": {
    "success": true,
    "message": "通知已删除"
  }
}
```

#### GET /api/v1/notifications/unread-count
获取用户未读通知数量

**认证**: 需要JWT认证

**响应示例**:
```json
{
  "code": 200,
  "notice": "success",
  "data": {
    "count": 5
  }
}
```

## 联系老师功能

### 业务场景
当用户想要联系老师时，系统会创建一个类型为 `course` 的通知，目标类型为 `teacher`。

### 消息内容格式
```
联系方式:{联系方式}-咨询科目:{咨询科目}-咨询内容:{咨询内容}
```

**示例**:
```
联系方式:message-咨询科目:数学-咨询内容:我想咨询一下数学课程的具体安排
```

### 请求示例
```json
{
  "user_id": 1,
  "target_user_id": 101,
  "title": "来自用户的咨询",
  "content": "联系方式:message-咨询科目:数学-咨询内容:我想咨询一下数学课程的具体安排",
  "type": "course",
  "target_id": 101,
  "target_type": "teacher"
}
```

## 错误处理

### HTTP状态码
- `200`: 请求成功
- `201`: 创建成功
- `400`: 请求参数错误
- `401`: 未授权访问
- `403`: 禁止访问
- `404`: 资源不存在
- `500`: 服务器内部错误

### 标准错误响应格式
```json
{
  "code": 400,
  "notice": "错误描述",
  "data": {
    "error": "具体错误信息"
  }
}
```

### 常见错误类型
- `ErrUserIDRequired`: 用户ID必填
- `ErrTargetUserIDRequired`: 目标用户ID必填
- `ErrTitleRequired`: 标题必填
- `ErrContentRequired`: 内容必填
- `ErrTypeRequired`: 类型必填
- `ErrInvalidType`: 无效的通知类型
- `ErrTargetIDRequired`: 目标ID必填
- `ErrTargetTypeRequired`: 目标类型必填

## 数据模型

### Notification 模型
```go
type Notification struct {
    ID           uint             `gorm:"primarykey" json:"id"`
    UserID       uint             `gorm:"index:idx_user_id" json:"user_id"`
    TargetUserID uint             `gorm:"index:idx_target_user_id;default:0" json:"target_user_id"`
    Title        string           `gorm:"size:255;not null" json:"title"`
    Content      string           `gorm:"type:text;not null" json:"content"`
    Type         NotificationType `gorm:"size:20;not null" json:"type"`
    TargetID     uint             `gorm:"index:idx_target" json:"target_id"`
    TargetType   string           `gorm:"size:50;index:idx_target" json:"target_type"`
    IsRead       bool             `gorm:"default:false;index:idx_is_read" json:"is_read"`
    CreatedAt    time.Time        `json:"created_at"`
    UpdatedAt    time.Time        `json:"updated_at"`
    DeletedAt    gorm.DeletedAt   `gorm:"index" json:"deleted_at,omitempty"`
}
```

## 测试

### 测试页面
项目根目录下提供了 `test_notice_api.html` 测试页面，可以用于测试通知API功能。

### 测试步骤
1. 启动notice-service服务
2. 在浏览器中打开测试页面
3. 填写测试数据
4. 点击"发送通知"按钮
5. 查看API响应结果

## 部署说明

### 环境要求
- Go 1.19+
- MySQL 8.0+
- Redis 6.0+

### 启动命令
```bash
cd services/notice-service
go run cmd/http/main.go
```

### 配置文件
配置文件位于 `configs/config.yaml`，包含数据库、Redis、JWT等配置信息。

## 注意事项
1. 所有需要认证的接口都必须包含有效的JWT Token
2. 用户只能操作属于自己的通知
3. 通知类型必须使用预定义的有效值
4. 字段长度限制必须遵守数据库约束
5. 联系老师功能使用特定的消息格式，便于后续解析和处理
