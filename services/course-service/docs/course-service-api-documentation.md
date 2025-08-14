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
      "detail": "本课程将带你从零开始学习Go语言，包括基础语法、并发编程、Web开发等核心内容。适合编程初学者和想要学习Go语言的开发者。",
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
    "detail": "本课程将带你从零开始学习Go语言，包括基础语法、并发编程、Web开发等核心内容。适合编程初学者和想要学习Go语言的开发者。",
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
  "detail": "本课程将带你从零开始学习Go语言，包括基础语法、并发编程、Web开发等核心内容。适合编程初学者和想要学习Go语言的开发者。",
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
  "detail": "本课程将带你从零开始学习Go语言，包括基础语法、并发编程、Web开发等核心内容。适合编程初学者和想要学习Go语言的开发者。",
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
- **路径**: `/chapters/{id}/lessons`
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
      "type": "video",
      "video_url": "https://example.com/video1.mp4",
      "document_url": null,
      "content": null,
      "duration": 600,
      "sort_order": 1,
      "is_free": true,
      "created_at": "2023-10-20T10:00:00Z",
      "updated_at": "2023-10-20T10:00:00Z",
      "deleted_at": null
    },
    {
      "id": 2,
      "chapter_id": 1,
      "title": "1.2 Go语言文档资料",
      "description": "Go语言官方文档和学习资料",
      "type": "document",
      "video_url": null,
      "document_url": "https://example.com/docs/go-guide.pdf",
      "content": "本章节包含Go语言的官方文档链接和学习指南",
      "duration": 0,
      "sort_order": 2,
      "is_free": true,
      "created_at": "2023-10-20T10:00:00Z",
      "updated_at": "2023-10-20T10:00:00Z",
      "deleted_at": null
    },
    {
      "id": 3,
      "chapter_id": 1,
      "title": "1.3 Go语言基础测验",
      "description": "测试对Go语言基础知识的掌握",
      "type": "quiz",
      "video_url": null,
      "document_url": null,
      "content": "{\n  \"questions\": [\n    {\n      \"question\": \"Go语言是由哪家公司开发的？\",\n      \"options\": [\"Google\", \"Microsoft\", \"Apple\", \"Facebook\"],\n      \"answer\": \"Google\"\n    }\n  ]\n}",
      "duration": 30,
      "sort_order": 3,
      "is_free": false,
      "created_at": "2023-10-20T10:00:00Z",
      "updated_at": "2023-10-20T10:00:00Z",
      "deleted_at": null
    }
  ]
}

#### 创建课时
- **路径**: `/chapters/{chapterId}/lessons`
- **方法**: `POST`
- **认证**: 需要
- **参数**:
  - `chapterId`: 章节ID（路径参数）
- **请求体示例**:
```json
{
  "title": "1.4 Go语言环境搭建",
  "description": "如何安装和配置Go开发环境",
  "type": "video",
  "video_url": "https://example.com/video4.mp4",
  "document_url": null,
  "content": null,
  "duration": 900,
  "sort_order": 4,
  "is_free": true
}
```
- **响应示例**:
```json
{
  "data": {
    "id": 4,
    "chapter_id": 1,
    "title": "1.4 Go语言环境搭建",
    "description": "如何安装和配置Go开发环境",
    "type": "video",
    "video_url": "https://example.com/video4.mp4",
    "document_url": null,
    "content": null,
    "duration": 900,
    "sort_order": 4,
    "is_free": true,
    "created_at": "2023-10-20T10:00:00Z",
    "updated_at": "2023-10-20T10:00:00Z",
    "deleted_at": null
  }
}
```

#### 更新课时
- **路径**: `/chapters/{chapterId}/lessons/{lessonId}`
- **方法**: `PUT`
- **认证**: 需要
- **参数**:
  - `chapterId`: 章节ID（路径参数）
  - `lessonId`: 课时ID（路径参数）
- **请求体示例**:
```json
{
  "title": "1.4 Go语言环境搭建（更新版）",
  "description": "详细讲解如何安装和配置Go开发环境",
  "type": "video",
  "video_url": "https://example.com/video4-updated.mp4",
  "document_url": null,
  "content": null,
  "duration": 1200,
  "sort_order": 4,
  "is_free": true
}
```
- **响应示例**:
```json
{
  "data": {
    "id": 4,
    "chapter_id": 1,
    "title": "1.4 Go语言环境搭建（更新版）",
    "description": "详细讲解如何安装和配置Go开发环境",
    "type": "video",
    "video_url": "https://example.com/video4-updated.mp4",
    "document_url": null,
    "content": null,
    "duration": 1200,
    "sort_order": 4,
    "is_free": true,
    "created_at": "2023-10-20T10:00:00Z",
    "updated_at": "2023-10-21T10:00:00Z",
    "deleted_at": null
  }
}
```

#### 删除课时
- **路径**: `/chapters/{chapterId}/lessons/{lessonId}`
- **方法**: `DELETE`
- **认证**: 需要
- **参数**:
  - `chapterId`: 章节ID（路径参数）
  - `lessonId`: 课时ID（路径参数）
- **响应示例**:
```json
{
  "message": "Lesson deleted successfully"
}
```

### 章节管理

#### 创建章节
- **路径**: `/courses/{courseId}/chapters`
- **方法**: `POST`
- **认证**: 需要
- **参数**:
  - `courseId`: 课程ID（路径参数）
- **请求体示例**:
```json
{
  "title": "第二章：Go语言基础语法",
  "description": "变量、常量、数据类型等基础知识",
  "sort_order": 2
}
```
- **响应示例**:
```json
{
  "data": {
    "id": 2,
    "course_id": 1,
    "title": "第二章：Go语言基础语法",
    "description": "变量、常量、数据类型等基础知识",
    "sort_order": 2,
    "created_at": "2023-10-20T10:00:00Z",
    "updated_at": "2023-10-20T10:00:00Z",
    "deleted_at": null
  }
}
```

#### 更新章节
- **路径**: `/courses/{courseId}/chapters/{chapterId}`
- **方法**: `PUT`
- **认证**: 需要
- **参数**:
  - `courseId`: 课程ID（路径参数）
  - `chapterId`: 章节ID（路径参数）
- **请求体示例**:
```json
{
  "title": "第二章：Go语言基础语法（更新版）",
  "description": "详细讲解变量、常量、数据类型等基础知识",
  "sort_order": 2
}
```
- **响应示例**:
```json
{
  "data": {
    "id": 2,
    "course_id": 1,
    "title": "第二章：Go语言基础语法（更新版）",
    "description": "详细讲解变量、常量、数据类型等基础知识",
    "sort_order": 2,
    "created_at": "2023-10-20T10:00:00Z",
    "updated_at": "2023-10-21T10:00:00Z",
    "deleted_at": null
  }
}
```

#### 删除章节
- **路径**: `/courses/{courseId}/chapters/{chapterId}`
- **方法**: `DELETE`
- **认证**: 需要
- **参数**:
  - `courseId`: 课程ID（路径参数）
  - `chapterId`: 章节ID（路径参数）
- **响应示例**:
```json
{
  "message": "Chapter deleted successfully"
}
```

### 学员报名

#### 报名课程
- **路径**: `/courses/{id}/enroll`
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
- **路径**: `/user/enrollments`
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
最后更新时间：2024-01-15