# 家教平台微服务API设计

## 1. 用户服务 (user-service)

### 基础路径: `/api/v1/users`

#### 用户管理
```
POST   /api/v1/users/register          # 用户注册
POST   /api/v1/users/login             # 用户登录
GET    /api/v1/users/profile           # 获取用户信息
PUT    /api/v1/users/profile           # 更新用户信息
POST   /api/v1/users/upload-avatar     # 上传头像
POST   /api/v1/users/logout            # 用户登出
```

#### 教师管理
```
POST   /api/v1/users/teachers/certification    # 教师认证申请
GET    /api/v1/users/teachers/profile          # 获取教师详情
PUT    /api/v1/users/teachers/profile          # 更新教师信息
GET    /api/v1/users/teachers/list             # 教师列表
GET    /api/v1/users/teachers/{id}             # 获取指定教师信息
```

#### 学生管理
```
GET    /api/v1/users/students/profile          # 获取学生详情
PUT    /api/v1/users/students/profile          # 更新学生信息
GET    /api/v1/users/students/list             # 学生列表
```

## 2. 认证服务 (auth-service)

### 基础路径: `/api/v1/auth`

```
POST   /api/v1/auth/login              # 用户登录
POST   /api/v1/auth/refresh            # 刷新Token
POST   /api/v1/auth/logout             # 登出
POST   /api/v1/auth/verify-token       # 验证Token
POST   /api/v1/auth/forgot-password    # 忘记密码
POST   /api/v1/auth/reset-password     # 重置密码
POST   /api/v1/auth/change-password    # 修改密码
POST   /api/v1/auth/wechat-login       # 微信登录
POST   /api/v1/auth/qq-login           # QQ登录
```

## 3. 课程服务 (course-service)

### 基础路径: `/api/v1/courses`

#### 课程管理
```
POST   /api/v1/courses                 # 创建课程
GET    /api/v1/courses                 # 课程列表
GET    /api/v1/courses/{id}            # 获取课程详情
PUT    /api/v1/courses/{id}            # 更新课程
DELETE /api/v1/courses/{id}            # 删除课程
POST   /api/v1/courses/{id}/publish    # 发布课程
POST   /api/v1/courses/{id}/unpublish  # 下架课程
```

#### 课程搜索
```
GET    /api/v1/courses/search          # 课程搜索
GET    /api/v1/courses/recommend       # 推荐课程
GET    /api/v1/courses/categories      # 课程分类
GET    /api/v1/courses/hot             # 热门课程
```

#### 课程安排
```
GET    /api/v1/courses/{id}/schedules          # 获取课程时间安排
POST   /api/v1/courses/{id}/schedules          # 创建课程安排
PUT    /api/v1/courses/{id}/schedules/{sid}    # 更新课程安排
DELETE /api/v1/courses/{id}/schedules/{sid}    # 删除课程安排
```

## 4. 订单服务 (order-service)

### 基础路径: `/api/v1/orders`

#### 订单管理
```
POST   /api/v1/orders                  # 创建订单
GET    /api/v1/orders                  # 订单列表
GET    /api/v1/orders/{id}             # 获取订单详情
PUT    /api/v1/orders/{id}/cancel      # 取消订单
PUT    /api/v1/orders/{id}/confirm     # 确认订单
PUT    /api/v1/orders/{id}/complete    # 完成订单
```

#### 退款管理
```
POST   /api/v1/orders/{id}/refund      # 申请退款
GET    /api/v1/orders/refunds          # 退款列表
PUT    /api/v1/orders/refunds/{id}     # 处理退款
```

#### 课时管理
```
GET    /api/v1/orders/{id}/lessons     # 获取课时记录
POST   /api/v1/orders/{id}/lessons     # 创建课时记录
PUT    /api/v1/orders/{id}/lessons/{lid} # 更新课时状态
```

## 5. 支付服务 (payment-service)

### 基础路径: `/api/v1/payments`

```
POST   /api/v1/payments/create         # 创建支付
POST   /api/v1/payments/callback       # 支付回调
GET    /api/v1/payments/{id}/status    # 查询支付状态
POST   /api/v1/payments/{id}/refund    # 申请退款
GET    /api/v1/payments/methods        # 支付方式列表
GET    /api/v1/payments/records        # 支付记录
```

## 6. 匹配服务 (matching-service)

### 基础路径: `/api/v1/matching`

```
POST   /api/v1/matching/preferences    # 设置匹配偏好
GET    /api/v1/matching/teachers       # 推荐教师
GET    /api/v1/matching/students       # 推荐学生
POST   /api/v1/matching/request        # 发起匹配请求
PUT    /api/v1/matching/request/{id}   # 响应匹配请求
GET    /api/v1/matching/history        # 匹配历史
```

## 7. 消息服务 (message-service)

### 基础路径: `/api/v1/messages`

#### 聊天功能
```
GET    /api/v1/messages/conversations  # 会话列表
GET    /api/v1/messages/conversations/{id}/messages # 消息列表
POST   /api/v1/messages/send           # 发送消息
PUT    /api/v1/messages/{id}/read      # 标记已读
DELETE /api/v1/messages/{id}           # 删除消息
```

#### WebSocket连接
```
WebSocket: /ws/chat/{userId}           # 实时聊天连接
```

## 8. 评价服务 (review-service)

### 基础路径: `/api/v1/reviews`

```
POST   /api/v1/reviews/courses/{id}    # 评价课程
POST   /api/v1/reviews/teachers/{id}   # 评价教师
GET    /api/v1/reviews/courses/{id}    # 获取课程评价
GET    /api/v1/reviews/teachers/{id}   # 获取教师评价
PUT    /api/v1/reviews/{id}            # 更新评价
DELETE /api/v1/reviews/{id}            # 删除评价
POST   /api/v1/reviews/{id}/report     # 举报评价
GET    /api/v1/reviews/my              # 我的评价
```

## 9. 直播服务 (live-service)

### 基础路径: `/api/v1/live`

```
POST   /api/v1/live/rooms              # 创建直播间
GET    /api/v1/live/rooms/{id}         # 获取直播间信息
PUT    /api/v1/live/rooms/{id}/start   # 开始直播
PUT    /api/v1/live/rooms/{id}/end     # 结束直播
POST   /api/v1/live/rooms/{id}/join    # 加入直播间
POST   /api/v1/live/rooms/{id}/leave   # 离开直播间
GET    /api/v1/live/records            # 直播录像列表
GET    /api/v1/live/statistics         # 直播统计
```

## 基础设施服务API

### 文件服务 (file-service)
```
POST   /api/v1/files/upload            # 文件上传
GET    /api/v1/files/{id}              # 文件下载
DELETE /api/v1/files/{id}              # 删除文件
GET    /api/v1/files/my                # 我的文件
```

### 通知服务 (notification-service)
```
POST   /api/v1/notifications/send      # 发送通知
GET    /api/v1/notifications           # 通知列表
PUT    /api/v1/notifications/{id}/read # 标记已读
GET    /api/v1/notifications/templates # 通知模板
```

## API响应格式

### 成功响应
```json
{
  "code": 200,
  "message": "success",
  "data": {},
  "timestamp": "2024-01-01T12:00:00Z"
}
```

### 错误响应
```json
{
  "code": 400,
  "message": "参数错误",
  "errors": {
    "field": "字段错误描述"
  },
  "timestamp": "2024-01-01T12:00:00Z"
}
```

## 状态码说明

- `200` - 成功
- `201` - 创建成功
- `400` - 请求参数错误
- `401` - 未授权
- `403` - 禁止访问
- `404` - 资源不存在
- `500` - 服务器内部错误

## 认证机制

所有API（除登录注册外）都需要在请求头中包含JWT Token：
```
Authorization: Bearer {token}
```

## 分页参数

列表类API支持分页：
```
GET /api/v1/courses?page=1&size=20&sort=created_at&order=desc
```

## 过滤参数

支持常见的过滤条件：
```
GET /api/v1/courses?category=math&level=beginner&price_min=100&price_max=500
``` 