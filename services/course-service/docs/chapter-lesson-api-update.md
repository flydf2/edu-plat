# 课程章节和课时管理接口更新记录

## 更新概述
本次更新为course-service项目新增了章节和课时的CRUD接口，支持前端对课程结构进行完整的管理操作。

## 新增接口列表

### 章节管理接口

#### 1. 创建章节
- **URL**: `POST /api/v1/courses/{courseId}/chapter`
- **描述**: 为指定课程创建新章节
- **认证**: 需要JWT认证
- **请求体**:
```json
{
  "title": "第一章：Go语言基础",
  "description": "介绍Go语言的基本语法和特性",
  "order": 1,
  "course_id": 123
}
```
- **响应**:
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "id": 1,
    "course_id": 123,
    "title": "第一章：Go语言基础",
    "description": "介绍Go语言的基本语法和特性",
    "order": 1,
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T10:00:00Z"
  }
}
```

#### 2. 更新章节
- **URL**: `PUT /api/v1/courses/{courseId}/chapter/{chapterId}`
- **描述**: 更新指定章节信息
- **认证**: 需要JWT认证
- **请求体**:
```json
{
  "title": "第一章：Go语言基础（更新）",
  "description": "更新后的章节描述",
  "order": 1
}
```
- **响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "course_id": 123,
    "title": "第一章：Go语言基础（更新）",
    "description": "更新后的章节描述",
    "order": 1,
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T11:00:00Z"
  }
}
```

#### 3. 删除章节
- **URL**: `DELETE /api/v1/courses/{courseId}/chapter/{chapterId}`
- **描述**: 删除指定章节（会同时删除该章节下的所有课时）
- **认证**: 需要JWT认证
- **响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "Chapter deleted successfully",
    "chapter_id": 1
  }
}
```

### 课时管理接口

#### 1. 创建课时
- **URL**: `POST /api/v1/courses/chapter/{chapterId}/lessons`
- **描述**: 为指定章节创建新课时
- **认证**: 需要JWT认证
- **请求体**:
```json
{
  "title": "1.1 Go语言环境搭建",
  "description": "学习如何安装和配置Go开发环境",
  "video_url": "https://example.com/video1.mp4",
  "duration": 1800,
  "order": 1,
  "chapter_id": 1,
  "content": "详细的课程内容..."
}
```
- **响应**:
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "id": 1,
    "chapter_id": 1,
    "title": "1.1 Go语言环境搭建",
    "description": "学习如何安装和配置Go开发环境",
    "video_url": "https://example.com/video1.mp4",
    "duration": 1800,
    "order": 1,
    "content": "详细的课程内容...",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

#### 2. 更新课时
- **URL**: `PUT /api/v1/courses/chapter/{chapterId}/lessons/{lessonId}`
- **描述**: 更新指定课时信息
- **认证**: 需要JWT认证
- **请求体**:
```json
{
  "title": "1.1 Go语言环境搭建（更新）",
  "description": "更新后的课时描述",
  "video_url": "https://example.com/video1_updated.mp4",
  "duration": 2000,
  "order": 1,
  "content": "更新后的课程内容..."
}
```
- **响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "chapter_id": 1,
    "title": "1.1 Go语言环境搭建（更新）",
    "description": "更新后的课时描述",
    "video_url": "https://example.com/video1_updated.mp4",
    "duration": 2000,
    "order": 1,
    "content": "更新后的课程内容...",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T11:30:00Z"
  }
}
```

#### 3. 删除课时
- **URL**: `DELETE /api/v1/courses/chapter/{chapterId}/lessons/{lessonId}`
- **描述**: 删除指定课时
- **认证**: 需要JWT认证
- **响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "Lesson deleted successfully",
    "lesson_id": 1
  }
}
```

## 技术实现细节

### 新增的方法
- Repository层: 新增了8个CRUD操作方法
- Service层: 新增了8个业务逻辑方法
- Handler层: 新增了6个HTTP处理函数

### 数据完整性
- 删除章节时会自动删除该章节下的所有课时
- 所有操作都有完整的错误处理和日志记录
- 使用事务保证数据一致性

### 认证机制
- 所有新增接口都需要JWT认证
- 只有课程创建者或管理员才能进行章节和课时的管理操作

## 前端使用示例

### 更新章节
```javascript
// 更新课程章节
updateChapter: (data) => { 
  const courseId = data.course_id 
  delete data.course_id 
  return courseRequest({ 
    url: `/api/v1/courses/${courseId}/chapter/${data.id}`, 
    method: 'put', 
    data 
  }) 
}
```

### 删除章节
```javascript
// 删除课程章节
deleteChapter: (courseId, chapterId) => {
  return courseRequest({
    url: `/api/v1/courses/${courseId}/chapter/${chapterId}`,
    method: 'delete'
  })
}
```

### 创建课时
```javascript
// 创建课时
createLesson: (data) => {
  return courseRequest({
    url: `/api/v1/courses/chapter/${data.chapter_id}/lessons`,
    method: 'post',
    data
  })
}
```

### 更新课时
```javascript
// 更新课时
updateLesson: (data) => {
  const chapterId = data.chapter_id
  delete data.chapter_id
  return courseRequest({
    url: `/api/v1/courses/chapter/${chapterId}/lessons/${data.id}`,
    method: 'put',
    data
  })
}
```