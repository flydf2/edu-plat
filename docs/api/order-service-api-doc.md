# 订单服务 API 文档

## 概述
订单服务提供了订单管理、支付处理、退款申请等功能，支持用户创建、查询、取消、确认和完成订单，以及处理支付回调和退款申请。

## 基础信息
- **开发环境 URL**: `http://localhost:8083/api/v1`
- **生产环境 URL**: `https://api.edt-platform.com/order-service/api/v1`
- **认证方式**: JWT 令牌（在请求头中添加 `Authorization: Bearer {token}`）

## API 接口列表

### 1. 创建订单

#### 接口说明
创建新的订单。

#### 请求信息
- **URL**: `/orders`
- **方法**: `POST`
- **认证**: 需要

#### 请求参数
| 参数名       | 类型    | 位置  | 必须 | 描述                     |
|--------------|---------|-------|------|--------------------------|
| course_id    | int64   | body  | 是   | 课程 ID                  |
| teacher_id   | int64   | body  | 是   | 教师 ID                  |
| course_name  | string  | body  | 是   | 课程名称                 |
| teacher_name | string  | body  | 是   | 教师名称                 |
| price        | float64 | body  | 是   | 价格                     |
| quantity     | int     | body  | 是   | 数量                     |
| start_time   | string  | body  | 是   | 开始时间（RFC3339 格式） |
| end_time     | string  | body  | 是   | 结束时间（RFC3339 格式） |

#### 请求体示例
```json
{
  "course_id": 1,
  "teacher_id": 1001,
  "course_name": "数学入门",
  "teacher_name": "张老师",
  "price": 199.00,
  "quantity": 1,
  "start_time": "2023-10-15T10:00:00Z",
  "end_time": "2023-10-15T12:00:00Z"
}
```

#### 响应参数
| 参数名         | 类型                | 描述                     |
|----------------|---------------------|--------------------------|
| id             | int64               | 订单 ID                  |
| user_id        | int64               | 用户 ID                  |
| total_amount   | float64             | 总金额                   |
| status         | string              | 订单状态                 |
| payment_status | string              | 支付状态                 |
| payment_method | string              | 支付方式                 |
| transaction_id | string              | 交易 ID                  |
| start_time     | time.Time           | 开始时间                 |
| end_time       | time.Time           | 结束时间                 |
| created_at     | time.Time           | 创建时间                 |
| updated_at     | time.Time           | 更新时间                 |
| order_items    | []OrderItemResponse | 订单项目列表             |

#### 响应示例
```json
{
  "id": 1,
  "user_id": 10001,
  "total_amount": 199.00,
  "status": "pending",
  "payment_status": "unpaid",
  "payment_method": "",
  "transaction_id": "",
  "start_time": "2023-10-15T10:00:00Z",
  "end_time": "2023-10-15T12:00:00Z",
  "created_at": "2023-10-10T08:30:00Z",
  "updated_at": "2023-10-10T08:30:00Z",
  "order_items": [
    {
      "id": 1,
      "course_id": 1,
      "course_name": "数学入门",
      "teacher_id": 1001,
      "teacher_name": "张老师",
      "price": 199.00,
      "quantity": 1,
      "total_price": 199.00
    }
  ]
}
```

#### 错误响应
- `400 Bad Request`: 请求参数无效
- `401 Unauthorized`: 未认证或认证失败
- `500 Internal Server Error`: 服务器内部错误

### 2. 获取订单详情

#### 接口说明
获取指定订单的详细信息。

#### 请求信息
- **URL**: `/orders/{id}`
- **方法**: `GET`
- **认证**: 需要

#### 请求参数
| 参数名 | 类型  | 位置  | 必须 | 描述    |
|--------|-------|-------|------|---------|
| id     | int64 | 路径  | 是   | 订单 ID |

#### 响应参数
同创建订单的响应参数。

#### 响应示例
同创建订单的响应示例。

#### 错误响应
- `400 Bad Request`: 订单 ID 无效
- `401 Unauthorized`: 未认证或认证失败
- `403 Forbidden`: 无权限访问该订单
- `404 Not Found`: 订单不存在

### 3. 获取用户订单列表

#### 接口说明
获取当前用户的订单列表。

#### 请求信息
- **URL**: `/orders`
- **方法**: `GET`
- **认证**: 需要

#### 请求参数
| 参数名   | 类型 | 位置  | 必须 | 描述              |
|----------|------|-------|------|-------------------|
| page     | int  | 查询  | 否   | 页码，默认 1      |
| pageSize | int  | 查询  | 否   | 每页数量，默认 10 |

#### 响应参数
| 参数名   | 类型                | 描述                     |
|----------|---------------------|--------------------------|
| orders   | []OrderResponse     | 订单列表                 |
| total    | int                 | 总订单数                 |
| page     | int                 | 当前页码                 |
| pageSize | int                 | 每页数量                 |

#### 响应示例
```json
{
  "orders": [
    {
      "id": 1,
      "user_id": 10001,
      "total_amount": 199.00,
      "status": "pending",
      "payment_status": "unpaid",
      "payment_method": "",
      "transaction_id": "",
      "start_time": "2023-10-15T10:00:00Z",
      "end_time": "2023-10-15T12:00:00Z",
      "created_at": "2023-10-10T08:30:00Z",
      "updated_at": "2023-10-10T08:30:00Z",
      "order_items": [
        {
          "id": 1,
          "course_id": 1,
          "course_name": "数学入门",
          "teacher_id": 1001,
          "teacher_name": "张老师",
          "price": 199.00,
          "quantity": 1,
          "total_price": 199.00
        }
      ]
    }
  ],
  "total": 1,
  "page": 1,
  "pageSize": 10
}
```

#### 错误响应
- `401 Unauthorized`: 未认证或认证失败
- `500 Internal Server Error`: 服务器内部错误

### 4. 取消订单

#### 接口说明
取消指定的订单。

#### 请求信息
- **URL**: `/orders/{id}/cancel`
- **方法**: `PUT`
- **认证**: 需要

#### 请求参数
| 参数名 | 类型  | 位置  | 必须 | 描述    |
|--------|-------|-------|------|---------|
| id     | int64 | 路径  | 是   | 订单 ID |

#### 响应示例
```json
{
  "message": "Order cancelled successfully"
}
```

#### 错误响应
- `400 Bad Request`: 订单 ID 无效或订单无法取消
- `401 Unauthorized`: 未认证或认证失败
- `403 Forbidden`: 无权限访问该订单
- `404 Not Found`: 订单不存在

### 5. 确认订单

#### 接口说明
确认指定的订单。

#### 请求信息
- **URL**: `/orders/{id}/confirm`
- **方法**: `PUT`
- **认证**: 需要

#### 请求参数
| 参数名 | 类型  | 位置  | 必须 | 描述    |
|--------|-------|-------|------|---------|
| id     | int64 | 路径  | 是   | 订单 ID |

#### 响应示例
```json
{
  "message": "Order confirmed successfully"
}
```

#### 错误响应
- `400 Bad Request`: 订单 ID 无效或订单无法确认
- `401 Unauthorized`: 未认证或认证失败
- `403 Forbidden`: 无权限访问该订单
- `404 Not Found`: 订单不存在

### 6. 完成订单

#### 接口说明
标记订单为已完成。

#### 请求信息
- **URL**: `/orders/{id}/complete`
- **方法**: `PUT`
- **认证**: 需要

#### 请求参数
| 参数名 | 类型  | 位置  | 必须 | 描述    |
|--------|-------|-------|------|---------|
| id     | int64 | 路径  | 是   | 订单 ID |

#### 响应示例
```json
{
  "message": "Order completed successfully"
}
```

#### 错误响应
- `400 Bad Request`: 订单 ID 无效或订单无法完成
- `401 Unauthorized`: 未认证或认证失败
- `403 Forbidden`: 无权限访问该订单
- `404 Not Found`: 订单不存在

### 7. 申请退款

#### 接口说明
申请订单退款。

#### 请求信息
- **URL**: `/orders/{id}/refund`
- **方法**: `POST`
- **认证**: 需要

#### 请求参数
| 参数名        | 类型    | 位置  | 必须 | 描述                     |
|---------------|---------|-------|------|--------------------------|
| id            | int64   | 路径  | 是   | 订单 ID                  |
| refund_amount | float64 | body  | 是   | 退款金额                 |
| refund_reason | string  | body  | 是   | 退款原因（至少 5 个字符）|

#### 请求体示例
```json
{
  "refund_amount": 199.00,
  "refund_reason": "课程时间冲突"
}
```

#### 响应参数
| 参数名        | 类型   | 描述                     |
|---------------|--------|--------------------------|
| message       | string | 响应消息                 |
| refund_id     | int64  | 退款 ID                  |
| refund_amount | float64| 退款金额                 |
| status        | string | 退款状态                 |

#### 响应示例
```json
{
  "message": "Refund request processed successfully",
  "refund_id": 1,
  "refund_amount": 199.00,
  "status": "pending"
}
```

#### 错误响应
- `400 Bad Request`: 请求参数无效
- `401 Unauthorized`: 未认证或认证失败
- `403 Forbidden`: 无权限访问该订单
- `404 Not Found`: 订单不存在
- `500 Internal Server Error`: 服务器内部错误

### 8. 处理支付回调

#### 接口说明
处理支付系统的回调通知。

#### 请求信息
- **URL**: `/orders/payment/callback`
- **方法**: `POST`
- **认证**: 不需要

#### 请求参数
| 参数名         | 类型    | 位置  | 必须 | 描述                     |
|----------------|---------|-------|------|--------------------------|
| order_id       | int64   | body  | 是   | 订单 ID                  |
| payment_method | string  | body  | 是   | 支付方式                 |
| transaction_id | string  | body  | 是   | 交易 ID                  |
| success        | bool    | body  | 是   | 支付是否成功             |
| amount         | float64 | body  | 是   | 支付金额                 |
| timestamp      | int64   | body  | 是   | 时间戳                   |
| signature      | string  | body  | 是   | 签名                     |

#### 请求体示例
```json
{
  "order_id": 1,
  "payment_method": "alipay",
  "transaction_id": "TRADE123456789",
  "success": true,
  "amount": 199.00,
  "timestamp": 1697000000,
  "signature": "a1b2c3d4e5f6"
}
```

#### 响应示例
```json
{
  "message": "Payment processed successfully"
}
```

#### 错误响应
- `400 Bad Request`: 请求参数无效
- `500 Internal Server Error`: 服务器内部错误

## 数据模型

### OrderResponse
```go
type OrderResponse struct {
    ID             int64              `json:"id"`
    UserID         int64              `json:"user_id"`
    TotalAmount    float64            `json:"total_amount"`
    Status         string             `json:"status"`
    PaymentStatus  string             `json:"payment_status"`
    PaymentChannel  string             `json:"payment_method"`
    TransactionID  string             `json:"transaction_id"`
    StartTime      time.Time          `json:"start_time"`
    EndTime        time.Time          `json:"end_time"`
    CreatedAt      time.Time          `json:"created_at"`
    UpdatedAt      time.Time          `json:"updated_at"`
    OrderItems     []*OrderItemResponse `json:"order_items"`
}
```

### OrderItemResponse
```go
type OrderItemResponse struct {
    ID          int64   `json:"id"`
    CourseID    int64   `json:"course_id"`
    CourseName  string  `json:"course_name"`
    TeacherID   int64   `json:"teacher_id"`
    TeacherName string  `json:"teacher_name"`
    Price       float64 `json:"price"`
    Quantity    int     `json:"quantity"`
    TotalPrice  float64 `json:"total_price"`
}
```