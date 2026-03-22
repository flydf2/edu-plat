# 任务服务API文档

## 基础信息

- **Base URL**: `http://localhost:8080/api/v1`
- **认证方式**: JWT Token (Header: `Authorization: Bearer {token}`)
- **数据格式**: JSON
- **字符编码**: UTF-8

## 认证

所有需要认证的接口都需要在请求头中添加：
```
Authorization: Bearer {jwt_token}
```

## 任务管理API

### 1. 创建任务

**接口**: `POST /tasks`

**描述**: 创建一个新的家教任务

**请求体**:
```json
{
  "title": "初中数学家教",
  "description": "需要一位有经验的老师辅导初中数学，每周两次课",
  "task_type": "tutoring_request",
  "subject": "数学",
  "grade": "初中",
  "difficulty": "中等",
  "price": 200,
  "price_unit": "hour",
  "payment_method": "wechat",
  "location": {
    "lat": 31.2304,
    "lng": 121.4737,
    "address": "上海市浦东新区"
  },
  "schedule": {
    "type": "weekly",
    "times": ["周一 19:00-21:00", "周四 19:00-21:00"]
  },
  "requirements": [
    "有3年以上教学经验",
    "熟悉初中数学教材"
  ]
}
```

**响应**:
```json
{
  "code": 200,
  "message": "任务创建成功",
  "data": {
    "id": 1,
    "title": "初中数学家教",
    "description": "需要一位有经验的老师辅导初中数学，每周两次课",
    "task_type": "tutoring_request",
    "subject": "数学",
    "grade": "初中",
    "difficulty": "中等",
    "price": 200,
    "price_unit": "hour",
    "payment_method": "wechat",
    "status": "active",
    "location": {
      "lat": 31.2304,
      "lng": 121.4737,
      "address": "上海市浦东新区"
    },
    "schedule": {
      "type": "weekly",
      "times": ["周一 19:00-21:00", "周四 19:00-21:00"]
    },
    "requirements": [
      "有3年以上教学经验",
      "熟悉初中数学教材"
    ],
    "view_count": 0,
    "application_count": 0,
    "created_at": "2024-12-30T10:00:00Z",
    "updated_at": "2024-12-30T10:00:00Z"
  }
}
```

### 2. 获取任务列表

**接口**: `GET /tasks`

**描述**: 获取任务列表，支持分页和筛选

**查询参数**:
- `page` (int): 页码，默认1
- `pageSize` (int): 每页数量，默认20
- `task_type` (string): 任务类型 (tutoring_request, teaching_offer)
- `subject` (string): 学科
- `grade` (string): 年级
- `price_min` (float): 最低价格
- `price_max` (float): 最高价格
- `lat` (float): 纬度
- `lng` (float): 经度
- `radius` (int): 搜索半径（米）
- `status` (string): 任务状态 (active, paused, completed, cancelled)
- `keyword` (string): 搜索关键词

**示例**:
```
GET /tasks?subject=数学&grade=初中&page=1&pageSize=10
```

**响应**:
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "tasks": [
      {
        "id": 1,
        "title": "初中数学家教",
        "task_type": "tutoring_request",
        "subject": "数学",
        "grade": "初中",
        "price": 200,
        "price_unit": "hour",
        "location": {
          "address": "上海市浦东新区"
        },
        "status": "active",
        "view_count": 15,
        "application_count": 3,
        "created_at": "2024-12-30T10:00:00Z"
      }
    ],
    "total": 25,
    "page": 1,
    "pageSize": 10,
    "totalPages": 3
  }
}
```

### 3. 获取任务详情

**接口**: `GET /tasks/{id}`

**描述**: 获取指定任务的详细信息

**响应**:
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "id": 1,
    "title": "初中数学家教",
    "description": "需要一位有经验的老师辅导初中数学，每周两次课",
    "task_type": "tutoring_request",
    "subject": "数学",
    "grade": "初中",
    "difficulty": "中等",
    "price": 200,
    "price_unit": "hour",
    "payment_method": "wechat",
    "status": "active",
    "owner": {
      "id": 123,
      "nickname": "张家长",
      "avatar": "https://example.com/avatar.jpg"
    },
    "location": {
      "lat": 31.2304,
      "lng": 121.4737,
      "address": "上海市浦东新区"
    },
    "schedule": {
      "type": "weekly",
      "times": ["周一 19:00-21:00", "周四 19:00-21:00"]
    },
    "requirements": [
      "有3年以上教学经验",
      "熟悉初中数学教材"
    ],
    "view_count": 15,
    "application_count": 3,
    "created_at": "2024-12-30T10:00:00Z",
    "updated_at": "2024-12-30T10:00:00Z"
  }
}
```

### 4. 更新任务

**接口**: `PUT /tasks/{id}`

**描述**: 更新任务信息

**请求体**: 同创建任务，所有字段可选

### 5. 删除任务

**接口**: `DELETE /tasks/{id}`

**描述**: 删除任务（软删除）

### 6. 更新任务状态

**接口**: `POST /tasks/{id}/status`

**请求体**:
```json
{
  "status": "paused"
}
```

**状态值**: active, paused, completed, cancelled

### 7. 获取我发布的任务

**接口**: `GET /tasks/my`

**描述**: 获取当前用户发布的任务列表

**查询参数**: 同获取任务列表

### 8. 获取任务统计

**接口**: `GET /tasks/stats`

**描述**: 获取当前用户的任务统计数据

**响应**:
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "total_tasks": 5,
    "active_tasks": 3,
    "paused_tasks": 1,
    "completed_tasks": 1,
    "total_applications": 12,
    "pending_applications": 3,
    "accepted_applications": 2,
    "rejected_applications": 7
  }
}
```

### 9. 搜索任务

**接口**: `GET /tasks/search`

**描述**: 根据关键词搜索任务

**查询参数**:
- `keyword` (string): 搜索关键词（必填）
- 其他参数同获取任务列表

### 10. 获取推荐任务

**接口**: `GET /tasks/recommend`

**描述**: 基于用户行为获取推荐任务

**查询参数**:
- `limit` (int): 返回数量，默认10

### 11. 获取热门任务

**接口**: `GET /tasks/popular`

**描述**: 获取申请数量最多的热门任务

**查询参数**:
- `limit` (int): 返回数量，默认10

### 12. 批量更新任务状态

**接口**: `POST /tasks/batch`

**请求体**:
```json
{
  "task_ids": [1, 2, 3],
  "action": "pause"
}
```

**动作值**: pause, resume, cancel

## 管理员任务管理API

### 1. 获取所有任务（管理员）

**接口**: `GET /tasks/admin`

**描述**: 管理员获取所有任务列表，支持分页和筛选

**查询参数**:
- `page` (int): 页码，默认1
- `pageSize` (int): 每页数量，默认20
- `task_type` (string): 任务类型
- `subject` (string): 学科
- `grade` (string): 年级
- `price_min` (float): 最低价格
- `price_max` (float): 最高价格
- `status` (string): 任务状态
- `keyword` (string): 搜索关键词

**响应**:
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "list": [
      {
        "id": 1,
        "title": "初中数学家教",
        "task_type": "tutoring_request",
        "subject": "数学",
        "grade": "初中",
        "price": {
          "amount": 200,
          "unit": "hour"
        },
        "status": "active",
        "created_at": "2024-12-30T10:00:00Z"
      }
    ],
    "total": 25,
    "page": 1,
    "pageSize": 10
  }
}
```

### 2. 管理员更新任务状态

**接口**: `POST /tasks/admin/{id}/status`

**描述**: 管理员可以更新任意任务的状态

**请求体**:
```json
{
  "status": "paused"
}
```

**状态值**: active, paused, completed, cancelled

### 3. 管理员删除任务

**接口**: `DELETE /tasks/admin/{id}`

**描述**: 管理员可以删除任意任务

### 4. 管理员批量更新任务状态

**接口**: `POST /tasks/admin/batch`

**请求体**:
```json
{
  "task_ids": [1, 2, 3],
  "action": "pause"
}
```

**动作值**: pause, resume, cancel

## 申请管理API

### 1. 创建申请

**接口**: `POST /tasks/{id}/applications`

**描述**: 对指定任务提交申请

**请求体** :
```json
{
  "task_id": 1,
  "message": "我有5年数学教学经验，毕业于师范大学数学系...",
  "price_offer": 180
}
```

**响应**:
```json
{
  "code": 200,
  "message": "申请创建成功",
  "data": {
    "id": 1,
    "task_id": 1,
    "applicant_id": 456,
    "applicant_type": "teacher",
    "message": "我有5年数学教学经验...",
    "price_offer": 180,
    "status": "pending",
    "contact_count": 0,
    "created_at": "2024-12-30T11:00:00Z",
    "updated_at": "2024-12-30T11:00:00Z",
    "task": {
      "id": 1,
      "title": "初中数学家教"
    },
    "applicant": {
      "id": 456,
      "username": "李老师",
      "avatar": "https://example.com/avatar.jpg"
    }
  }
}
```

### 2. 获取任务申请列表

**接口**: `GET /tasks/{task_id}/applications`

**描述**: 获取指定任务的申请列表

**查询参数**:
- `page` (int): 页码，默认1
- `pageSize` (int): 每页数量，默认20
- `status` (string): 申请状态 (pending, accepted, rejected, cancelled)

### 3. 获取我的申请

**接口**: `GET /applications/my`

**描述**: 获取当前用户提交的申请列表

**查询参数**: 同获取任务申请列表

### 4. 处理申请

**接口**: `POST /applications/{id}/handle`

**描述**: 接受或拒绝申请

**请求体**:
```json
{
  "action": "accept",
  "reason": "经验丰富，价格合理"
}
```

**动作值**: accept, reject

### 5. 取消申请

**接口**: `POST /applications/{id}/cancel`

**描述**: 取消已提交的申请

### 6. 获取申请详情

**接口**: `GET /applications/{id}`

**描述**: 获取申请的详细信息

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误 |
| 401 | 未授权 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 409 | 冲突（如重复申请） |
| 500 | 服务器内部错误 |

## 示例代码

### 创建任务
```javascript
const response = await fetch('http://localhost:8080/api/v1/tasks', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer your_jwt_token'
  },
  body: JSON.stringify({
    title: '初中数学家教',
    description: '需要辅导',
    task_type: 'tutoring_request',
    subject: '数学',
    grade: '初中',
    price: 200
  })
});
```

### 搜索附近任务
```javascript
const response = await fetch(
  'http://localhost:8080/api/v1/tasks/search?keyword=数学&lat=31.2304&lng=121.4737&radius=5000'
);
```

### 提交申请
```javascript
const response = await fetch('http://localhost:8080/api/v1/tasks/1/applications', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer your_jwt_token'
  },
  body: JSON.stringify({
    cover_letter: '我有丰富经验...',
    expected_price: 180,
    available_times: ['周一 19:00-21:00']
  })
});
```