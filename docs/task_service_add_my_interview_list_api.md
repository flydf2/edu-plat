# Task Service - 添加"我的面试列表"接口

## 修改概述
为task-service添加了新的"我的面试列表"接口，支持多种筛选条件和排序功能。

## 修改时间
2025年1月21日

## 修改内容

### 1. 新增DTO结构
- 文件：`services/task-service/internal/dto/interview_dto.go`
- 新增：`MyInterviewQueryParams` 结构体
- 支持参数：
  - page: 页码
  - pageSize: 每页条数
  - keyword: 关键词搜索
  - status: 面试状态
  - startDate: 开始日期
  - endDate: 结束日期
  - sort: 排序字段
  - order: 排序方向

### 2. 新增Handler方法
- 文件：`services/task-service/internal/handler/interview_handler.go`
- 新增：`GetMyInterviewList` 方法
- 功能：处理"我的面试列表"请求
- 支持：参数解析、日期格式化、错误处理

### 3. 新增Service方法
- 文件：`services/task-service/internal/service/interview_service.go`
- 新增：`GetMyInterviewList` 方法
- 功能：业务逻辑处理
- 特性：
  - 关键词搜索（任务标题、申请备注、面试备注）
  - 日期范围筛选
  - 多字段排序
  - 分页查询

### 4. 新增路由
- 文件：`services/task-service/internal/handler/interview_routes.go`
- 新增：`GET /api/v1/interviews/my` 路由
- 权限：需要JWT认证

## 接口详情

### 请求URL
```
GET http://localhost:8080/api/v1/interviews/my
```

### 请求参数
| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| page | int | 否 | 1 | 页码 |
| pageSize | int | 否 | 10 | 每页条数 |
| keyword | string | 否 | - | 关键词搜索 |
| status | string | 否 | - | 面试状态 |
| startDate | string | 否 | - | 开始日期(YYYY-MM-DD) |
| sort | string | 否 | interview_time | 排序字段 |
| order | string | 否 | asc | 排序方向 |

### 响应格式
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "total": 100,
    "page": 1,
    "page_size": 10,
    "items": [...]
  }
}
```

## 技术特点
1. **避免嵌套查询**：使用JOIN进行关键词搜索，符合项目规范
2. **灵活排序**：支持多个字段的升序/降序排序
3. **高效分页**：使用LIMIT/OFFSET进行分页查询
4. **完整预加载**：预加载关联数据，减少N+1查询问题

## 测试建议
1. 测试不同参数组合的查询结果
2. 验证分页功能是否正常
3. 测试关键词搜索的准确性
4. 验证排序功能的正确性
5. 测试日期范围筛选功能

## 注意事项
1. 关键词搜索使用LIKE查询，性能可能受数据量影响
2. 日期参数需要符合YYYY-MM-DD格式
3. 排序字段有默认值，避免无效排序
4. 所有查询都需要用户认证
