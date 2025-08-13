### 评论服务 API 文档

## 概述
评论服务提供了课程评论和评分相关的API接口，允许用户创建、获取、更新和删除评论，以及获取课程评分信息。本文档详细描述了API端点、数据模型和前端集成方式。
评论服务提供了课程评论和评分相关的API接口，允许用户创建、获取、更新和删除评论，以及获取课程评分信息。

## 基础信息
- **服务名称**: Comment Service
- **基础URL**: `http://localhost:8087/api/v1/comments`
- **通信协议**: HTTP
- **认证方式**: JWT Token
- **前端集成**: 已集成到课程详情页面(`/src/views/student/CourseDetail.vue`)，用户可以查看评论和提交新评论

## 目录结构
```
/System/Volumes/Data/webcode/service-edt-plat/services/comment-service/
├── cmd/
├── configs/
├── internal/
│   ├── handler/
│   │   ├── comment_handler.go
│   │   └── health_handler.go
│   ├── model/
│   │   └── comment.go
│   ├── repository/
│   └── service/
└── pkg/
```

## 数据模型
### Comment (评论)
```go
type Comment struct {
    ID        int64          `json:"id"`
    CourseID  int64          `json:"course_id"`
    UserID    int64          `json:"user_id"`
    Content   string         `json:"content"`
    Rating    float64        `json:"rating"` // 0-5分
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt *time.Time     `json:"deleted_at,omitempty"`
}
```

### RatingSummary (评分汇总)
```go
type RatingSummary struct {
    ID        int64     `json:"id"`
    CourseID  int64     `json:"course_id"`
    Average   float64   `json:"average"` // 平均评分
    Count     int       `json:"count"`    // 评分总数
    FiveStar  int       `json:"five_star"` // 5星数量
    FourStar  int       `json:"four_star"` // 4星数量
    ThreeStar int       `json:"three_star"` // 3星数量
    TwoStar   int       `json:"two_star"` // 2星数量
    OneStar   int       `json:"one_star"` // 1星数量
    UpdatedAt time.Time `json:"updated_at"`
}
```

## API 端点

### 健康检查
#### GET /health
- **描述**: 检查服务是否正常运行
- **认证**: 不需要
- **响应示例**: 
```json
{
    "status": "UP",
    "message": "Comment service is running normally"
}
```

#### GET /api/v1/comments/health
- **描述**: 课程服务兼容的健康检查端点
- **认证**: 不需要
- **响应示例**: 
```json
{
    "status": "UP",
    "message": "Comment service is running normally"
}
```

### 评论管理
#### POST /comments
- **描述**: 创建新评论
- **认证**: 需要 JWT Token
- **请求体**: 
```json
{
    "course_id": 1,
    "content": "这门课非常好！",
    "rating": 4.5
}
```
- **响应示例**: 
```json
{
    "code": 201,
    "message": "success",
    "data": {
        "id": 1,
        "course_id": 1,
        "user_id": 123,
        "content": "这门课非常好！",
        "rating": 4.5,
        "created_at": "2023-11-15T10:30:00Z",
        "updated_at": "2023-11-15T10:30:00Z",
        "deleted_at": null
    }
}
```

#### GET /comments/course/{course_id}
- **描述**: 根据课程ID获取评论列表
- **认证**: 不需要
- **参数**: 
  - `course_id`: 课程ID (路径参数)
  - `page`: 页码 (查询参数, 默认1)
  - `pageSize`: 每页数量 (查询参数, 默认10)
- **响应示例**: 
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "list": [
            {
                "id": 1,
                "course_id": 1,
                "user_id": 123,
                "content": "这门课非常好！",
                "rating": 4.5,
                "created_at": "2023-11-15T10:30:00Z",
                "updated_at": "2023-11-15T10:30:00Z",
                "deleted_at": null
            }
        ],
        "total": 1
    }
}
```

#### GET /comments/user
- **描述**: 获取当前用户的评论列表
- **认证**: 需要 JWT Token
- **参数**: 
  - `page`: 页码 (查询参数, 默认1)
  - `pageSize`: 每页数量 (查询参数, 默认10)
- **响应示例**: 
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "list": [
            {
                "id": 1,
                "course_id": 1,
                "user_id": 123,
                "content": "这门课非常好！",
                "rating": 4.5,
                "created_at": "2023-11-15T10:30:00Z",
                "updated_at": "2023-11-15T10:30:00Z",
                "deleted_at": null
            }
        ],
        "total": 1
    }
}
```

#### PUT /comments/{id}
- **描述**: 更新评论
- **认证**: 需要 JWT Token
- **参数**: 
  - `id`: 评论ID (路径参数)
- **请求体**: 
```json
{
    "content": "更新后的评论内容",
    "rating": 5.0
}
```
- **响应示例**: 
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "id": 1,
        "course_id": 1,
        "user_id": 123,
        "content": "更新后的评论内容",
        "rating": 5.0,
        "created_at": "2023-11-15T10:30:00Z",
        "updated_at": "2023-11-15T11:00:00Z",
        "deleted_at": null
    }
}
```

#### DELETE /comments/{id}
- **描述**: 删除评论
- **认证**: 需要 JWT Token
- **参数**: 
  - `id`: 评论ID (路径参数)
- **响应示例**: 
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "message": "Comment deleted successfully"
    }
}
```

### 评分管理
#### GET /comments/rating/{course_id}
- **描述**: 获取课程评分
- **认证**: 不需要
- **参数**: 
  - `course_id`: 课程ID (路径参数)
- **响应示例**: 
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "id": 1,
        "course_id": 1,
        "average": 4.7,
        "count": 100,
        "five_star": 60,
        "four_star": 30,
        "three_star": 10,
        "two_star": 0,
        "one_star": 0,
        "updated_at": "2023-11-15T10:30:00Z"
    }
}
```

## 错误码说明
| 状态码 | 描述 |
|--------|------|
| 200    | 请求成功 |
| 201    | 创建成功 |
| 400    | 请求参数错误 |
| 401    | 未授权 |
| 403    | 权限不足 |
| 404    | 资源不存在 |
| 500    | 服务器内部错误 |

## 认证说明
- 所有需要认证的API端点都需要在请求头中添加 `Authorization: Bearer {token}`
- Token有效期为24小时

## 版本历史
- v1.0.0 (2023-11-15): 初始版本，包含基本的评论和评分功能
- v1.1.0 (当前): 集成到前端课程详情页面，实现了评论列表展示和评论提交功能

## 前端集成说明
### 课程详情页面集成
1. **文件路径**: `/src/views/student/CourseDetail.vue`
2. **功能实现**: 
   - 评论列表展示，支持分页和筛选
   - 评论提交表单，包含评分和评论内容
   - 表单验证和提交状态管理
3. **API调用**: 
   - `commentAPI.getCourseComments`: 获取课程评论列表
   - `commentAPI.createComment`: 提交新评论
4. **组件使用**: 
   - `ElForm`: 评论表单
   - `ElRate`: 评分组件
   - `ElPagination`: 分页组件

## 联系信息
如有问题，请联系技术支持 team@edt-platform.com