# 通知服务 API 实现记录

## 修改日期
2025-08-23

## 修改内容
1. 添加通知相关类型定义文件: `src/types/notice.ts`
2. 实现通知API接口文件: `src/api/notice.ts`
3. 重新设计微服务接口结构，遵循标准微服务架构

## 微服务架构设计

### 目录结构
```
services/notice-service/
├── internal/
│   ├── constants/           # 常量定义
│   │   └── notification_types.go
│   ├── dto/                 # 数据传输对象
│   │   ├── request/         # 请求DTO
│   │   │   ├── create_notification_request.go
│   │   │   └── errors.go
│   │   └── response/        # 响应DTO
│   │       └── create_notification_response.go
│   ├── handler/             # HTTP处理器
│   │   └── notification_handler.go
│   ├── service/             # 业务逻辑层
│   │   └── notification_service.go
│   ├── repository/          # 数据访问层
│   │   └── notification_repository.go
│   └── model/               # 数据模型
│       └── notification.go
├── cmd/
│   └── http/                # 服务入口
│       └── main.go
└── configs/                 # 配置文件
    └── config.yaml
```

### 分层架构
1. **Handler层**: HTTP请求处理，参数验证，响应格式化
2. **Service层**: 业务逻辑处理，数据验证，业务规则检查
3. **Repository层**: 数据访问，数据库操作
4. **Model层**: 数据模型定义，GORM标签

## 类型定义说明

### 前端类型定义 (`src/types/notice.ts`)
- `NoticeType`: 通知类型枚举
- `Notice`: 通知对象接口
- `SendNoticeParams`: 发送通知请求参数
- `SendNoticeResponse`: 发送通知响应数据
- 其他请求和响应接口

### 后端常量定义 (`internal/constants/notification_types.go`)
```go
const (
    NotificationTypeSystem       = "system"
    NotificationTypeActivity     = "activity"
    NotificationTypeCourse       = "course"
    NotificationTypeComment      = "comment"
    NotificationTypeLike         = "like"
    NotificationTypeCollect      = "collect"
    NotificationTypeFollow       = "follow"
    NotificationTypeBlock        = "block"
    NotificationTypeCommentReply = "comment_reply"
    NotificationTypeLikeReply    = "like_reply"
)
```

### 请求DTO (`internal/dto/request/create_notification_request.go`)
```go
type CreateNotificationRequest struct {
    UserID       uint   `json:"user_id" binding:"required" validate:"required"`
    TargetUserID uint   `json:"target_user_id" binding:"required" validate:"required"`
    Title        string `json:"title" binding:"required" validate:"required,min=1,max=255"`
    Content      string `json:"content" binding:"required" validate:"required,min=1"`
    Type         string `json:"type" binding:"required" validate:"required"`
    TargetID     uint   `json:"target_id" binding:"required" validate:"required"`
    TargetType   string `json:"target_type" binding:"required" validate:"required,min=1,max=50"`
}
```

### 响应DTO (`internal/dto/response/create_notification_response.go`)
```go
type CreateNotificationResponse struct {
    ID        uint      `json:"id"`
    CreatedAt time.Time `json:"created_at"`
}

type CreateNotificationSuccessResponse struct {
    Success bool                        `json:"success"`
    Message string                      `json:"message"`
    Data    *CreateNotificationResponse `json:"data"`
}
```

## API接口说明

### 创建通知接口
- **端点**: `POST /api/v1/notifications`
- **认证**: JWT认证
- **功能**: 创建新的通知消息

#### 请求参数
```json
{
  "user_id": 1,
  "target_user_id": 101,
  "title": "来自用户的咨询",
  "content": "联系方式:message-咨询科目:数学-咨询内容:我想咨询一下数学课程的具体安排",
  "type": "course",
  "target_id": 101,
  "target_type": "teacher"
}
```

#### 响应数据
```json
{
  "code": 201,
  "notice": "success",
  "data": {
    "success": true,
    "message": "通知发送成功",
    "data": {
      "id": 1,
      "created_at": "2025-08-23T11:00:00Z"
    }
  }
}
```

### 其他接口
- `GET /api/v1/notifications`: 获取用户通知列表
- `GET /api/v1/notifications/:id`: 获取通知详情
- `PUT /api/v1/notifications/:id/read`: 标记通知为已读
- `POST /api/v1/notifications/batch-read`: 批量标记通知为已读
- `DELETE /api/v1/notifications/:id`: 删除通知
- `GET /api/v1/notifications/unread-count`: 获取未读通知数量

## 业务逻辑验证

### Service层验证
1. **基础字段验证**: 必填字段检查
2. **业务规则验证**: 通知类型有效性，字段长度限制
3. **数据一致性**: 用户权限验证

### Handler层验证
1. **参数绑定**: Gin binding验证
2. **自定义验证**: 业务规则验证
3. **权限验证**: 用户身份验证

## 错误处理

### 标准错误响应
```json
{
  "code": 400,
  "notice": "参数验证失败",
  "data": {
    "error": "具体错误信息"
  }
}
```

### 错误类型
- `ErrUserIDRequired`: 用户ID必填
- `ErrTargetUserIDRequired`: 目标用户ID必填
- `ErrTitleRequired`: 标题必填
- `ErrContentRequired`: 内容必填
- `ErrTypeRequired`: 类型必填
- `ErrInvalidType`: 无效的通知类型
- `ErrTargetIDRequired`: 目标ID必填
- `ErrTargetTypeRequired`: 目标类型必填

## 联系老师功能实现

### 业务场景
- **type**: `course` (课程类型)
- **target_id**: 教师ID
- **target_type**: `teacher` (教师类型)
- **target_user_id**: 教师的用户ID

### 消息内容格式
```
联系方式:{联系方式}-咨询科目:{咨询科目}-咨询内容:{咨询内容}
```

**示例**:
```
联系方式:message-咨询科目:数学-咨询内容:我想咨询一下数学课程的具体安排
```

## 部署说明

### 服务启动
```bash
cd services/notice-service
go run cmd/http/main.go
```

### 端口配置
- **HTTP端口**: 8093
- **配置文件**: `configs/config.yaml`

### 数据库配置
- **数据库**: `notice_service`
- **表**: `notice_service_notifications`

## 注意事项
1. API接口基于微服务架构设计，遵循分层原则
2. 所有接口均需要JWT认证
3. 使用DTO模式进行数据传输，确保类型安全
4. 实现了完整的参数验证和错误处理
5. 支持联系老师功能，满足业务需求
6. 代码结构清晰，易于维护和扩展