# 课程服务 API 更新文档

## 新增功能

### 1. 课程时间安排功能

#### API 端点
- `GET /courses/date-range` - 按日期范围查询课程

#### 请求参数
- `start_date`: 开始日期 (格式: YYYY-MM-DD, 可选, 默认: 今天)
- `end_date`: 结束日期 (格式: YYYY-MM-DD, 可选, 默认: 今天+30天)
- `page`: 页码 (可选, 默认: 1)
- `pageSize`: 每页数量 (可选, 默认: 10)

#### 响应示例
```json
{
  "data": [
    {
      "id": 1,
      "title": "Go 编程基础",
      "description": "Go语言入门课程",
      "cover_image": "https://example.com/images/go-basics.jpg",
      "price": 99.0,
      "status": "published",
      "start_date": "2023-11-01",
      "end_date": "2023-12-31",
      "created_at": "2023-10-15T08:30:00Z",
      "updated_at": "2023-10-15T08:30:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "pageSize": 10,
  "date_range": {
    "start": "2023-11-01",
    "end": "2023-12-31"
  }
}
```

### 2. 课程状态管理功能

#### API 端点
- `PATCH /courses/:id/status` - 更新课程状态

#### 请求参数
- `id`: 课程ID (路径参数)
- `status`: 课程状态 (请求体参数, 可选值: `draft`, `published`, `archived`)

#### 响应示例
```json
{
  "message": "Course status updated successfully",
  "course_id": 1,
  "status": "published"
}
```

### 3. 课程推荐功能

#### API 端点
- `GET /courses/recommended` - 获取推荐课程

#### 请求参数
- `page`: 页码 (可选, 默认: 1)
- `pageSize`: 每页数量 (可选, 默认: 10)
- `userID`: 用户ID (可选, 通过认证上下文获取)

#### 响应示例
```json
{
  "data": [
    {
      "id": 2,
      "title": "Python 数据分析",
      "description": "使用Python进行数据分析的实战课程",
      "cover_image": "https://example.com/images/python-data.jpg",
      "price": 129.0,
      "status": "published",
      "start_date": "2023-11-15",
      "end_date": "2024-01-15",
      "created_at": "2023-10-20T09:15:00Z",
      "updated_at": "2023-10-20T09:15:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "pageSize": 10
}
```

## 数据模型变更

### Course 模型新增字段
- `start_date`: 课程开始日期
- `end_date`: 课程结束日期

## 注意事项
1. 所有日期参数格式均为 `YYYY-MM-DD`
2. 课程状态更新需要认证权限
3. 推荐课程功能会根据用户历史报名记录提供个性化推荐，如果没有用户信息或报名记录，则返回热门课程