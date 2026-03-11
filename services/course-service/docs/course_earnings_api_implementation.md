# 课程服务收入管理API实现文档

## 概述

本文档记录了课程服务中收入管理API的实现详情，包括数据模型、存储库、服务层和HTTP处理器的具体实现。

## 数据模型

在 `internal/model/earnings.go` 中定义了以下收入相关的数据模型：

### 1. 枚举类型
- `EarningsStatus`：收入状态枚举（confirmed、pending）
- `WithdrawalStatus`：提现状态枚举（pending、processing、completed、failed、cancelled）
- `WithdrawalMethod`：提现方式枚举（bank、alipay、wechat）

### 2. 主要实体
- `TeacherEarnings`：教师收入记录表
- `TeacherWithdrawals`：教师提现记录表
- `TeacherEarningsStats`：教师收入统计表

## 存储库层

在 `internal/repository/` 目录下实现了收入数据访问相关的功能：

### earnings_repository.go
定义了 `EarningsRepository` 接口，包含以下主要方法：
- `GetEarningsOverview`：获取收入概览
- `GetCourseRankings`：获取课程收入排行
- `GetEarningsDetails`：获取收入明细
- `GetEarningsTrend`：获取收入趋势
- `GetBalance`：获取当前余额
- `GetWithdrawalHistory`：获取提现记录
- `SubmitWithdrawal`：提交提现申请
- `CancelWithdrawal`：取消提现申请
- `GetWithdrawalByID`：根据ID获取提现记录
- `UpdateWithdrawalStatus`：更新提现状态
- `GetEarningsReport`：获取收入统计报表

### earnings_repository_impl.go
实现了 `EarningsRepository` 接口，目前使用模拟数据提供所有功能的基础实现。

## 服务层

在 `internal/service/` 目录下实现了收入业务逻辑处理：

### earnings_service.go
定义了 `EarningsService` 接口，包含与存储库层相对应的方法，但增加了业务逻辑处理。

### earnings_service_impl.go
实现了 `EarningsService` 接口，处理日志记录、错误处理和业务逻辑验证。

## HTTP处理器

在 `internal/handler/earnings_handler.go` 中实现了HTTP请求处理：

### 路由注册
注册了以下API端点：
- `GET /teachers/:id/earnings/overview`：获取收入概览
- `GET /teachers/:id/earnings/courses/ranking`：获取课程收入排行
- `GET /teachers/:id/earnings/details`：获取收入明细
- `GET /teachers/:id/earnings/trend`：获取收入趋势
- `GET /teachers/:id/earnings/balance`：获取当前余额
- `GET /teachers/:id/earnings/withdrawals`：获取提现记录
- `POST /teachers/:id/earnings/withdrawals`：提交提现申请
- `DELETE /teachers/:id/earnings/withdrawals/:withdrawalId`：取消提现申请
- `GET /teachers/:id/earnings/export`：导出收入数据
- `GET /teachers/:id/earnings/report`：获取收入统计报表

### 请求处理
实现了所有注册路由的请求处理函数，包括参数解析、验证和响应生成。

## 实现特点

1. **模拟数据**：目前所有接口都使用模拟数据实现，便于前端开发和集成测试
2. **分页支持**：所有列表查询都支持分页参数
3. **日期范围查询**：支持按日期范围查询收入数据
4. **权限控制**：所有接口都通过 `middleware.Auth()` 进行身份验证
5. **日志记录**：每个关键操作都记录了详细的日志信息
6. **错误处理**：提供了统一的错误处理机制
7. **文件导出**：支持将收入数据导出为CSV格式

## 后续优化方向

1. 接入实际数据库，替换模拟数据
2. 实现更复杂的收入计算逻辑
3. 增加数据缓存机制，提高查询性能
4. 实现提现审核流程
5. 增加收入预测和分析功能

## 版本信息

- 实现日期：2024-06-01
- 版本：v1.0.0

## 作者

AI助手