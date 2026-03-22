# 任务服务 API 接口文档

## 1. 公开接口

| 路径 | 方法 | 功能描述 | 请求参数 | 响应格式 |
|------|------|----------|----------|----------|
| `/api/v1/tasks` | GET | 获取任务列表，支持分页和筛选 | page, pageSize, task_type, subject, grade, price_min, price_max, lat, lng, radius, status, keyword | `{"code": 200, "message": "获取成功", "data": {"list": [...], "total": 100, "page": 1, "pageSize": 20}}` |
| `/api/v1/tasks/:id` | GET | 获取任务详情 | id (路径参数) | `{"code": 200, "message": "获取成功", "data": {...}}` |
| `/api/v1/tasks/search` | GET | 根据关键词搜索任务 | keyword, task_type, lat, lng, radius | `{"code": 200, "message": "搜索成功", "data": {"list": [...], "total": 10, "page": 1, "pageSize": 20}}` |
| `/api/v1/tasks/recommend` | GET | 基于用户行为获取推荐任务 | limit | `{"code": 200, "message": "获取成功", "data": [...]}` |
| `/api/v1/tasks/popular` | GET | 获取热门任务 | limit | `{"code": 200, "message": "获取成功", "data": [...]}` |
| `/api/v1/tasks/stats` | GET | 获取任务统计数据 | 无 | `{"code": 200, "message": "获取成功", "data": {...}}` |

## 2. 需要认证的接口

| 路径 | 方法 | 功能描述 | 请求参数 | 响应格式 |
|------|------|----------|----------|----------|
| `/api/v1/tasks` | POST | 创建任务 | task (JSON) | `{"code": 200, "message": "任务创建成功", "data": {...}}` |
| `/api/v1/tasks/:id` | PUT | 更新任务 | id (路径参数), task (JSON) | `{"code": 200, "message": "任务更新成功", "data": {...}}` |
| `/api/v1/tasks/:id` | DELETE | 删除任务 | id (路径参数) | `{"code": 200, "message": "任务删除成功"}` |
| `/api/v1/tasks/:id/status` | POST | 更新任务状态 | id (路径参数), status (JSON) | `{"code": 200, "message": "任务状态更新成功"}` |
| `/api/v1/tasks/my` | GET | 获取我发布的任务 | page, pageSize, status | `{"code": 200, "message": "获取成功", "data": {"list": [...], "total": 10, "page": 1, "pageSize": 20}}` |
| `/api/v1/tasks/batch` | POST | 批量更新任务状态 | action (JSON) | `{"code": 200, "message": "批量操作成功"}` |
| `/api/v1/tasks/:id/eligibility` | GET | 检查用户是否有资格接任务 | id (路径参数) | `{"code": 200, "message": "检查成功", "data": {...}}` |
| `/api/v1/tasks/teacher/stats` | GET | 获取教师接单统计数据 | task_type, subject, grade, price_min, price_max, location, status | `{"code": 200, "message": "获取统计数据成功", "data": {...}}` |
| `/api/v1/tasks/teachers/:teacher_id/students/:student_id` | GET | 获取指定老师和学生的所有任务 | teacher_id, student_id (路径参数), page, pageSize, status | `{"code": 200, "message": "获取成功", "data": {"list": [...], "total": 10, "page": 1, "pageSize": 20}}` |

## 3. 任务草稿相关接口

| 路径 | 方法 | 功能描述 | 请求参数 | 响应格式 |
|------|------|----------|----------|----------|
| `/api/v1/tasks/drafts` | POST | 保存任务草稿 | draft (JSON) | `{"code": 200, "message": "任务草稿保存成功", "data": {...}}` |
| `/api/v1/tasks/drafts` | GET | 获取任务草稿列表 | page, pageSize | `{"code": 200, "message": "获取草稿列表成功", "data": {"list": [...], "total": 5, "page": 1, "pageSize": 20}}` |
| `/api/v1/tasks/drafts/:id` | GET | 获取任务草稿 | id (路径参数) | `{"code": 200, "message": "获取草稿成功", "data": {...}}` |
| `/api/v1/tasks/drafts/:id` | DELETE | 删除任务草稿 | id (路径参数) | `{"code": 200, "message": "草稿删除成功"}` |

## 4. 任务模板相关接口

| 路径 | 方法 | 功能描述 | 请求参数 | 响应格式 |
|------|------|----------|----------|----------|
| `/api/v1/tasks/templates` | POST | 保存任务模板 | template (JSON) | `{"code": 200, "message": "任务模板保存成功", "data": {...}}` |
| `/api/v1/tasks/templates` | GET | 获取任务模板列表 | page, pageSize, is_public | `{"code": 200, "message": "获取模板列表成功", "data": {"list": [...], "total": 5, "page": 1, "pageSize": 20}}` |
| `/api/v1/tasks/templates/:id` | GET | 获取任务模板 | id (路径参数) | `{"code": 200, "message": "获取模板成功", "data": {...}}` |
| `/api/v1/tasks/templates/:id` | DELETE | 删除任务模板 | id (路径参数) | `{"code": 200, "message": "模板删除成功"}` |

## 5. 任务复制和模板创建接口

| 路径 | 方法 | 功能描述 | 请求参数 | 响应格式 |
|------|------|----------|----------|----------|
| `/api/v1/tasks/copy` | POST | 复制任务 | copy (JSON) | `{"code": 200, "message": "任务复制成功", "data": {...}}` |
| `/api/v1/tasks/from-template` | POST | 从模板创建任务 | template (JSON) | `{"code": 200, "message": "从模板创建任务成功", "data": {...}}` |

## 6. 管理员接口

| 路径 | 方法 | 功能描述 | 请求参数 | 响应格式 |
|------|------|----------|----------|----------|
| `/api/v1/tasks/admin` | GET | 获取所有任务（管理员） | page, pageSize, task_type, subject, grade, price_min, price_max, status, keyword | `{"code": 200, "message": "获取成功", "data": {"list": [...], "total": 100, "page": 1, "pageSize": 20}}` |
| `/api/v1/tasks/admin/:id/status` | POST | 管理员更新任务状态 | id (路径参数), status (JSON) | `{"code": 200, "message": "任务状态更新成功"}` |
| `/api/v1/tasks/admin/:id` | DELETE | 管理员删除任务 | id (路径参数) | `{"code": 200, "message": "任务删除成功"}` |
| `/api/v1/tasks/admin/batch` | POST | 管理员批量更新任务状态 | action (JSON) | `{"code": 200, "message": "批量操作成功"}` |

## 7. 请求和响应结构

### 7.1 CreateTaskRequest
```json
{
  "title": "数学家教",
  "description": "需要一名数学家教，辅导高中数学",
  "task_type": "tutoring_request",
  "subject": "数学",
  "grade": "高中",
  "price": 100,
  "price_type": "per_hour",
  "location": "北京市海淀区",
  "lat": 39.9042,
  "lng": 116.4074,
  "start_date": "2024-01-01",
  "end_date": "2024-01-31",
  "preferred_times": ["19:00-21:00"],
  "requirements": "有教学经验，熟悉高中数学 curriculum",
  "contact_info": "13800138000"
}
```

### 7.2 TaskResponse
```json
{
  "id": 1,
  "title": "数学家教",
  "description": "需要一名数学家教，辅导高中数学",
  "task_type": "tutoring_request",
  "subject": "数学",
  "grade": "高中",
  "price": 100,
  "price_type": "per_hour",
  "location": "北京市海淀区",
  "lat": 39.9042,
  "lng": 116.4074,
  "start_date": "2024-01-01",
  "end_date": "2024-01-31",
  "preferred_times": ["19:00-21:00"],
  "requirements": "有教学经验，熟悉高中数学 curriculum",
  "contact_info": "13800138000",
  "status": "active",
  "user_id": 1,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### 7.3 UpdateTaskStatusRequest
```json
{
  "status": "paused"
}
```

### 7.4 BatchTaskActionRequest
```json
{
  "action": "pause",
  "task_ids": [1, 2, 3]
}
```

### 7.5 SaveTaskDraftRequest
```json
{
  "title": "数学家教",
  "description": "需要一名数学家教，辅导高中数学",
  "task_type": "tutoring_request",
  "subject": "数学",
  "grade": "高中",
  "price": 100,
  "price_type": "per_hour",
  "location": "北京市海淀区",
  "lat": 39.9042,
  "lng": 116.4074,
  "start_date": "2024-01-01",
  "end_date": "2024-01-31",
  "preferred_times": ["19:00-21:00"],
  "requirements": "有教学经验，熟悉高中数学 curriculum",
  "contact_info": "13800138000"
}
```

### 7.6 SaveTaskTemplateRequest
```json
{
  "name": "高中数学家教模板",
  "description": "高中数学家教任务模板",
  "is_public": false,
  "task_data": {
    "title": "数学家教",
    "description": "需要一名数学家教，辅导高中数学",
    "task_type": "tutoring_request",
    "subject": "数学",
    "grade": "高中",
    "price": 100,
    "price_type": "per_hour",
    "requirements": "有教学经验，熟悉高中数学 curriculum"
  }
}
```

### 7.7 CopyTaskRequest
```json
{
  "task_id": 1,
  "title": "数学家教（副本）",
  "price": 120
}
```

### 7.8 CreateTaskFromTemplateRequest
```json
{
  "template_id": 1,
  "title": "数学家教（从模板创建）",
  "price": 120,
  "location": "北京市朝阳区"
}
```

## 8. 错误响应格式

```json
{
  "code": 400,
  "message": "参数错误",
  "error": "具体错误信息"
}
```

```json
{
  "code": 401,
  "message": "未授权"
}
```

```json
{
  "code": 403,
  "message": "权限不足",
  "error": "具体错误信息"
}
```

```json
{
  "code": 404,
  "message": "任务不存在",
  "error": "具体错误信息"
}
```

```json
{
  "code": 500,
  "message": "操作失败",
  "error": "具体错误信息"
}
```