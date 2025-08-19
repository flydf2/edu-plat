# Comment Service API Documentation

## 服务概述
评论服务提供课程评论、评分、回复等功能的RESTful API接口。

## 基础信息
- **服务名称**: comment-service
- **基础路径**: `/api/v1`
- **认证方式**: JWT Token (Bearer)
- **响应格式**: JSON

## 健康检查接口

### 获取服务健康状态
```
GET /health
GET /api/v1/courses/health
```

**响应示例**:
```json
{
  "status": "UP",
  "message": "Comment service is running normally"
}
```

## 公开接口 (无需认证)

### 1. 获取课程评论列表
```
GET /comments/course/:course_id
```

**参数说明**:
- `course_id` (路径参数): 课程ID
- `page` (查询参数): 页码，默认1
- `pageSize` (查询参数): 每页数量，默认10

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "course_id": 101,
        "user_id": 1001,
        "parent_id": 0,
        "content": "非常好的课程",
        "rating": 5.0,
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
      }
    ],
    "total": 25,
    "stat": {
      "average": 4.5,
      "count": 25,
      "five_star": 15,
      "four_star": 8,
      "three_star": 2,
      "two_star": 0,
      "one_star": 0
    },
    "rating": 4
  }
}
```

### 2. 获取带回复的课程评论
```
GET /comments/course-with-replies/:course_id
```

**参数说明**:
- `course_id` (路径参数): 课程ID
- `page` (查询参数): 页码，默认1
- `pageSize` (查询参数): 每页数量，默认10

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "course_id": 101,
        "user_id": 1001,
        "parent_id": 0,
        "content": "非常好的课程",
        "rating": 5.0,
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z",
        "replies": [
          {
            "id": 2,
            "course_id": 101,
            "user_id": 1002,
            "parent_id": 1,
            "content": "同意，内容很实用",
            "rating": 0,
            "created_at": "2024-01-15T11:00:00Z",
            "updated_at": "2024-01-15T11:00:00Z"
          }
        ]
      }
    ],
    "total": 20
  }
}
```

### 3. 获取单个评论详情
```
GET /comments/:id
```

**参数说明**:
- `id` (路径参数): 评论ID

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "course_id": 101,
    "user_id": 1001,
    "parent_id": 0,
    "content": "非常好的课程",
    "rating": 5.0,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

### 4. 获取评论的回复列表
```
GET /comments/:id/replies
```

**参数说明**:
- `id` (路径参数): 评论ID
- `page` (查询参数): 页码，默认1
- `pageSize` (查询参数): 每页数量，默认10

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 2,
        "course_id": 101,
        "user_id": 1002,
        "parent_id": 1,
        "content": "同意，内容很实用",
        "rating": 0,
        "created_at": "2024-01-15T11:00:00Z",
        "updated_at": "2024-01-15T11:00:00Z"
      }
    ],
    "total": 5
  }
}
```

### 5. 获取课程评分统计
```
GET /comments/rating/:course_id
```

**参数说明**:
- `course_id` (路径参数): 课程ID

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "average": 4.5,
    "count": 25,
    "five_star": 15,
    "four_star": 8,
    "three_star": 2,
    "two_star": 0,
    "one_star": 0
  }
}
```

## 受保护接口 (需要认证)

### 1. 创建评论
```
POST /comments
```

**请求头**:
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**请求体**:
```json
{
  "course_id": 101,
  "content": "这门课程非常实用",
  "rating": 5.0
}
```

**响应示例**:
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "id": 3,
    "course_id": 101,
    "user_id": 1001,
    "parent_id": 0,
    "content": "这门课程非常实用",
    "rating": 5.0,
    "created_at": "2024-01-15T12:00:00Z",
    "updated_at": "2024-01-15T12:00:00Z"
  }
}
```

### 2. 创建回复
```
POST /comments/replies
```

**请求头**:
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**请求体**:
```json
{
  "course_id": 101,
  "parent_id": 1,
  "content": "完全同意你的观点"
}
```

**响应示例**:
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "id": 4,
    "course_id": 101,
    "user_id": 1001,
    "parent_id": 1,
    "content": "完全同意你的观点",
    "rating": 0,
    "created_at": "2024-01-15T12:30:00Z",
    "updated_at": "2024-01-15T12:30:00Z"
  }
}
```

### 3. 更新评论
```
PUT /comments/:id
```

**请求头**:
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**参数说明**:
- `id` (路径参数): 评论ID

**请求体**:
```json
{
  "content": "更新后的评论内容",
  "rating": 4.5
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 3,
    "course_id": 101,
    "user_id": 1001,
    "parent_id": 0,
    "content": "更新后的评论内容",
    "rating": 4.5,
    "created_at": "2024-01-15T12:00:00Z",
    "updated_at": "2024-01-15T13:00:00Z"
  }
}
```

### 4. 删除评论
```
DELETE /comments/:id
```

**请求头**:
```
Authorization: Bearer <jwt_token>
```

**参数说明**:
- `id` (路径参数): 评论ID

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "Comment deleted successfully"
  }
}
```

### 5. 获取用户评论列表
```
GET /comments/user
```

**请求头**:
```
Authorization: Bearer <jwt_token>
```

**查询参数**:
- `page` (查询参数): 页码，默认1
- `pageSize` (查询参数): 每页数量，默认10

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 3,
        "course_id": 101,
        "user_id": 1001,
        "parent_id": 0,
        "content": "这门课程非常实用",
        "rating": 5.0,
        "created_at": "2024-01-15T12:00:00Z",
        "updated_at": "2024-01-15T12:00:00Z"
      }
    ],
    "total": 10
  }
}
```

## 数据模型

### Comment 评论模型
```go
type Comment struct {
    ID        int64     `json:"id"`
    CourseID  int64     `json:"course_id"`
    UserID    int64     `json:"user_id"`
    ParentID  int64     `json:"parent_id"` // 0表示主评论，>0表示回复
    Content   string    `json:"content"`
    Rating    float64   `json:"rating"`  // 0-5分
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    Replies   []*Comment `json:"replies,omitempty"` // 子评论
}
```

### RatingSummary 评分汇总模型
```go
type RatingSummary struct {
    ID        int64   `json:"id"`
    CourseID  int64   `json:"course_id"`
    Average   float64 `json:"average"`   // 平均评分
    Count     int     `json:"count"`     // 评分总数
    FiveStar  int     `json:"five_star"` // 5星数量
    FourStar  int     `json:"four_star"` // 4星数量
    ThreeStar int     `json:"three_star"`
    TwoStar   int     `json:"two_star"`
    OneStar   int     `json:"one_star"`
}
```

## 错误码说明

| 状态码 | 错误码 | 描述 |
|--------|--------|------|
| 200 | 200 | 请求成功 |
| 201 | 201 | 创建成功 |
| 400 | 400 | 请求参数错误 |
| 401 | 401 | 未授权，需要登录 |
| 403 | 403 | 无权限操作 |
| 404 | 404 | 资源不存在 |
| 500 | 500 | 服务器内部错误 |

## 使用示例

### 创建评论流程
1. 用户登录获取JWT Token
2. 使用Token调用创建评论接口
3. 系统验证用户身份和课程存在性
4. 创建评论并更新评分统计

### 获取评论列表流程
1. 调用课程评论列表接口
2. 系统返回分页评论数据
3. 包含评分统计和评论详情
4. 可进一步获取回复列表

## 注意事项
1. 只有主评论可以有评分，回复的rating字段为0
2. 用户可以修改和删除自己的评论
3. 删除评论会同时删除其所有回复
4. 评分范围必须在0-5之间
5. 回复的parent_id必须指向存在的评论ID