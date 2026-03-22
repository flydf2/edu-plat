# 支付服务后台管理员 API 文档

## 1. 服务概述

本文档描述了支付服务为后台管理员提供的 API 接口，用于管理和查看支付记录。

## 2. 接口列表

### 2.1 获取所有支付记录（分页）

| 路径 | 方法 | 描述 | 请求参数 | 成功响应 (200 OK) |
|------|------|------|----------|-------------------|
| `/api/v1/admin/payments` | GET | 获取所有支付记录，支持分页 | page: 页码（默认1）<br>page_size: 每页条数（默认10，最大100） | `{"list": [{...}, {...}], "total": 100, "page": 1, "size": 10}` |

### 2.2 获取支付详情

| 路径 | 方法 | 描述 | 请求参数 | 成功响应 (200 OK) |
|------|------|------|----------|-------------------|
| `/api/v1/admin/payments/:id` | GET | 获取指定支付记录的详情 | id: 支付ID | `{"id": 1, "order_id": 1, "user_id": 1, "amount": 100.0, "status": "COMPLETED", "channel": "wechat", ...}` |

## 3. 接口详情

### 3.1 获取所有支付记录

**请求示例**：
```http
GET /api/v1/admin/payments?page=1&page_size=10
Authorization: Bearer <token>
```

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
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
      },
      // 更多支付记录...
    ],
    "total": 100,
    "page": 1,
    "size": 10
  }
}
```

### 3.2 获取支付详情

**请求示例**：
```http
GET /api/v1/admin/payments/1
Authorization: Bearer <token>
```

**响应示例**：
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

## 4. 认证方式

所有后台管理员接口都需要 JWT 认证，在请求头中添加 `Authorization: Bearer <token>`。

## 5. 错误处理

### 5.1 标准错误响应格式

```json
{
  "code": 400,
  "message": "错误消息",
  "data": {
    "error": "详细错误信息"
  }
}
```

### 5.2 常见错误码

| 状态码 | 描述 |
|--------|------|
| 400 | 请求参数错误 |
| 401 | 未授权访问 |
| 404 | 支付记录不存在 |
| 500 | 服务器内部错误 |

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

## 7. 注意事项

1. 后台管理员接口需要管理员权限，实际项目中可能需要在 JWT 认证的基础上添加额外的权限验证
2. 分页参数应合理设置，避免一次性获取过多数据
3. 接口返回的数据量较大时，建议使用分页查询
4. 生产环境中应添加适当的日志记录，以便于问题排查
