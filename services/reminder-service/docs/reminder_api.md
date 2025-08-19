# 日程服务 API 文档

## 概述
日程服务提供了完整的日程管理功能，包括创建、更新、删除日程，管理参与者，处理附件，以及支持重复日程等功能。

## 基础信息
- **Base URL**: `http://localhost:8089/api/v1`
- **认证方式**: JWT Token
- **数据格式**: JSON

## 数据模型

### 日程对象 (Reminder)
```json
{
  "id": 1,
  "title": "团队会议",
  "description": "每周一团队例会",
  "start_time": "2024-01-15T09:00:00Z",
  "end_time": "2024-01-15T10:00:00Z",
  "all_day": false,
  "repeat_type": "weekly",
  "repeat_interval": 1,
  "repeat_end_date": "2024-12-31",
  "reminder_time": "2024-01-15T08:30:00Z",
  "reminder_type": "push",
  "status": "active",
  "created_by": 1,
  "location": "会议室A",
  "color": "#3B82F6",
  "priority": "high",
  "created_at": "2024-01-10T10:00:00Z",
  "updated_at": "2024-01-10T10:00:00Z",
  "participants": [...],
  "attachments": [...]
}
```

### 参与者对象 (Participant)
```json
{
  "id": 1,
  "user_id": 2,
  "role": "attendee",
  "status": "accepted",
  "response_note": "我会准时参加",
  "created_at": "2024-01-10T10:00:00Z",
  "updated_at": "2024-01-10T10:00:00Z"
}
```

### 附件对象 (Attachment)
```json
{
  "id": 1,
  "file_name": "会议议程.pdf",
  "file_url": "https://example.com/files/meeting-agenda.pdf",
  "file_size": 102400,
  "file_type": "application/pdf",
  "uploaded_by": 1,
  "created_at": "2024-01-10T10:00:00Z"
}
```

## API 端点

### 日程管理

#### 1. 创建日程
**POST** `/api/v1/reminders`

**请求体:**
```json
{
  "title": "项目启动会议",
  "description": "讨论新项目的技术架构",
  "start_time": "2024-01-15T09:00:00Z",
  "end_time": "2024-01-15T10:30:00Z",
  "all_day": false,
  "repeat_type": "none",
  "reminder_time": "2024-01-15T08:45:00Z",
  "location": "会议室A",
  "priority": "high",
  "participant_ids": [2, 3],
  "attachments": [
    {
      "file_name": "项目计划.pdf",
      "file_url": "https://example.com/files/project-plan.pdf",
      "file_size": 204800,
      "file_type": "application/pdf"
    }
  ]
}
```

**响应:**
```json
{
  "code": 200,
  "message": "创建成功",
  "data": {
    "id": 1,
    "title": "项目启动会议",
    ...
  }
}
```

#### 2. 获取日程列表
**GET** `/api/v1/reminders`

**查询参数:**
- `start_time` (必填): 开始时间 (RFC3339格式)
- `end_time` (必填): 结束时间 (RFC3339格式)
- `status`: 状态 (active, completed, cancelled)
- `priority`: 优先级 (low, medium, high, urgent)
- `created_by`: 创建者ID
- `participant`: 参与者ID
- `page`: 页码 (默认: 1)
- `page_size`: 每页数量 (默认: 10, 最大: 100)

**响应:**
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "total": 25,
    "list": [...]
  }
}
```

#### 3. 获取日程详情
**GET** `/api/v1/reminders/{id}`

**响应:**
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "id": 1,
    "title": "项目启动会议",
    ...
  }
}
```

#### 4. 更新日程
**PUT** `/api/v1/reminders/{id}`

**请求体:**
```json
{
  "title": "项目启动会议（更新）",
  "description": "讨论新项目的技术架构（更新）",
  "start_time": "2024-01-15T09:30:00Z",
  "end_time": "2024-01-15T11:00:00Z",
  "status": "active"
}
```

#### 5. 删除日程
**DELETE** `/api/v1/reminders/{id}`

**响应:**
```json
{
  "code": 200,
  "message": "删除成功"
}
```

#### 6. 获取日期范围内的日程
**GET** `/api/v1/reminders/range`

**查询参数:**
- `start_time` (必填): 开始时间
- `end_time` (必填): 结束时间

### 参与者管理

#### 1. 添加参与者
**POST** `/api/v1/reminders/{id}/participants`

**请求体:**
```json
{
  "user_id": 2,
  "role": "attendee"
}
```

#### 2. 更新参与者状态
**PUT** `/api/v1/reminders/{id}/participants/{user_id}`

**请求体:**
```json
{
  "status": "accepted",
  "response_note": "我会准时参加"
}
```

#### 3. 移除参与者
**DELETE** `/api/v1/reminders/{id}/participants/{user_id}`

### 附件管理

#### 1. 添加附件
**POST** `/api/v1/reminders/{id}/attachments`

**请求体:**
```json
{
  "file_name": "会议记录.pdf",
  "file_url": "https://example.com/files/meeting-notes.pdf",
  "file_size": 102400,
  "file_type": "application/pdf"
}
```

#### 2. 移除附件
**DELETE** `/api/v1/reminders/{id}/attachments/{attachment_id}`

## 重复日程

### 支持类型
- `none`: 不重复
- `daily`: 每日重复
- `weekly`: 每周重复
- `monthly`: 每月重复
- `yearly`: 每年重复

### 示例：创建每周重复日程
```json
{
  "title": "每周例会",
  "description": "团队每周例会",
  "start_time": "2024-01-15T09:00:00Z",
  "end_time": "2024-01-15T10:00:00Z",
  "repeat_type": "weekly",
  "repeat_interval": 1,
  "repeat_end_date": "2024-12-31"
}
```

## 错误处理

### 错误响应格式
```json
{
  "code": 400,
  "message": "参数验证失败",
  "error": "end_time must be after start_time"
}
```

### 常见错误码
- `400`: 参数错误
- `401`: 未认证
- `403`: 无权限
- `404`: 资源不存在
- `500`: 服务器内部错误

## 认证

所有API都需要在请求头中包含JWT Token：
```
Authorization: Bearer <your-jwt-token>
```

## 时间格式

所有时间字段都使用RFC3339格式：
```
2024-01-15T09:00:00Z
```

## 分页

列表接口支持分页参数：
- `page`: 页码，从1开始
- `page_size`: 每页数量，默认10，最大100