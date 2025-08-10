# 支付服务 API 文档

## 概述
支付服务提供了创建支付、查询支付记录、发起退款以及处理支付和退款回调等功能。所有受保护的API需要进行JWT认证。

## 基础信息

### 服务URL
- 开发环境: http://localhost:8083
- 生产环境: https://api.edt-platform.com/payment

### 认证方式
- JWT认证: 所有受保护的API需要在请求头中携带 `Authorization: Bearer {token}`

## API 接口

### 1. 创建支付

**说明**: 创建一个新的支付订单

**地址**: `POST /api/v1/payments`

**权限**: 已认证用户

**请求参数**: 
```json
{
  "order_id": 12345,       // 订单ID，必填
  "amount": 99.99,         // 支付金额，必填，大于0
  "channel": "wechat"      // 支付渠道，必填，可选值: wechat, alipay, card
}
```

**成功响应**: 
```json
{
  "id": 1,                 // 支付ID
  "order_id": 12345,       // 订单ID
  "user_id": 6789,         // 用户ID
  "amount": 99.99,         // 支付金额
  "status": "PENDING",    // 支付状态
  "channel": "wechat",    // 支付渠道
  "transaction_id": "TX123456", // 交易ID
  "channel_trade_no": "", // 渠道交易号
  "payment_time": null,    // 支付时间
  "refund_amount": 0.0,    // 退款金额
  "created_at": "2023-11-23T10:00:00Z", // 创建时间
  "updated_at": "2023-11-23T10:00:00Z"  // 更新时间
}
```

**错误响应**: 
- 400 Bad Request: 无效的请求参数
- 401 Unauthorized: 未授权访问
- 500 Internal Server Error: 创建支付失败

### 2. 获取支付详情

**说明**: 获取指定ID的支付详情

**地址**: `GET /api/v1/payments/:id`

**权限**: 已认证用户

**路径参数**: 
- `id`: 支付ID

**成功响应**: 
```json
{
  "id": 1,                 // 支付ID
  "order_id": 12345,       // 订单ID
  "user_id": 6789,         // 用户ID
  "amount": 99.99,         // 支付金额
  "status": "PAID",       // 支付状态
  "channel": "wechat",    // 支付渠道
  "transaction_id": "TX123456", // 交易ID
  "channel_trade_no": "WX123456", // 渠道交易号
  "payment_time": "2023-11-23T10:05:00Z", // 支付时间
  "refund_amount": 0.0,    // 退款金额
  "created_at": "2023-11-23T10:00:00Z", // 创建时间
  "updated_at": "2023-11-23T10:05:00Z"  // 更新时间
}
```

**错误响应**: 
- 400 Bad Request: 无效的支付ID
- 401 Unauthorized: 未授权访问
- 404 Not Found: 支付不存在
- 500 Internal Server Error: 获取支付详情失败

### 3. 获取订单的支付记录

**说明**: 获取指定订单ID的所有支付记录

**地址**: `GET /api/v1/payments/order/:order_id`

**权限**: 已认证用户

**路径参数**: 
- `order_id`: 订单ID

**成功响应**: 
```json
[
  {
    "id": 1,                 // 支付ID
    "order_id": 12345,       // 订单ID
    "user_id": 6789,         // 用户ID
    "amount": 99.99,         // 支付金额
    "status": "PAID",       // 支付状态
    "channel": "wechat",    // 支付渠道
    "transaction_id": "TX123456", // 交易ID
    "channel_trade_no": "WX123456", // 渠道交易号
    "payment_time": "2023-11-23T10:05:00Z", // 支付时间
    "refund_amount": 0.0,    // 退款金额
    "created_at": "2023-11-23T10:00:00Z", // 创建时间
    "updated_at": "2023-11-23T10:05:00Z"  // 更新时间
  }
]
```

**错误响应**: 
- 400 Bad Request: 无效的订单ID
- 401 Unauthorized: 未授权访问
- 500 Internal Server Error: 获取支付记录失败

### 4. 获取用户的支付记录

**说明**: 获取当前用户的所有支付记录

**地址**: `GET /api/v1/payments/user`

**权限**: 已认证用户

**成功响应**: 
```json
[
  {
    "id": 1,                 // 支付ID
    "order_id": 12345,       // 订单ID
    "user_id": 6789,         // 用户ID
    "amount": 99.99,         // 支付金额
    "status": "PAID",       // 支付状态
    "channel": "wechat",    // 支付渠道
    "transaction_id": "TX123456", // 交易ID
    "channel_trade_no": "WX123456", // 渠道交易号
    "payment_time": "2023-11-23T10:05:00Z", // 支付时间
    "refund_amount": 0.0,    // 退款金额
    "created_at": "2023-11-23T10:00:00Z", // 创建时间
    "updated_at": "2023-11-23T10:05:00Z"  // 更新时间
  }
]
```

**错误响应**: 
- 401 Unauthorized: 未授权访问
- 500 Internal Server Error: 获取支付记录失败

### 5. 发起退款

**说明**: 对指定的支付发起退款

**地址**: `POST /api/v1/payments/:id/refund`

**权限**: 已认证用户（只能对自己的支付发起退款）

**路径参数**: 
- `id`: 支付ID

**请求参数**: 
```json
{
  "payment_id": 1,          // 支付ID，必须与路径中的ID一致
  "refund_amount": 50.0,    // 退款金额，必填，大于0
  "reason": "商品质量问题"  // 退款原因，必填，至少5个字符
}
```

**成功响应**: 
```json
{
  "success": true
}
```

**错误响应**: 
- 400 Bad Request: 无效的请求参数或支付ID不匹配
- 401 Unauthorized: 未授权访问或无权发起退款
- 404 Not Found: 支付不存在
- 500 Internal Server Error: 发起退款失败

### 6. 处理支付回调

**说明**: 处理支付渠道的支付结果回调

**地址**: `POST /api/v1/payments/callback`

**权限**: 公开

**请求参数**: 
- 渠道相关参数（根据不同支付渠道而异）
- 查询参数或表单参数 `channel`: 支付渠道（wechat, alipay, card）

**成功响应**: 
```json
{
  "code": "SUCCESS",
  "message": "处理成功"
}
```

**失败响应**: 
```json
{
  "code": "FAIL",
  "message": "处理失败"
}
```

### 7. 处理退款回调

**说明**: 处理支付渠道的退款结果回调

**地址**: `POST /api/v1/payments/refund/callback`

**权限**: 公开

**请求参数**: 
- 渠道相关参数（根据不同支付渠道而异）
- 查询参数或表单参数 `channel`: 支付渠道（wechat, alipay, card）

**成功响应**: 
```json
{
  "code": "SUCCESS",
  "message": "处理成功"
}
```

**失败响应**: 
```json
{
  "code": "FAIL",
  "message": "处理失败"
}
```

## 数据模型

### PaymentResponse
```go
// PaymentResponse 支付响应结构体
type PaymentResponse struct {
    ID             int64      `json:"id"`
    OrderID        int64      `json:"order_id"`
    UserID         int64      `json:"user_id"`
    Amount         float64    `json:"amount"`
    Status         string     `json:"status"`
    Channel        string     `json:"channel"`
    TransactionID  string     `json:"transaction_id"`
    ChannelTradeNo string     `json:"channel_trade_no"`
    PaymentTime    *time.Time `json:"payment_time"`
    RefundAmount   float64    `json:"refund_amount"`
    CreatedAt      time.Time  `json:"created_at"`
    UpdatedAt      time.Time  `json:"updated_at"`
}
```

### CreatePaymentRequest
```go
// CreatePaymentRequest 创建支付请求结构体
type CreatePaymentRequest struct {
    OrderID int64   `json:"order_id" binding:"required"`
    Amount  float64 `json:"amount" binding:"required,gt=0"`
    Channel string  `json:"channel" binding:"required,oneof=wechat alipay card"`
}
```

### RefundRequest
```go
// RefundRequest 退款请求结构体
type RefundRequest struct {
    PaymentID    int64   `json:"payment_id" binding:"required"`
    RefundAmount float64 `json:"refund_amount" binding:"required,gt=0"`
    Reason       string  `json:"reason" binding:"required,min=5"`
}
```