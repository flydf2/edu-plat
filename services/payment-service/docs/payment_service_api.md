# 支付服务 API 文档

## 1. 服务概述

支付服务（Payment Service）是一个负责处理支付相关操作的微服务，支持多种支付渠道，包括微信支付、支付宝、银行卡支付和线下支付。该服务提供了完整的支付生命周期管理，包括支付创建、查询、退款处理等功能。

## 2. 技术栈

- 语言：Go
- 框架：
  - HTTP 服务：Gin
  - gRPC 服务：Protocol Buffers
- 数据库：MySQL
- 缓存：Redis
- 日志：Zap
- 认证：JWT

## 3. 服务架构

### 3.1 模块结构

```
services/payment-service/
├── cmd/                    # 命令行入口
│   ├── grpc-server/        # gRPC 服务入口
│   └── http/               # HTTP 服务入口
├── internal/               # 内部代码
│   ├── config/             # 配置管理
│   ├── dto/                # 数据传输对象
│   ├── grpc/               # gRPC 相关代码
│   ├── handler/            # HTTP 处理器
│   ├── middleware/         # 中间件
│   ├── model/              # 数据模型
│   ├── repository/         # 数据访问层
│   └── service/            # 业务逻辑层
├── migrations/             # 数据库迁移
├── pkg/                    # 公共包
├── remote/                 # 远程服务调用
└── docs/                   # 文档
```

## 4. gRPC 接口

### 4.1 服务定义

```proto
service PaymentService {
  // 创建支付
  rpc CreatePayment(CreatePaymentRequest) returns (CreatePaymentResponse);

  // 获取支付详情
  rpc GetPayment(GetPaymentRequest) returns (GetPaymentResponse);

  // 获取订单的支付记录
  rpc GetPaymentsByOrderID(GetPaymentsByOrderIDRequest) returns (GetPaymentsByOrderIDResponse);

  // 获取用户的支付记录
  rpc GetUserPayments(GetUserPaymentsRequest) returns (GetUserPaymentsResponse);

  // 处理支付结果
  rpc HandlePaymentResult(HandlePaymentResultRequest) returns (HandlePaymentResultResponse);

  // 发起退款
  rpc InitiateRefund(InitiateRefundRequest) returns (InitiateRefundResponse);

  // 处理退款结果
  rpc HandleRefundResult(HandleRefundResultRequest) returns (HandleRefundResultResponse);

  // 确认线下支付
  rpc ConfirmOfflinePayment(ConfirmOfflinePaymentRequest) returns (ConfirmOfflinePaymentResponse);

  // 获取支付方式
  rpc GetPaymentMethods(google.protobuf.Empty) returns (GetPaymentMethodsResponse);
}
```

### 4.2 数据类型

#### 4.2.1 枚举类型

| 枚举名称 | 描述 | 值 |
|---------|------|----|
| PaymentChannel | 支付渠道 | UNSPECIFIED(0), WECHAT(1), ALIPAY(2), CARD(3), OFFLINE(4) |
| PaymentStatus | 支付状态 | UNSPECIFIED(0), PENDING(1), COMPLETED(2), FAILED(3), REFUNDED(4), PARTIALLY_REFUNDED(5) |

#### 4.2.2 请求/响应消息

- **CreatePaymentRequest**：创建支付请求
- **CreatePaymentResponse**：创建支付响应
- **GetPaymentRequest**：获取支付详情请求
- **GetPaymentResponse**：获取支付详情响应
- **GetPaymentsByOrderIDRequest**：获取订单支付记录请求
- **GetPaymentsByOrderIDResponse**：获取订单支付记录响应
- **GetUserPaymentsRequest**：获取用户支付记录请求
- **GetUserPaymentsResponse**：获取用户支付记录响应
- **HandlePaymentResultRequest**：处理支付结果请求
- **HandlePaymentResultResponse**：处理支付结果响应
- **InitiateRefundRequest**：发起退款请求
- **InitiateRefundResponse**：发起退款响应
- **HandleRefundResultRequest**：处理退款结果请求
- **HandleRefundResultResponse**：处理退款结果响应
- **ConfirmOfflinePaymentRequest**：确认线下支付请求
- **ConfirmOfflinePaymentResponse**：确认线下支付响应
- **GetPaymentMethodsResponse**：获取支付方式响应

## 5. HTTP 接口

### 5.1 公开路由

| 路径 | 方法 | 描述 | 请求体 (JSON) | 成功响应 (200 OK) |
|------|------|------|----------------|-------------------|
| `/api/v1/payments/callback` | POST | 支付回调 | 依赖支付渠道 | `{"code": "SUCCESS", "message": "处理成功"}` |
| `/api/v1/payments/refund/callback` | POST | 退款回调 | 依赖支付渠道 | `{"code": "SUCCESS", "message": "处理成功"}` |
| `/api/v1/payments/methods` | GET | 获取支付方式 | N/A | `{"list": [{"id": 1, "name": "微信支付", "code": "wechat"}, ...]}` |

### 5.2 受保护路由（需要 JWT 认证）

| 路径 | 方法 | 描述 | 请求体 (JSON) | 成功响应 (200 OK) |
|------|------|------|----------------|-------------------|
| `/api/v1/payments` | POST | 创建支付 | `{"order_id": 1, "amount": 100.0, "channel": "wechat"}` | `{"id": 1, "order_id": 1, "user_id": 1, "amount": 100.0, "status": "PENDING", "channel": "wechat", ...}` |
| `/api/v1/payments/:id` | GET | 获取支付详情 | N/A | `{"id": 1, "order_id": 1, "user_id": 1, "amount": 100.0, "status": "COMPLETED", "channel": "wechat", ...}` |
| `/api/v1/payments/order/:order_id` | GET | 获取订单支付记录 | N/A | `[{"id": 1, "order_id": 1, "user_id": 1, "amount": 100.0, "status": "COMPLETED", "channel": "wechat", ...}]` |
| `/api/v1/payments/user` | GET | 获取用户支付记录 | N/A | `[{"id": 1, "order_id": 1, "user_id": 1, "amount": 100.0, "status": "COMPLETED", "channel": "wechat", ...}]` |
| `/api/v1/payments/:id/refund` | POST | 发起退款 | `{"payment_id": 1, "refund_amount": 50.0, "reason": "退款原因"}` | `{"success": true}` |
| `/api/v1/payments/:id/confirm-offline` | POST | 确认线下支付 | `{"order_id": 1, "payment_id": 1}` | `{"success": true, "message": "线下支付确认成功"}` |

## 6. 数据结构

### 6.1 支付对象

| 字段 | 类型 | 描述 |
|------|------|------|
| id | int64 | 支付ID |
| order_id | int64 | 订单ID |
| user_id | int64 | 用户ID |
| amount | float64 | 支付金额 |
| status | string | 支付状态 |
| channel | string | 支付渠道 |
| transaction_id | string | 交易ID |
| channel_trade_no | string | 渠道交易号 |
| payment_time | *time.Time | 支付时间 |
| refund_amount | float64 | 退款金额 |
| created_at | time.Time | 创建时间 |
| updated_at | time.Time | 更新时间 |

### 6.2 支付方式

| 字段 | 类型 | 描述 |
|------|------|------|
| id | int64 | 支付方式ID |
| name | string | 支付方式名称 |
| code | string | 支付方式代码 |

## 7. 错误处理

### 7.1 标准错误响应格式

```json
{
  "code": 400,
  "message": "错误消息",
  "data": {
    "error": "详细错误信息"
  }
}
```

### 7.2 常见错误码

| 状态码 | 描述 |
|--------|------|
| 400 | 请求参数错误 |
| 401 | 未授权访问 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 8. 示例

### 8.1 创建支付

**请求**：
```http
POST /api/v1/payments
Content-Type: application/json
Authorization: Bearer <token>

{
  "order_id": 123,
  "amount": 99.99,
  "channel": "wechat"
}
```

**响应**：
```json
{
  "code": 201,
  "message": "success",
  "data": {
    "id": 1,
    "order_id": 123,
    "user_id": 456,
    "amount": 99.99,
    "status": "PENDING",
    "channel": "wechat",
    "transaction_id": "",
    "channel_trade_no": "",
    "payment_time": null,
    "refund_amount": 0,
    "created_at": "2023-11-22T10:00:00Z",
    "updated_at": "2023-11-22T10:00:00Z"
  }
}
```

### 8.2 获取支付详情

**请求**：
```http
GET /api/v1/payments/1
Authorization: Bearer <token>
```

**响应**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "order_id": 123,
    "user_id": 456,
    "amount": 99.99,
    "status": "COMPLETED",
    "channel": "wechat",
    "transaction_id": "TXN123456",
    "channel_trade_no": "WX123456",
    "payment_time": "2023-11-22T10:05:00Z",
    "refund_amount": 0,
    "created_at": "2023-11-22T10:00:00Z",
    "updated_at": "2023-11-22T10:05:00Z"
  }
}
```

### 8.3 发起退款

**请求**：
```http
POST /api/v1/payments/1/refund
Content-Type: application/json
Authorization: Bearer <token>

{
  "payment_id": 1,
  "refund_amount": 50.0,
  "reason": "商品质量问题"
}
```

**响应**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "success": true
  }
}
```

## 9. 安全注意事项

1. **认证**：所有非公开接口都需要 JWT 认证
2. **支付回调**：需要验证回调签名，确保回调来源合法
3. **金额验证**：服务端需要对支付金额进行验证，防止篡改
4. **幂等性**：支付操作需要保证幂等性，防止重复支付
5. **敏感信息**：交易号、渠道交易号等敏感信息需要妥善保护

## 10. 部署与集成

### 10.1 配置文件

服务配置文件位于 `configs/config.yaml`，包含以下主要配置：
- 数据库连接信息
- Redis 连接信息
- JWT 配置
- 日志配置
- 服务器配置
- 外部服务 URL

### 10.2 启动服务

#### HTTP 服务
```bash
cd services/payment-service
go run cmd/http/main.go
```

#### gRPC 服务
```bash
cd services/payment-service
go run cmd/grpc-server/main.go
```

## 11. 监控与日志

- **日志**：使用 Zap 日志库，支持不同级别的日志输出
- **追踪**：支持 OpenTelemetry 追踪
- **健康检查**：提供 `/health` 端点用于健康检查

## 12. 版本历史

| 版本 | 日期 | 描述 |
|------|------|------|
| 1.0.0 | 2023-11-22 | 初始版本 |
