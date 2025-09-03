# Etinstitu Service API 接口概览

## 服务信息

- **服务名称**: Etinstitu Service
- **端口**: 8098
- **基础路径**: `/api/v1`
- **健康检查**: `GET /health`

## 接口列表

### 机构管理 (Institutions)

| 方法 | 接口 | 描述 |
|------|------|------|
| POST | `/institutions` | 创建机构 |
| GET | `/institutions/{id}` | 获取机构详情 |
| GET | `/institutions` | 获取机构列表 |
| PUT | `/institutions/{id}` | 更新机构 |
| DELETE | `/institutions/{id}` | 删除机构 |
| DELETE | `/institutions/batch` | 批量删除机构 |
| PUT | `/institutions/status` | 更新机构状态 |
| PUT | `/institutions/{id}/sort-weight` | 更新排序权重 |
| GET | `/institutions/hot` | 获取热门机构 |
| GET | `/institutions/recommended` | 获取推荐机构 |
| GET | `/institutions/statistics` | 获取统计数据 |

### 课程管理 (Courses)

| 方法 | 接口 | 描述 |
|------|------|------|
| POST | `/courses` | 创建课程 |
| GET | `/courses/{id}` | 获取课程详情 |
| GET | `/courses` | 获取课程列表 |
| PUT | `/courses/{id}` | 更新课程 |
| DELETE | `/courses/{id}` | 删除课程 |
| DELETE | `/courses/batch` | 批量删除课程 |
| PUT | `/courses/status` | 更新课程状态 |
| PUT | `/courses/{id}/sort` | 更新排序权重 |
| GET | `/courses/hot` | 获取热门课程 |
| GET | `/courses/recommended` | 获取推荐课程 |
| GET | `/courses/statistics` | 获取统计数据 |

### 课时管理 (Lessons)

| 方法 | 接口 | 描述 |
|------|------|------|
| POST | `/lessons` | 创建课时 |
| GET | `/lessons/{id}` | 获取课时详情 |
| GET | `/lessons` | 获取课时列表 |
| GET | `/lessons/course/{courseId}` | 获取课程课时列表 |
| PUT | `/lessons/{id}` | 更新课时 |
| DELETE | `/lessons/{id}` | 删除课时 |
| DELETE | `/lessons/batch` | 批量删除课时 |
| PUT | `/lessons/status` | 更新课时状态 |
| PUT | `/lessons/{id}/sort` | 更新排序权重 |
| PUT | `/lessons/orders` | 更新课时顺序 |
| GET | `/lessons/statistics` | 获取统计数据 |

## 通用查询参数

### 分页参数
- `pageNum`: 页码（从1开始）
- `pageSize`: 每页大小（默认20）

### 排序参数
- `sortBy`: 排序字段
- `sortOrder`: 排序方向（asc/desc）

### 筛选参数
- `name`: 名称模糊搜索
- `status`: 状态筛选
- `type`: 类型筛选

## 响应格式

```json
{
  "success": true,
  "code": 200,
  "message": "操作成功",
  "data": {}
}
```

## 状态码

- `200`: 成功
- `201`: 创建成功
- `400`: 请求参数错误
- `404`: 资源不存在
- `500`: 服务器内部错误

## 快速测试

### 健康检查
```bash
curl http://localhost:8098/health
```

### 获取机构列表
```bash
curl "http://localhost:8098/api/v1/institutions?pageNum=1&pageSize=10"
```

### 获取课程列表
```bash
curl "http://localhost:8098/api/v1/courses?pageNum=1&pageSize=10"
```

### 获取课时列表
```bash
curl "http://localhost:8098/api/v1/lessons?pageNum=1&pageSize=10"
```
