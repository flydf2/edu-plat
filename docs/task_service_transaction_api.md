# 交易管理API文档

## 服务前缀: transaction_

## 接口概述
交易管理模块提供交易记录创建、查询、状态更新、支付处理、退款处理等功能，支持完整的交易生命周期管理。

## 接口列表

### 1. 创建交易记录
- **接口**: POST /api/v1/transactions
- **描述**: 创建新的交易记录
- **权限**: 需要认证
- **请求参数**:
  - taskId: 关联任务ID
  - type: 交易类型（INCOME/EXPENSE）
  - amount: 交易金额
  - currency: 货币类型（默认CNY）
  - paymentMethod: 支付方式（WECHAT/ALIPAY/BANK_CARD/CASH）
  - description: 交易描述
  - dueDate: 到期时间
- **响应**: 交易详情对象

### 2. 获取交易列表
- **接口**: GET /api/v1/transactions
- **描述**: 获取当前用户的交易列表
- **权限**: 需要认证
- **查询参数**:
  - page: 页码（默认1）
  - pageSize: 每页数量（默认10）
  - type: 交易类型筛选
  - status: 交易状态筛选
  - taskId: 任务ID筛选
  - startDate: 开始日期
  - endDate: 结束日期
- **响应**: 分页交易列表

### 3. 获取交易详情
- **接口**: GET /api/v1/transactions/:id
- **描述**: 获取指定交易的详细信息
- **权限**: 需要认证
- **响应**: 交易详情对象，包含支付记录

### 4. 更新交易状态
- **接口**: PATCH /api/v1/transactions/:id/status
- **描述**: 更新交易状态
- **权限**: 需要认证
- **请求参数**:
  - status: 新状态（PENDING/COMPLETED/FAILED/CANCELLED/REFUNDED）
- **响应**: 更新后的交易详情

### 5. 创建支付记录
- **接口**: POST /api/v1/transactions/:id/payments
- **描述**: 为交易创建支付记录
- **权限**: 需要认证
- **请求参数**:
  - amount: 支付金额
  - paymentMethod: 支付方式
- **响应**: 支付记录详情

### 6. 获取支付详情
- **接口**: GET /api/v1/transactions/payments/:paymentId
- **描述**: 获取支付记录详情
- **权限**: 需要认证
- **响应**: 支付记录详情

### 7. 处理退款
- **接口**: POST /api/v1/transactions/:id/refunds
- **描述**: 为交易处理退款
- **权限**: 需要认证
- **请求参数**:
  - amount: 退款金额
  - reason: 退款原因
- **响应**: 退款记录详情

### 8. 获取交易统计
- **接口**: GET /api/v1/transactions/statistics
- **描述**: 获取交易统计数据
- **权限**: 需要认证
- **响应**: 统计信息对象，包含总收入、总支出、余额等

### 9. 获取账户余额
- **接口**: GET /api/v1/transactions/balance
- **描述**: 获取当前账户余额
- **权限**: 需要认证
- **响应**: 余额信息对象

## 数据模型

### 交易类型枚举
- INCOME: 收入
- EXPENSE: 支出

### 交易状态枚举
- PENDING: 待处理
- COMPLETED: 已完成
- FAILED: 失败
- CANCELLED: 已取消
- REFUNDED: 已退款

### 支付方式枚举
- WECHAT: 微信支付
- ALIPAY: 支付宝
- BANK_CARD: 银行卡
- CASH: 现金

### 支付状态枚举
- PENDING: 待支付
- COMPLETED: 已完成
- FAILED: 支付失败
- CANCELLED: 已取消

### 退款状态枚举
- PENDING: 待处理
- COMPLETED: 已完成
- FAILED: 退款失败

## 交易统计信息
- totalIncome: 总收入
- totalExpense: 总支出
- balance: 账户余额
- pendingTransactions: 待处理交易数
- completedTransactions: 已完成交易数
- monthlyIncome: 本月收入
- monthlyExpense: 本月支出

## 错误码说明
- 400: 请求参数错误
- 401: 未认证
- 403: 无权限访问
- 404: 交易不存在
- 409: 状态冲突（如重复支付）
- 422: 业务规则验证失败
- 500: 服务器内部错误