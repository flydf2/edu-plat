# 外部课程API使用文档

## 1. 概述

本文档描述了课程服务的外部API接口，这些接口无需认证即可调用，用于外部系统创建课程、章节和课时。所有创建的课程默认教师ID为1。

## 2. 接口列表

| 接口路径 | 方法 | 功能描述 |
|---------|------|----------|
| `/api/v1/external/courses` | POST | 创建课程 |
| `/api/v1/external/courses/:id/chapters` | POST | 为课程创建章节 |
| `/api/v1/external/courses/chapters/:chapterId/lessons` | POST | 为章节创建课时 |
| `/api/v1/external/categories` | POST | 创建分类 |
| `/api/v1/external/categories` | GET | 获取分类列表 |
| `/api/v1/external/categories/:id` | GET | 获取分类详情 |
| `/api/v1/external/categories/:id` | PUT | 更新分类 |
| `/api/v1/external/categories/:id` | DELETE | 删除分类 |
| `/api/v1/external/categories/all` | GET | 获取所有分类 |
| `/api/v1/external/categories/tree` | GET | 获取分类树 |

## 3. 详细接口说明

### 3.1 创建课程

**接口路径**: `/api/v1/external/courses`
**请求方法**: POST
**认证方式**: 无需认证

**请求体参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `title` | string | 是 | 课程标题 |
| `description` | string | 是 | 课程描述 |
| `detail` | string | 否 | 课程详情 |
| `cover_image` | string | 否 | 课程封面图片URL |
| `price` | number | 是 | 课程价格 |
| `original_price` | number | 否 | 课程原价 |
| `category_id` | integer | 是 | 课程分类ID |
| `level` | string | 否 | 课程难度级别 |
| `duration` | integer | 否 | 课程时长（分钟） |
| `status` | string | 否 | 课程状态（draft/published），默认值为"published" |
| `start_date` | string | 否 | 课程开始日期（ISO格式） |
| `end_date` | string | 否 | 课程结束日期（ISO格式） |
| `target_students` | string | 否 | 目标学员 |
| `requirements` | string | 否 | 课程要求 |
| `learning_objectives` | string | 否 | 学习目标 |
| `certificate` | string | 否 | 证书信息 |
| `course_highlights` | array<string> | 否 | 课程亮点 |
| `teaching_methods` | array<string> | 否 | 教学方法 |
| `support_services` | array<string> | 否 | 支持服务 |
| `career_prospects` | array<string> | 否 | 职业前景 |

**响应格式**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 182,
    "title": "测试课程",
    "description": "这是一门测试课程",
    "detail": "",
    "cover_image": "",
    "price": 99.99,
    "original_price": 0,
    "category_id": 1,
    "teacher_id": 1,
    "level": "",
    "duration": 0,
    "status": "published",
    "start_date": "1990-01-01T00:00:00+08:00",
    "end_date": "1990-01-01T00:00:00+08:00",
    "target_students": "",
    "requirements": "",
    "learning_objectives": "",
    "certificate": "",
    "course_highlights": [],
    "teaching_methods": [],
    "support_services": [],
    "career_prospects": []
  }
}
```

**请求示例**:

```bash
curl -X POST http://localhost:8084/api/v1/external/courses \
  -H "Content-Type: application/json" \
  -d '{
    "title": "测试课程",
    "description": "这是一门测试课程",
    "category_id": 1,
    "price": 99.99,
    "status": "published"
  }'
```

### 3.2 创建章节

**接口路径**: `/api/v1/external/courses/:id/chapters`
**请求方法**: POST
**认证方式**: 无需认证

**路径参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `id` | integer | 是 | 课程ID |

**请求体参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `title` | string | 是 | 章节标题 |
| `description` | string | 否 | 章节描述 |
| `sort_order` | integer | 否 | 排序顺序 |

**响应格式**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1093,
    "course_id": 182,
    "title": "第一章 课程介绍",
    "description": "课程概述和学习目标",
    "sort_order": 1
  }
}
```

**请求示例**:

```bash
curl -X POST http://localhost:8084/api/v1/external/courses/182/chapters \
  -H "Content-Type: application/json" \
  -d '{
    "title": "第一章 课程介绍",
    "description": "课程概述和学习目标",
    "sort_order": 1
  }'
```

### 3.3 创建课时

**接口路径**: `/api/v1/external/courses/chapters/:chapterId/lessons`
**请求方法**: POST
**认证方式**: 无需认证

**路径参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `chapterId` | integer | 是 | 章节ID |

**请求体参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `title` | string | 是 | 课时标题 |
| `description` | string | 否 | 课时描述 |
| `video_url` | string | 否 | 视频URL |
| `document_url` | string | 否 | 文档URL |
| `content` | string | 否 | 课时内容 |
| `duration` | integer | 否 | 课时时长（秒） |
| `sort_order` | integer | 否 | 排序顺序 |
| `is_free` | boolean | 否 | 是否免费 |
| `type` | string | 否 | 课时类型（video/document/text/markdown） |

**响应格式**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 4182,
    "chapter_id": 1093,
    "title": "1.1 什么是本课程",
    "description": "课程的基本介绍",
    "video_url": "https://example.com/video1.mp4",
    "duration": 600,
    "sort_order": 1,
    "is_free": true,
    "type": "video",
    "document_url": "",
    "content": ""
  }
}
```

**Markdown类型课时响应示例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 4183,
    "chapter_id": 1093,
    "title": "1.2 Markdown格式内容",
    "description": "使用Markdown格式编写的课程内容",
    "video_url": "",
    "duration": 0,
    "sort_order": 2,
    "is_free": true,
    "type": "markdown",
    "document_url": "",
    "content": "# Markdown内容示例\n\n这是一个**粗体**文本，这是一个*斜体*文本。\n\n## 二级标题\n\n- 列表项1\n- 列表项2\n\n```python\ndef hello():\n    print(\"Hello World\")\n```"
  }
}
```

**请求示例**:

```bash
# 创建视频类型课时
curl -X POST http://localhost:8084/api/v1/external/courses/chapters/1093/lessons \
  -H "Content-Type: application/json" \
  -d '{
    "title": "1.1 什么是本课程",
    "description": "课程的基本介绍",
    "video_url": "https://example.com/video1.mp4",
    "duration": 600,
    "sort_order": 1,
    "is_free": true,
    "type": "video"
  }'

# 创建Markdown类型课时
curl -X POST http://localhost:8084/api/v1/external/courses/chapters/1093/lessons \
  -H "Content-Type: application/json" \
  -d '{
    "title": "1.2 Markdown格式内容",
    "description": "使用Markdown格式编写的课程内容",
    "content": "# Markdown内容示例\n\n这是一个**粗体**文本，这是一个*斜体*文本。\n\n## 二级标题\n\n- 列表项1\n- 列表项2\n\n```python\ndef hello():\n    print(\"Hello World\")\n```",
    "sort_order": 2,
    "is_free": true,
    "type": "markdown"
  }'
```

### 3.4 创建分类

**接口路径**: `/api/v1/external/categories`
**请求方法**: POST
**认证方式**: 无需认证

**请求体参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `name` | string | 是 | 分类名称 |
| `description` | string | 否 | 分类描述 |
| `parent_id` | integer | 否 | 父分类ID |
| `sort_order` | integer | 否 | 排序顺序 |

**响应格式**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "前端开发",
    "description": "前端开发相关课程",
    "parent_id": 0,
    "sort_order": 1,
    "created_at": "2026-03-21T10:00:00+08:00",
    "updated_at": "2026-03-21T10:00:00+08:00"
  }
}
```

**请求示例**:

```bash
curl -X POST http://localhost:8084/api/v1/external/categories \
  -H "Content-Type: application/json" \
  -d '{
    "name": "前端开发",
    "description": "前端开发相关课程",
    "parent_id": 0,
    "sort_order": 1
  }'
```

### 3.5 获取分类列表

**接口路径**: `/api/v1/external/categories`
**请求方法**: GET
**认证方式**: 无需认证

**查询参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `page` | integer | 否 | 页码，默认值为1 |
| `pageSize` | integer | 否 | 每页数量，默认值为10 |
| `parentID` | integer | 否 | 父分类ID，默认值为0 |

**响应格式**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "前端开发",
        "description": "前端开发相关课程",
        "parent_id": 0,
        "sort_order": 1,
        "created_at": "2026-03-21T10:00:00+08:00",
        "updated_at": "2026-03-21T10:00:00+08:00"
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
}
```

**请求示例**:

```bash
curl -X GET "http://localhost:8084/api/v1/external/categories?page=1&pageSize=10&parentID=0"
```

### 3.6 获取分类详情

**接口路径**: `/api/v1/external/categories/:id`
**请求方法**: GET
**认证方式**: 无需认证

**路径参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `id` | integer | 是 | 分类ID |

**响应格式**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "前端开发",
    "description": "前端开发相关课程",
    "parent_id": 0,
    "sort_order": 1,
    "created_at": "2026-03-21T10:00:00+08:00",
    "updated_at": "2026-03-21T10:00:00+08:00"
  }
}
```

**请求示例**:

```bash
curl -X GET http://localhost:8084/api/v1/external/categories/1
```

### 3.7 更新分类

**接口路径**: `/api/v1/external/categories/:id`
**请求方法**: PUT
**认证方式**: 无需认证

**路径参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `id` | integer | 是 | 分类ID |

**请求体参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `name` | string | 是 | 分类名称 |
| `description` | string | 否 | 分类描述 |
| `parent_id` | integer | 否 | 父分类ID |
| `sort_order` | integer | 否 | 排序顺序 |

**响应格式**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "前端开发技术",
    "description": "前端开发相关课程",
    "parent_id": 0,
    "sort_order": 1,
    "created_at": "2026-03-21T10:00:00+08:00",
    "updated_at": "2026-03-21T11:00:00+08:00"
  }
}
```

**请求示例**:

```bash
curl -X PUT http://localhost:8084/api/v1/external/categories/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "前端开发技术",
    "description": "前端开发相关课程",
    "parent_id": 0,
    "sort_order": 1
  }'
```

### 3.8 删除分类

**接口路径**: `/api/v1/external/categories/:id`
**请求方法**: DELETE
**认证方式**: 无需认证

**路径参数**:

| 参数名 | 类型 | 必填 | 描述 |
|--------|------|------|------|
| `id` | integer | 是 | 分类ID |

**响应格式**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "Category deleted successfully",
    "category_id": 1
  }
}
```

**请求示例**:

```bash
curl -X DELETE http://localhost:8084/api/v1/external/categories/1
```

### 3.9 获取所有分类

**接口路径**: `/api/v1/external/categories/all`
**请求方法**: GET
**认证方式**: 无需认证

**响应格式**:

```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 1,
      "name": "前端开发",
      "description": "前端开发相关课程",
      "parent_id": 0,
      "sort_order": 1,
      "created_at": "2026-03-21T10:00:00+08:00",
      "updated_at": "2026-03-21T10:00:00+08:00"
    },
    {
      "id": 2,
      "name": "后端开发",
      "description": "后端开发相关课程",
      "parent_id": 0,
      "sort_order": 2,
      "created_at": "2026-03-21T10:00:00+08:00",
      "updated_at": "2026-03-21T10:00:00+08:00"
    }
  ]
}
```

**请求示例**:

```bash
curl -X GET http://localhost:8084/api/v1/external/categories/all
```

### 3.10 获取分类树

**接口路径**: `/api/v1/external/categories/tree`
**请求方法**: GET
**认证方式**: 无需认证

**响应格式**:

```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 1,
      "name": "前端开发",
      "description": "前端开发相关课程",
      "parent_id": 0,
      "sort_order": 1,
      "created_at": "2026-03-21T10:00:00+08:00",
      "updated_at": "2026-03-21T10:00:00+08:00",
      "children": [
        {
          "id": 3,
          "name": "HTML/CSS",
          "description": "HTML/CSS相关课程",
          "parent_id": 1,
          "sort_order": 1,
          "created_at": "2026-03-21T10:00:00+08:00",
          "updated_at": "2026-03-21T10:00:00+08:00",
          "children": []
        },
        {
          "id": 4,
          "name": "JavaScript",
          "description": "JavaScript相关课程",
          "parent_id": 1,
          "sort_order": 2,
          "created_at": "2026-03-21T10:00:00+08:00",
          "updated_at": "2026-03-21T10:00:00+08:00",
          "children": []
        }
      ]
    },
    {
      "id": 2,
      "name": "后端开发",
      "description": "后端开发相关课程",
      "parent_id": 0,
      "sort_order": 2,
      "created_at": "2026-03-21T10:00:00+08:00",
      "updated_at": "2026-03-21T10:00:00+08:00",
      "children": []
    }
  ]
}
```

**请求示例**:

```bash
curl -X GET http://localhost:8084/api/v1/external/categories/tree
```

## 4. 错误处理

所有接口返回统一的错误响应格式：

```json
{
  "code": 错误码,
  "message": "错误信息",
  "data": {
    "error": "详细错误信息"
  }
}
```

常见错误码:

| 错误码 | 描述 |
|--------|------|
| 400 | 请求参数错误 |
| 500 | 服务器内部错误 |

## 5. 注意事项

1. 所有创建的课程默认教师ID为1，无法修改
2. 接口无需认证，请注意控制调用权限
3. 外部API创建的课程默认直接发布（status="published"），无需手动设置
4. 课程创建时，数组类型的字段（如course_highlights）会自动转换为空数组，无需在请求中指定
5. 请确保提供的分类ID在系统中存在
6. 接口调用频率请合理控制，避免对系统造成压力
7. 当创建Markdown类型的课时时，需要在`content`字段中传递Markdown格式的内容，`type`字段设置为"markdown"
8. Markdown内容支持标准的Markdown语法，包括标题、列表、代码块等格式

## 6. 部署信息

**服务地址**: `http://localhost:8084`
**API基础路径**: `/api/v1`
**服务依赖**: Redis服务需正常运行
