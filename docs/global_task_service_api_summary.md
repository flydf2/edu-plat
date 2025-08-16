# Task Service API 总览文档

## 项目概述
Task Service 是一个综合性的任务管理服务，提供任务管理、申请管理、面试管理、位置管理和交易管理五大核心模块。

## 服务架构
- **服务名称**: task-service
- **基础路径**: /api/v1
- **认证方式**: JWT Token
- **跨域支持**: 已启用CORS

## 模块划分

### 1. 任务管理模块 (Task)
- **基础路径**: /api/v1/tasks
- **功能**: 任务创建、查询、更新、删除、状态管理
- **文档**: task_service_task_api.md

### 2. 申请管理模块 (Application)
- **基础路径**: /api/v1/applications
- **功能**: 申请提交、审批、状态跟踪
- **文档**: task_service_application_api.md

### 3. 面试管理模块 (Interview)
- **基础路径**: /api/v1/interviews
- **功能**: 面试安排、状态管理、通知
- **文档**: task_service_interview_api.md

### 4. 位置管理模块 (Location)
- **基础路径**: /api/v1/locations
- **功能**: 位置信息管理、地址验证、附近搜索
- **文档**: task_service_location_api.md

### 5. 交易管理模块 (Transaction)
- **基础路径**: /api/v1/transactions
- **功能**: 交易记录、支付处理、退款管理、财务统计
- **文档**: task_service_transaction_api.md

## 通用规范

### 认证方式
所有需要认证的接口都需要在请求头中添加:
```
Authorization: Bearer <JWT_TOKEN>
```

### 响应格式
所有API响应遵循统一格式:
```json
{
  "code": 200,
  "message": "success",
  "data": { ... },
  "timestamp": 1234567890
}
```

### 分页参数
支持分页的接口使用以下参数:
- `page`: 页码，从1开始
- `pageSize`: 每页数量，默认10

### 错误码
- 200: 成功
- 400: 请求参数错误
- 401: 未认证
- 403: 无权限
- 404: 资源不存在
- 500: 服务器内部错误

## 前端集成

### API客户端文件
- `/frontend/src/api/task-service.ts` - 统一的API调用接口
- `/frontend/src/api/mock/task-service-mock.ts` - Mock数据接口

### 数据类型定义
所有接口的数据类型已在以下文件中定义:
- `/services/task-service/internal/dto/` - Go DTO定义
- `/frontend/src/api/` - TypeScript类型定义

## 开发状态
✅ 任务管理 - 已完成
✅ 申请管理 - 已完成
✅ 面试管理 - 已完成
✅ 位置管理 - 已完成
✅ 交易管理 - 已完成
✅ API文档 - 已完成
✅ Mock数据 - 已完成

## 后续计划
1. 集成测试
2. 性能优化
3. 缓存策略
4. 监控告警
5. 日志优化