# 任务服务管理员API文档

## 基础信息

- **Base URL**: `http://localhost:8080/api/v1`
- **认证方式**: JWT Token (Header: `Authorization: Bearer {token}`)
- **数据格式**: JSON
- **字符编码**: UTF-8

## 认证

所有管理员接口都需要在请求头中添加：
```
Authorization: Bearer {jwt_token}
```

**注意**: JWT token中必须包含 `is_admin: true` 字段，否则会返回权限不足错误。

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
- `status` (string): 任务状态 (active, paused, completed, cancelled)
- `keyword` (string): 搜索关键词

**示例**:
```
GET /tasks/admin?status=active&page=1&pageSize=20
```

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
    "pageSize": 20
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

**状态值**:
- `active`: 上架
- `paused`: 暂停
- `completed`: 完成
- `cancelled`: 取消

**响应**:
```json
{
  "code": 200,
  "message": "任务状态更新成功"
}
```

### 3. 管理员删除任务

**接口**: `DELETE /tasks/admin/{id}`

**描述**: 管理员可以删除任意任务（软删除）

**响应**:
```json
{
  "code": 200,
  "message": "任务删除成功"
}
```

### 4. 管理员批量更新任务状态

**接口**: `POST /tasks/admin/batch`

**描述**: 管理员可以批量操作任意任务

**请求体**:
```json
{
  "task_ids": [1, 2, 3],
  "action": "pause"
}
```

**动作值**:
- `pause`: 批量暂停
- `resume`: 批量恢复（上架）
- `cancel`: 批量取消

**响应**:
```json
{
  "code": 200,
  "message": "批量操作成功"
}
```

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 400 | 参数错误 |
| 401 | 未授权 |
| 403 | 权限不足（需要管理员权限） |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 示例代码

### 获取所有任务（管理员）
```javascript
const response = await fetch('http://localhost:8080/api/v1/tasks/admin?page=1&pageSize=20', {
  method: 'GET',
  headers: {
    'Authorization': 'Bearer your_admin_jwt_token'
  }
});
```

### 管理员更新任务状态
```javascript
const response = await fetch('http://localhost:8080/api/v1/tasks/admin/1/status', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer your_admin_jwt_token'
  },
  body: JSON.stringify({
    "status": "paused"
  })
});
```

### 管理员批量操作任务
```javascript
const response = await fetch('http://localhost:8080/api/v1/tasks/admin/batch', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer your_admin_jwt_token'
  },
  body: JSON.stringify({
    "task_ids": [1, 2, 3],
    "action": "resume"
  })
});
```