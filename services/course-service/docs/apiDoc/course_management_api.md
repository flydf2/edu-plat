# 课程管理 API 文档

## 1. 概述

本文档描述了课程服务的API接口，包括课程、章节、课时的管理，以及相关的学习数据统计和分析功能。所有API接口都遵循RESTful设计原则，以`/api/v1`为基础路径。

## 2. 认证方式

- **公开接口**：无需认证
- **外部API**：无需认证，但教师ID固定为1
- **受保护接口**：需要JWT认证，通过`Authorization`请求头传递token
- **仪表板接口**：需要JWT认证

## 3. 基础路径

所有API接口的基础路径为：`/api/v1`

## 4. API接口列表

### 4.1 公开路由（无需认证）

| 方法 | 路径 | 描述 | 模块 |
|------|------|------|------|
| GET | `/courses` | 获取课程列表 | 课程管理 |
| GET | `/courses/:id` | 获取课程详情 | 课程管理 |
| GET | `/courses/:id/chapters` | 获取课程章节 | 章节管理 |
| GET | `/courses/chapters/:id/lessons` | 获取章节下的课时 | 课时管理 |
| GET | `/courses/date-range` | 按日期范围查询课程 | 课程管理 |
| GET | `/courses/recommended` | 获取推荐课程 | 课程推荐 |
| GET | `/courses/teachers/:teacher_id/students` | 获取指定老师所有课程的学生信息 | 教师管理 |
| GET | `/courses/teachers/:teacher_id/revenue` | 获取教师收入 | 教师管理 |
| GET | `/courses/teachers/stats` | 获取教师统计相关信息 | 教师管理 |
| GET | `/courses/teachers/:teacher_id/stats` | 获取教师详细统计 | 教师管理 |
| GET | `/courses/teachers/:teacher_id/similar` | 获取相似教师 | 教师管理 |
| GET | `/courses/:id/analytics/progress` | 获取课程学习进度分析 | 课程分析 |
| GET | `/courses/:id/analytics/earnings` | 获取课程收入分析 | 课程分析 |
| GET | `/courses/:id/analytics/behavior` | 获取课程学习行为分析 | 课程分析 |

### 4.2 外部API路由（无需认证）

| 方法 | 路径 | 描述 | 模块 |
|------|------|------|------|
| POST | `/external/courses` | 外部创建课程（教师ID固定为1） | 课程管理 |
| POST | `/external/courses/:id/chapters` | 外部创建章节 | 章节管理 |
| POST | `/external/courses/chapters/:chapterId/lessons` | 外部创建课时 | 课时管理 |
| POST | `/external/chapters` | 直接创建章节（从请求体获取course_id） | 章节管理 |

### 4.3 受保护路由（需要JWT认证）

| 方法 | 路径 | 描述 | 模块 |
|------|------|------|------|
| POST | `/courses/ext` | 创建课程（扩展） | 课程管理 |
| POST | `/courses` | 创建课程 | 课程管理 |
| PUT | `/courses/:id` | 更新课程 | 课程管理 |
| DELETE | `/courses/:id` | 删除课程 | 课程管理 |
| DELETE | `/courses/:id/unenroll` | 取消报名课程 | 报名管理 |
| POST | `/courses/:id/enroll` | 学员报名课程 | 报名管理 |
| GET | `/courses/user/enrollments` | 获取用户报名课程 | 报名管理 |
| POST | `/courses/:id/status` | 更新课程状态 | 课程管理 |
| POST | `/courses/status/batch` | 批量更新课程状态 | 课程管理 |
| GET | `/courses/:id/check-enrollment` | 检查用户课程报名状态 | 报名管理 |
| GET | `/courses/user/teacher` | 获取当前登录用户创建的课程列表 | 课程管理 |
| GET | `/courses/:id/reviews` | 获取课程评论 | 课程管理 |
| GET | `/courses/:id/students` | 获取课程报名的学生用户信息 | 学生管理 |
| GET | `/courses/students/:student_id` | 获取指定学生的所有报课信息 | 学生管理 |
| GET | `/courses/students/:student_id/learning-stats` | 获取学生学习统计 | 学习管理 |
| GET | `/courses/students/:student_id/average-score` | 获取学生平均成绩 | 学习管理 |
| GET | `/courses/students/:student_id/upcoming-classes` | 获取学生近期课程 | 学习管理 |
| GET | `/courses/students/:student_id/course-progress` | 获取学生课程进度 | 学习管理 |
| PUT | `/courses/enrollments/:enrollmentId/status` | 更新报名状态 | 报名管理 |
| PUT | `/courses/:id/progress` | 更新学习进度 | 学习管理 |
| GET | `/courses/:id/learning-progress` | 获取学习进度 | 学习管理 |
| POST | `/courses/:id/lessons/:lessonId/complete` | 标记课时完成 | 学习管理 |
| POST | `/courses/:id/lessons/:lessonId/notes` | 保存学习笔记 | 学习管理 |
| GET | `/courses/:id/lessons/:lessonId/notes` | 获取学习笔记 | 学习管理 |
| POST | `/courses/:id/lessons/:lessonId/quiz` | 提交测验答案 | 学习管理 |
| POST | `/courses/:id/lessons/:lessonId/study-time` | 记录学习时长 | 学习管理 |
| POST | `/courses/:id/chapter` | 创建章节 | 章节管理 |
| PUT | `/courses/:id/chapter/:chapterId` | 更新章节 | 章节管理 |
| DELETE | `/courses/:id/chapter/:chapterId` | 删除章节 | 章节管理 |
| POST | `/courses/chapter/:chapterId/lessons` | 创建课时 | 课时管理 |
| PUT | `/courses/chapter/:chapterId/lessons/:lessonId` | 更新课时 | 课时管理 |
| DELETE | `/courses/chapter/:chapterId/lessons/:lessonId` | 删除课时 | 课时管理 |
| GET | `/courses/teacher/analytics` | 获取教师分析数据 | 教师管理 |
| GET | `/courses/teachers/:teacher_id/students/:student_id/courses` | 获取指定老师的指定学生的所有课程 | 教师管理 |

### 4.4 仪表板路由（需要JWT认证）

| 方法 | 路径 | 描述 | 模块 |
|------|------|------|------|
| GET | `/dashboard/student` | 获取学生仪表板 | 仪表板 |
| GET | `/dashboard/teacher` | 获取教师仪表板 | 仪表板 |

## 5. 详细API说明

### 5.1 课程管理

#### 5.1.1 获取课程列表

**请求**：
- 方法：GET
- 路径：`/api/v1/courses`
- 查询参数：
  - `page`：页码，默认1
  - `pageSize`：每页数量，默认10
  - `category_id`：分类ID
  - `teacher_id`：教师ID
  - `status`：课程状态

**响应**：
```json
{
  "success": true,
  "data": {
    "list": [
      {
        "id": 1,
        "title": "Python基础入门",
        "description": "Python编程语言的基础知识和应用",
        "cover_image": "https://example.com/image.jpg",
        "price": 199,
        "original_price": 299,
        "category_id": 1,
        "teacher_id": 1,
        "level": "beginner",
        "duration": 360,
        "status": "published",
        "start_date": "2026-01-01T00:00:00+08:00",
        "end_date": "2026-12-31T00:00:00+08:00",
        "target_students": "零基础学习者",
        "requirements": "无",
        "learning_objectives": "掌握Python基础语法",
        "certificate": "课程完成证书",
        "course_highlights": ["理论与实践结合", "项目驱动学习"],
        "teaching_methods": ["视频讲解", "实战练习"],
        "support_services": ["在线答疑", "学习社群"],
        "career_prospects": ["Python开发工程师", "数据分析师"]
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  },
  "error": null
}
```

#### 5.1.2 创建课程

**请求**：
- 方法：POST
- 路径：`/api/v1/courses`
- 请求体：
```json
{
  "title": "Python基础入门",
  "description": "Python编程语言的基础知识和应用",
  "detail": "课程详细内容",
  "cover_image": "https://example.com/image.jpg",
  "price": 199,
  "original_price": 299,
  "category_id": 1,
  "teacher_id": 1,
  "level": "beginner",
  "duration": 360,
  "status": "draft",
  "start_date": "2026-01-01T00:00:00+08:00",
  "end_date": "2026-12-31T00:00:00+08:00",
  "target_students": "零基础学习者",
  "requirements": "无",
  "learning_objectives": "掌握Python基础语法",
  "certificate": "课程完成证书",
  "course_highlights": ["理论与实践结合", "项目驱动学习"],
  "teaching_methods": ["视频讲解", "实战练习"],
  "support_services": ["在线答疑", "学习社群"],
  "career_prospects": ["Python开发工程师", "数据分析师"]
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "id": 1,
    "title": "Python基础入门",
    "description": "Python编程语言的基础知识和应用",
    "detail": "课程详细内容",
    "cover_image": "https://example.com/image.jpg",
    "price": 199,
    "original_price": 299,
    "category_id": 1,
    "teacher_id": 1,
    "level": "beginner",
    "duration": 360,
    "status": "draft",
    "start_date": "2026-01-01T00:00:00+08:00",
    "end_date": "2026-12-31T00:00:00+08:00",
    "target_students": "零基础学习者",
    "requirements": "无",
    "learning_objectives": "掌握Python基础语法",
    "certificate": "课程完成证书",
    "course_highlights": ["理论与实践结合", "项目驱动学习"],
    "teaching_methods": ["视频讲解", "实战练习"],
    "support_services": ["在线答疑", "学习社群"],
    "career_prospects": ["Python开发工程师", "数据分析师"]
  },
  "error": null
}
```

#### 5.1.3 批量更新课程状态

**请求**：
- 方法：POST
- 路径：`/api/v1/courses/status/batch`
- 请求体：
```json
{
  "course_ids": [1, 2, 3],
  "status": "published"
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "message": "Batch course status updated successfully",
    "course_ids": [1, 2, 3],
    "status": "published"
  },
  "error": null
}
```

### 5.2 章节管理

#### 5.2.1 创建章节

**请求**：
- 方法：POST
- 路径：`/api/v1/courses/:id/chapter`
- 请求体：
```json
{
  "course_id": 1,
  "title": "第一章：Python基础语法",
  "description": "介绍Python的基本语法和数据类型",
  "sort_order": 1
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "id": 1,
    "course_id": 1,
    "title": "第一章：Python基础语法",
    "description": "介绍Python的基本语法和数据类型",
    "sort_order": 1
  },
  "error": null
}
```

### 5.3 课时管理

#### 5.3.1 创建课时

**请求**：
- 方法：POST
- 路径：`/api/v1/courses/chapter/:chapterId/lessons`
- 请求体：
```json
{
  "chapter_id": 1,
  "title": "1.1 Python简介",
  "description": "Python的历史和应用领域",
  "video_url": "https://example.com/video.mp4",
  "duration": 600,
  "sort_order": 1,
  "is_free": true,
  "type": "video",
  "document_url": "",
  "content": ""
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "id": 1,
    "chapter_id": 1,
    "title": "1.1 Python简介",
    "description": "Python的历史和应用领域",
    "video_url": "https://example.com/video.mp4",
    "duration": 600,
    "sort_order": 1,
    "is_free": true,
    "type": "video",
    "document_url": "",
    "content": ""
  },
  "error": null
}
```

### 5.4 报名管理

#### 5.4.1 学员报名课程

**请求**：
- 方法：POST
- 路径：`/api/v1/courses/:id/enroll`
- 请求体：
```json
{
  "order_id": 123456
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "id": 1,
    "user_id": 1,
    "course_id": 1,
    "order_id": 123456,
    "status": "active",
    "expires_at": "2027-01-01T00:00:00+08:00",
    "progress": 0,
    "current_lesson_id": null,
    "last_study_time": "2026-01-01T00:00:00+08:00"
  },
  "error": null
}
```

### 5.5 学习管理

#### 5.5.1 更新学习进度

**请求**：
- 方法：PUT
- 路径：`/api/v1/courses/:id/progress`
- 请求体：
```json
{
  "progress": 50,
  "current_lesson_id": 1,
  "last_study_time": "2026-01-01T10:00:00Z"
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "message": "Learning progress updated successfully",
    "course_id": 1,
    "progress": 50
  },
  "error": null
}
```

### 5.6 教师管理

#### 5.6.1 获取教师收入

**请求**：
- 方法：GET
- 路径：`/api/v1/courses/teachers/:teacher_id/revenue`

**响应**：
```json
{
  "success": true,
  "data": {
    "total_revenue": 10000,
    "course_revenue": [
      {
        "course_id": 1,
        "course_title": "Python基础入门",
        "revenue": 5000
      }
    ],
    "monthly_revenue": [
      {
        "month": "2026-01",
        "revenue": 2000
      }
    ]
  },
  "error": null
}
```

## 6. 数据模型

### 6.1 课程模型（Course）

| 字段 | 类型 | 描述 |
|------|------|------|
| id | int64 | 课程ID |
| title | string | 课程标题 |
| description | string | 课程描述 |
| detail | string | 课程详细内容 |
| cover_image | string | 封面图片URL |
| price | float64 | 课程价格 |
| original_price | float64 | 课程原价 |
| category_id | int64 | 分类ID |
| teacher_id | int64 | 教师ID |
| level | string | 课程难度级别 |
| duration | int | 课程总时长（分钟） |
| status | string | 课程状态（draft/published/archived） |
| start_date | time.Time | 课程开始时间 |
| end_date | time.Time | 课程结束时间 |
| target_students | string | 目标学员 |
| requirements | string | 课程要求 |
| learning_objectives | string | 学习目标 |
| certificate | string | 证书信息 |
| course_highlights | []string | 课程亮点 |
| teaching_methods | []string | 教学方法 |
| support_services | []string | 支持服务 |
| career_prospects | []string | 职业前景 |

### 6.2 章节模型（Chapter）

| 字段 | 类型 | 描述 |
|------|------|------|
| id | int64 | 章节ID |
| course_id | int64 | 课程ID |
| title | string | 章节标题 |
| description | string | 章节描述 |
| sort_order | int | 排序顺序 |
| lessons | []Lesson | 章节下的课时（可选） |

### 6.3 课时模型（Lesson）

| 字段 | 类型 | 描述 |
|------|------|------|
| id | int64 | 课时ID |
| chapter_id | int64 | 章节ID |
| title | string | 课时标题 |
| description | string | 课时描述 |
| video_url | string | 视频URL |
| duration | int | 课时时长（秒） |
| sort_order | int | 排序顺序 |
| is_free | bool | 是否免费 |
| type | string | 课时类型（video/document/quiz/text/markdown） |
| document_url | string | 文档URL |
| content | string | 文本内容（markdown格式） |

### 6.4 报名模型（Enrollment）

| 字段 | 类型 | 描述 |
|------|------|------|
| id | int64 | 报名ID |
| user_id | int64 | 用户ID |
| course_id | int64 | 课程ID |
| order_id | int64 | 订单ID |
| status | string | 报名状态（active/expired/refunded） |
| expires_at | time.Time | 过期时间 |
| progress | int | 学习进度（0-100） |
| current_lesson_id | *int64 | 当前学习的课时ID |
| last_study_time | time.Time | 最后学习时间 |
| course | Course | 课程信息（可选） |

## 7. 错误响应格式

所有API接口的错误响应格式统一为：

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": 400,
    "message": "Invalid request body",
    "details": {
      "error": "invalid character '}' looking for beginning of object key string"
    }
  }
}
```

## 8. 状态码说明

| 状态码 | 描述 |
|--------|------|
| 200 | 请求成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 9. 示例请求

### 9.1 获取课程列表

```bash
curl -X GET "http://localhost:8080/api/v1/courses?page=1&pageSize=10"
```

### 9.2 创建课程

```bash
curl -X POST "http://localhost:8080/api/v1/courses" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "title": "Python基础入门",
    "description": "Python编程语言的基础知识和应用",
    "price": 199,
    "category_id": 1,
    "teacher_id": 1,
    "level": "beginner",
    "status": "draft"
  }'
```

### 9.3 批量更新课程状态

```bash
curl -X POST "http://localhost:8080/api/v1/courses/status/batch" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer {token}" \
  -d '{
    "course_ids": [1, 2, 3],
    "status": "published"
  }'
```

## 10. 总结

本API文档涵盖了课程服务的所有核心功能，包括课程管理、章节管理、课时管理、报名管理、学习管理和教师管理等。所有API接口都遵循RESTful设计原则，提供了完整的CRUD操作和丰富的查询功能。

通过这些API接口，您可以：
- 管理课程的创建、更新、删除和查询
- 管理课程的章节和课时
- 处理学员的报名和学习进度
- 获取各种统计和分析数据
- 支持外部系统的集成

API接口设计考虑了安全性、可扩展性和易用性，为前端应用和其他服务提供了稳定可靠的数据接口。