# 面试管理API文档

## 服务前缀: interview_

## 接口概述
面试管理模块提供面试创建、查询、更新、状态管理等功能，支持面试安排的全生命周期管理。

## 接口列表

### 1. 创建面试
- **接口**: POST /api/v1/interviews
- **描述**: 创建新的面试安排
- **权限**: 需要认证
- **请求参数**:
  - taskId: 任务ID
  - applicantId: 申请者ID
  - scheduledTime: 面试时间
  - duration: 面试时长（分钟）
  - location: 面试地点
  - type: 面试类型（ONLINE/OFFLINE）
  - notes: 备注信息
- **响应**: 面试详情对象

### 2. 获取面试列表
- **接口**: GET /api/v1/interviews
- **描述**: 获取当前用户的面试列表
- **权限**: 需要认证
- **查询参数**:
  - page: 页码（默认1）
  - pageSize: 每页数量（默认10）
  - status: 面试状态筛选
  - type: 面试类型筛选
  - taskId: 任务ID筛选
- **响应**: 分页面试列表

### 3. 获取面试详情
- **接口**: GET /api/v1/interviews/:id
- **描述**: 获取指定面试的详细信息
- **权限**: 需要认证
- **响应**: 面试详情对象

### 4. 更新面试信息
- **接口**: PUT /api/v1/interviews/:id
- **描述**: 更新面试基本信息
- **权限**: 需要认证
- **请求参数**:
  - scheduledTime: 新的面试时间
  - duration: 新的面试时长
  - location: 新的面试地点
  - type: 新的面试类型
  - notes: 新的备注信息
- **响应**: 更新后的面试详情

### 5. 更新面试状态
- **接口**: PATCH /api/v1/interviews/:id/status
- **描述**: 更新面试状态
- **权限**: 需要认证
- **请求参数**:
  - status: 新状态（SCHEDULED/CONFIRMED/COMPLETED/CANCELLED/NO_SHOW）
- **响应**: 更新后的面试详情

### 6. 取消面试
- **接口**: DELETE /api/v1/interviews/:id
- **描述**: 取消面试安排
- **权限**: 需要认证
- **响应**: 取消成功确认

### 7. 获取我的面试
- **接口**: GET /api/v1/interviews/my
- **描述**: 获取与我相关的所有面试
- **权限**: 需要认证
- **响应**: 面试列表

### 8. 获取面试统计
- **接口**: GET /api/v1/interviews/statistics
- **描述**: 获取面试统计数据
- **权限**: 需要认证
- **响应**: 统计信息对象

### 9. 公开面试列表
- **接口**: GET /api/v1/interviews/public
- **描述**: 获取公开面试列表（无需认证）
- **权限**: 公开
- **响应**: 公开面试列表

### 10. 公开面试详情
- **接口**: GET /api/v1/interviews/public/:id
- **描述**: 获取公开面试详情（无需认证）
- **权限**: 公开
- **响应**: 面试详情对象

## 数据模型

### 面试状态枚举
- SCHEDULED: 已安排
- CONFIRMED: 已确认
- COMPLETED: 已完成
- CANCELLED: 已取消
- NO_SHOW: 未出席

### 面试类型枚举
- ONLINE: 线上面试
- OFFLINE: 线下面试

## 错误码说明
- 400: 请求参数错误
- 401: 未认证
- 403: 无权限访问
- 404: 面试不存在
- 500: 服务器内部错误