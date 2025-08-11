# 课程服务 API 文档

## 概述
课程服务提供了管理课程、章节、课时以及学员报名等功能的API接口。

## 基础URL
```
http://localhost:8081/api/v1
```

## 认证方式
部分API需要认证，认证方式为JWT令牌，需要在请求头中添加：
```
Authorization: Bearer {token}
```

## API 端点

### 课程管理

#### 获取课程列表
- **路径**: `/courses`
- **方法**: `GET`
- **认证**: 不需要
- **参数**:
  - `page`: 页码，默认1
  - `pageSize`: 每页数量，默认10
  - `category_id`: 分类ID（可选）
  - `teacher_id`: 教师ID（可选）
  - `status`: 课程状态（可选，取值：draft, published, archived）
- **响应示例**:
```json
{
  "data": [
    {
      "id": 1,
      "title": "Go语言基础",
      "description": "Go语言入门课程",
      "cover_image": "https://example.com/cover.jpg",
      "price": 99.00,
      "original_price": 199.00,
      "category_id": 1,
      "teacher_id": 1001,
      "level": "初级",
      "duration": 360,
      "status": "published",
      "created_at": "2023-10-20T10:00:00Z",
      "updated_at": "2023-10-20T10:00:00Z",
      "deleted_at": null
    }
  ],
  "total": 10,
  "page": 1,
  "pageSize": 10
}
```

#### 获取课程详情
- **路径**: `/courses/{id}`
- **方法**: `GET`
- **认证**: 不需要
- **参数**:
  - `id`: 课程ID（路径参数）
- **响应示例**:
```json
{
  "data": {
    "id": 1,
    "title": "Go语言基础",
    "description": "Go语言入门课程",
    "cover_image": "https://example.com/cover.jpg",
    "price": 99.00,
    "original_price": 199.00,
    "category_id": 1,
    "teacher_id": 1001,
    "level": "初级",
    "duration": 360,
    "status": "published",
    "created_at": "2023-10-20T10:00:00Z",
    "updated_at": "2023-10-20T10:00:00Z",
    "deleted_at": null
  }
}
```

#### 创建课程
- **路径**: `/courses`
- **方法**: `POST`
- **认证**: 需要
- **请求体示例**:
```json
{
  "title": "Go语言基础",
  "description": "Go语言入门课程",
  "cover_image": "https://example.com/cover.jpg",
  "price": 99.00,
  "original_price": 199.00,
  "category_id": 1,
  "teacher_id": 1001,
  "level": "初级",
  "duration": 360,
  "status": "draft"
}
```
- **响应示例**:
```json
{
  "data": {
    "id": 1,
    "title": "Go语言基础",
    "description": "Go语言入门课程",
    "cover_image": "https://example.com/cover.jpg",
    "price": 99.00,
    "original_price": 199.00,
    "category_id": 1,
    "teacher_id": 1001,
    "level": "初级",
    "duration": 360,
    "status": "draft",
    "created_at": "2023-10-20T10:00:00Z",
    "updated_at": "2023-10-20T10:00:00Z",
    "deleted_at": null
  }
}
```

#### 更新课程
- **路径**: `/courses/{id}`
- **方法**: `PUT`
- **认证**: 需要
- **参数**:
  - `id`: 课程ID（路径参数）
- **请求体示例**:
```json
{
  "title": "Go语言基础（更新版）",
  "description": "Go语言入门课程",
  "cover_image": "https://example.com/cover.jpg",
  "price": 89.00,
  "original_price": 199.00,
  "category_id": 1,
  "teacher_id": 1001,
  "level": "初级",
  "duration": 360,
  "status": "published"
}
```
- **响应示例**:
```json
{
  "data": {
    "id": 1,
    "title": "Go语言基础（更新版）",
    "description": "Go语言入门课程",
    "cover_image": "https://example.com/cover.jpg",
    "price": 89.00,
    "original_price": 199.00,
    "category_id": 1,
    "teacher_id": 1001,
    "level": "初级",
    "duration": 360,
    "status": "published",
    "created_at": "2023-10-20T10:00:00Z",
    "updated_at": "2023-10-21T10:00:00Z",
    "deleted_at": null
  }
}
```

#### 删除课程
- **路径**: `/courses/{id}`
- **方法**: `DELETE`
- **认证**: 需要
- **参数**:
  - `id`: 课程ID（路径参数）
- **响应示例**:
```json
{
  "message": "Course deleted successfully"
}
```

### 章节管理

#### 获取课程章节
- **路径**: `/courses/{id}/chapters`
- **方法**: `GET`
- **认证**: 不需要
- **参数**:
  - `id`: 课程ID（路径参数）
- **响应示例**:
```json
{
  "data": [
    {
      "id": 1,
      "course_id": 1,
      "title": "第一章：Go语言简介",
      "description": "Go语言的历史和特点",
      "sort_order": 1,
      "created_at": "2023-10-20T10:00:00Z",
      "updated_at": "2023-10-20T10:00:00Z",
      "deleted_at": null
    }
  ]
}
```

### 课时管理

#### 获取章节课时
- **路径**: `/api/v1/courses/{id}/chapters/{id}/lessons`
- **方法**: `GET`
- **认证**: 不需要
- **参数**:
  - `id`: 章节ID（路径参数）
- **响应示例**:
```json
{
  "data": [
    {
      "id": 1,
      "chapter_id": 1,
      "title": "1.1 Go语言的起源",
      "description": "Go语言的诞生背景和设计理念",
      "video_url": "https://example.com/video1.mp4",
      "duration": 600,
      "sort_order": 1,
      "is_free": true,
      "created_at": "2023-10-20T10:00:00Z",
      "updated_at": "2023-10-20T10:00:00Z",
      "deleted_at": null
    }
  ]
}
```

### 学员报名

#### 报名课程
- **路径**: `/api/v1/courses/{id}/enroll`
- **方法**: `POST`
- **认证**: 需要
- **参数**:
  - `id`: 课程ID（路径参数）
- **请求体示例**:
```json
{
  "order_id": 10001
}
```
- **响应示例**:
```json
{
  "data": {
    "id": 1,
    "user_id": 10001,
    "course_id": 1,
    "order_id": 10001,
    "status": "active",
    "expires_at": "2024-10-20T10:00:00Z",
    "created_at": "2023-10-20T10:00:00Z",
    "updated_at": "2023-10-20T10:00:00Z",
    "deleted_at": null
  }
}
```

#### 获取学员已报名课程
- **路径**: `/api/v1/courses/user/enrollments`
- **方法**: `GET`
- **认证**: 需要
- **参数**:
  - `page`: 页码，默认1
  - `pageSize`: 每页数量，默认10
- **响应示例**:
```json
{
  "data": [
    {
      "id": 1,
      "user_id": 10001,
      "course_id": 1,
      "order_id": 10001,
      "status": "active",
      "expires_at": "2024-10-20T10:00:00Z",
      "created_at": "2023-10-20T10:00:00Z",
      "updated_at": "2023-10-20T10:00:00Z",
      "deleted_at": null,
      "course": {
        "id": 1,
        "title": "Go语言基础",
        "cover_image": "https://example.com/cover.jpg"
      }
    }
  ],
  "total": 5,
  "page": 1,
  "pageSize": 10
}
```

## 错误码说明
| 状态码 | 说明 |
|--------|------|
| 200 | 成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 401 | 未认证 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

---
最后更新时间：2023-10-25