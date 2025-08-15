# 线下家教平台任务服务开发方案

## 一、服务概述
任务服务是一个独立的微服务，专门处理家教平台中所有与任务相关的业务逻辑，包括任务发布、接单、意向达成、完成确认等核心流程。

## 二、服务边界与职责

### 核心职责
- 任务发布与管理（学生/老师发布任务）
- 任务搜索与筛选
- 任务接单与报名
- 意向达成与确认
- 签到与完成确认
- 任务状态流转控制
- 任务权限验证

### 非职责
- 用户注册认证（由用户服务处理）
- 支付处理（由支付服务处理）
- 消息推送（由消息服务处理）
- 腾讯会议集成（由会议服务处理）

## 三、技术架构

### 技术栈
- 语言：Go 1.21+
- 框架：Gin + GORM
- 数据库：MySQL 8.0
- 缓存：Redis 7.0
- 消息队列：RabbitMQ
- 搜索引擎：Elasticsearch
- 容器：Docker
- 网关：Kong

### 项目结构
```
services/task-service/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handler/
│   │   ├── task_handler.go
│   │   ├── order_handler.go
│   │   └── status_handler.go
│   ├── service/
│   │   ├── task_service.go
│   │   ├── order_service.go
│   │   └── validation_service.go
│   ├── repository/
│   │   ├── task_repository.go
│   │   └── order_repository.go
│   ├── model/
│   │   ├── task.go
│   │   └── order.go
│   └── middleware/
│       └── auth_middleware.go
├── configs/
│   ├── config.yaml
│   └── database.go
├── docs/
│   └── api_docs.md
├── migrations/
│   └── init.sql
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── go.sum
```

## 四、数据模型设计

### 任务表 (tasks)
```sql
CREATE TABLE tasks (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    title VARCHAR(255) NOT NULL COMMENT '任务标题',
    description TEXT COMMENT '任务描述',
    task_type ENUM('student_task', 'teacher_task') NOT NULL COMMENT '任务类型',
    publisher_id BIGINT NOT NULL COMMENT '发布者ID',
    publisher_type ENUM('student', 'teacher') NOT NULL COMMENT '发布者类型',
    subject VARCHAR(100) NOT NULL COMMENT '学科',
    grade VARCHAR(50) NOT NULL COMMENT '年级',
    location VARCHAR(500) NOT NULL COMMENT '地点',
    latitude DECIMAL(10, 8) COMMENT '纬度',
    longitude DECIMAL(11, 8) COMMENT '经度',
    location_radius INT DEFAULT 0 COMMENT '地点范围(米)',
    scheduled_time DATETIME NOT NULL COMMENT '预定时间',
    people_count INT NOT NULL DEFAULT 1 COMMENT '人数',
    amount DECIMAL(10, 2) NOT NULL COMMENT '金额',
    status ENUM('pending', 'open', 'in_progress', 'completed', 'cancelled') DEFAULT 'pending',
    max_applications INT DEFAULT 3 COMMENT '最大申请人数',
    current_applications INT DEFAULT 0 COMMENT '当前申请人数',
    requirements JSON COMMENT '额外要求',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_publisher (publisher_id, publisher_type),
    INDEX idx_status (status),
    INDEX idx_location (latitude, longitude),
    INDEX idx_scheduled_time (scheduled_time),
    INDEX idx_subject_grade (subject, grade)
);
```

### 任务申请/订单表 (task_orders)
```sql
CREATE TABLE task_orders (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    task_id BIGINT NOT NULL,
    applicant_id BIGINT NOT NULL COMMENT '申请者ID',
    applicant_type ENUM('student', 'teacher') NOT NULL COMMENT '申请者类型',
    status ENUM('pending', 'accepted', 'rejected', 'confirmed', 'completed', 'cancelled') DEFAULT 'pending',
    interview_required BOOLEAN DEFAULT TRUE COMMENT '是否需要面试',
    interview_status ENUM('pending', 'scheduled', 'completed', 'skipped') DEFAULT 'pending',
    checkin_code VARCHAR(6) COMMENT '签到验证码',
    checkin_time DATETIME COMMENT '签到时间',
    checkin_location VARCHAR(500) COMMENT '签到地点',
    checkin_latitude DECIMAL(10, 8),
    checkin_longitude DECIMAL(11, 8),
    confirmation_code VARCHAR(6) COMMENT '完成确认码',
    completion_time DATETIME COMMENT '完成时间',
    rating TINYINT CHECK (rating BETWEEN 1 AND 5),
    review TEXT COMMENT '评价',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY unique_application (task_id, applicant_id),
    INDEX idx_task (task_id),
    INDEX idx_applicant (applicant_id, applicant_type),
    INDEX idx_status (status),
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
);
```

### 任务状态日志表 (task_status_logs)
```sql
CREATE TABLE task_status_logs (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    task_id BIGINT NOT NULL,
    order_id BIGINT,
    from_status VARCHAR(50),
    to_status VARCHAR(50),
    action VARCHAR(50),
    operator_id BIGINT,
    operator_type VARCHAR(50),
    metadata JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_task (task_id),
    INDEX idx_order (order_id),
    INDEX idx_created (created_at)
);
```

## 五、API接口设计

### 任务管理接口

#### 发布任务
```http
POST /api/v1/tasks
Authorization: Bearer {token}
Content-Type: application/json

{
  "title": "初中数学辅导",
  "description": "需要一位经验丰富的数学老师辅导初二数学",
  "task_type": "student_task",
  "subject": "数学",
  "grade": "初二",
  "location": "北京市海淀区中关村",
  "latitude": 39.9042,
  "longitude": 116.4074,
  "location_radius": 5000,
  "scheduled_time": "2024-03-15T14:00:00Z",
  "people_count": 1,
  "amount": 200.00,
  "max_applications": 3,
  "requirements": {
    "experience": "3年以上",
    "certification": ["教师资格证"]
  }
}
```

#### 获取任务列表
```http
GET /api/v1/tasks?page=1&size=20&status=open&subject=数学&grade=初二&lat=39.9042&lng=116.4074&radius=10000
Authorization: Bearer {token}
```

#### 获取任务详情
```http
GET /api/v1/tasks/{task_id}
Authorization: Bearer {token}
```

#### 更新任务
```http
PUT /api/v1/tasks/{task_id}
Authorization: Bearer {token}
Content-Type: application/json

{
  "title": "更新后的标题",
  "description": "更新后的描述"
}
```

#### 取消任务
```http
DELETE /api/v1/tasks/{task_id}
Authorization: Bearer {token}
```

### 任务接单接口

#### 申请任务
```http
POST /api/v1/tasks/{task_id}/orders
Authorization: Bearer {token}
Content-Type: application/json

{
  "message": "我有5年教学经验，希望申请此任务"
}
```

#### 获取任务申请列表
```http
GET /api/v1/tasks/{task_id}/orders
Authorization: Bearer {token}
```

#### 接受申请
```http
PUT /api/v1/orders/{order_id}/accept
Authorization: Bearer {token}
Content-Type: application/json

{
  "skip_interview": false
}
```

#### 拒绝申请
```http
PUT /api/v1/orders/{order_id}/reject
Authorization: Bearer {token}
Content-Type: application/json

{
  "reason": "经验不足"
}
```

### 签到与完成接口

#### 生成签到码
```http
POST /api/v1/orders/{order_id}/checkin-code
Authorization: Bearer {token}
```

#### 签到
```http
POST /api/v1/orders/{order_id}/checkin
Authorization: Bearer {token}
Content-Type: application/json

{
  "code": "123456",
  "location": "北京市海淀区中关村",
  "latitude": 39.9042,
  "longitude": 116.4074
}
```

#### 生成完成确认码
```http
POST /api/v1/orders/{order_id}/completion-code
Authorization: Bearer {token}
```

#### 确认完成
```http
POST /api/v1/orders/{order_id}/complete
Authorization: Bearer {token}
Content-Type: application/json

{
  "code": "654321",
  "rating": 5,
  "review": "非常满意"
}
```

### 查询接口

#### 获取我的发布任务
```http
GET /api/v1/tasks/published?page=1&size=20&status=all
Authorization: Bearer {token}
```

#### 获取我的申请任务
```http
GET /api/v1/tasks/applied?page=1&size=20&status=all
Authorization: Bearer {token}
```

## 六、核心业务逻辑

### 任务发布验证
```go
func (s *TaskService) CreateTask(ctx context.Context, req *CreateTaskRequest) (*Task, error) {
    // 验证发布者权限
    user, err := s.userClient.GetUser(ctx, req.PublisherID)
    if err != nil {
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    
    // 验证老师是否有未完成的任务
    if user.Type == "teacher" {
        hasPending, err := s.repo.HasPendingTasks(ctx, req.PublisherID)
        if err != nil {
            return nil, err
        }
        if hasPending {
            return nil, errors.New("有未完成的任务，无法发布新任务")
        }
    }
    
    // 验证时间合理性
    if req.ScheduledTime.Before(time.Now().Add(24 * time.Hour)) {
        return nil, errors.New("任务时间必须至少提前24小时")
    }
    
    // 创建任务
    task := &Task{
        Title:         req.Title,
        Description:   req.Description,
        TaskType:      req.TaskType,
        PublisherID:   req.PublisherID,
        PublisherType: user.Type,
        Subject:       req.Subject,
        Grade:         req.Grade,
        Location:      req.Location,
        Latitude:      req.Latitude,
        Longitude:     req.Longitude,
        ScheduledTime: req.ScheduledTime,
        PeopleCount:   req.PeopleCount,
        Amount:        req.Amount,
        Status:        "open",
        MaxApplications: req.MaxApplications,
        Requirements:  req.Requirements,
    }
    
    return s.repo.Create(ctx, task)
}
```

### 任务接单逻辑
```go
func (s *OrderService) ApplyTask(ctx context.Context, req *ApplyTaskRequest) (*Order, error) {
    // 获取任务信息
    task, err := s.taskRepo.GetByID(ctx, req.TaskID)
    if err != nil {
        return nil, err
    }
    
    // 验证任务状态
    if task.Status != "open" {
        return nil, errors.New("任务不可申请")
    }
    
    // 验证申请者身份
    applicant, err := s.userClient.GetUser(ctx, req.ApplicantID)
    if err != nil {
        return nil, err
    }
    
    // 验证申请者类型与任务类型匹配
    if task.TaskType == "student_task" && applicant.Type != "teacher" {
        return nil, errors.New("学生发布的任务只能由老师申请")
    }
    if task.TaskType == "teacher_task" && applicant.Type != "student" {
        return nil, errors.New("老师发布的任务只能由学生申请")
    }
    
    // 验证申请人数限制
    if task.CurrentApplications >= task.MaxApplications {
        return nil, errors.New("申请人数已达上限")
    }
    
    // 检查是否已申请
    existingOrder, err := s.repo.GetByTaskAndApplicant(ctx, req.TaskID, req.ApplicantID)
    if err == nil && existingOrder != nil {
        return nil, errors.New("已申请过该任务")
    }
    
    // 创建申请
    order := &Order{
        TaskID:       req.TaskID,
        ApplicantID:  req.ApplicantID,
        ApplicantType: applicant.Type,
        Status:       "pending",
        Message:      req.Message,
    }
    
    return s.repo.Create(ctx, order)
}
```

### 任务状态流转
```go
type TaskStatus string

const (
    TaskStatusPending    TaskStatus = "pending"
    TaskStatusOpen       TaskStatus = "open"
    TaskStatusInProgress TaskStatus = "in_progress"
    TaskStatusCompleted  TaskStatus = "completed"
    TaskStatusCancelled  TaskStatus = "cancelled"
)

type OrderStatus string

const (
    OrderStatusPending   OrderStatus = "pending"
    OrderStatusAccepted  OrderStatus = "accepted"
    OrderStatusRejected  OrderStatus = "rejected"
    OrderStatusConfirmed OrderStatus = "confirmed"
    OrderStatusCompleted OrderStatus = "completed"
    OrderStatusCancelled OrderStatus = "cancelled"
)
```

## 七、权限控制

### 权限矩阵
| 操作 | 任务发布者 | 申请者 | 系统管理员 |
|------|------------|--------|------------|
| 查看任务详情 | ✓ | ✓ | ✓ |
| 修改任务 | ✓ | ✗ | ✓ |
| 取消任务 | ✓ | ✗ | ✓ |
| 申请任务 | ✗ | ✓ | ✗ |
| 接受申请 | ✓ | ✗ | ✓ |
| 拒绝申请 | ✓ | ✗ | ✓ |
| 签到 | ✗ | ✓ | ✗ |
| 确认完成 | ✓ | ✓ | ✓ |

### 权限验证中间件
```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(401, gin.H{"error": "未授权访问"})
            c.Abort()
            return
        }
        
        // 验证token
        userID, err := validateToken(token)
        if err != nil {
            c.JSON(401, gin.H{"error": "无效的token"})
            c.Abort()
            return
        }
        
        c.Set("user_id", userID)
        c.Next()
    }
}
```

## 八、缓存策略

### Redis缓存设计
```go
// 任务列表缓存
key: tasks:list:{page}:{size}:{filters}
ttl: 5 minutes

// 任务详情缓存
key: task:{task_id}
ttl: 10 minutes

// 用户任务计数缓存
key: user:tasks:{user_id}:{status}
ttl: 1 minute

// 地理位置缓存
key: tasks:location:{lat}:{lng}:{radius}
ttl: 5 minutes
```

## 九、消息队列设计

### 事件类型
- TaskCreatedEvent - 任务创建
- TaskUpdatedEvent - 任务更新
- TaskCancelledEvent - 任务取消
- OrderAppliedEvent - 申请任务
- OrderAcceptedEvent - 接受申请
- OrderRejectedEvent - 拒绝申请
- OrderConfirmedEvent - 确认意向
- OrderCompletedEvent - 完成任务

### 消息结构
```json
{
  "event_type": "OrderAcceptedEvent",
  "timestamp": "2024-03-15T10:00:00Z",
  "data": {
    "task_id": 123,
    "order_id": 456,
    "publisher_id": 789,
    "applicant_id": 101,
    "metadata": {}
  }
}
```

## 十、部署与监控

### Docker配置
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
```

### 监控指标
- 任务发布成功率
- 任务完成率
- 平均响应时间
- 错误率
- 并发任务数
- 地理位置查询性能

### 日志规范
```json
{
  "timestamp": "2024-03-15T10:00:00Z",
  "level": "info",
  "service": "task-service",
  "trace_id": "uuid",
  "span_id": "uuid",
  "user_id": 123,
  "action": "create_task",
  "result": "success",
  "duration_ms": 150
}
```

## 十一、测试策略

### 单元测试
- 任务创建逻辑测试
- 状态流转测试
- 权限验证测试
- 地理位置计算测试

### 集成测试
- 数据库操作测试
- 缓存一致性测试
- 消息队列测试
- 外部服务调用测试

### 性能测试
- 并发任务发布测试
- 地理位置查询性能测试
- 缓存命中率测试
- 数据库查询优化测试

## 十二、开发计划

### 第一阶段（2周）
- 基础架构搭建
- 数据库设计
- 基础API开发

### 第二阶段（2周）
- 任务发布功能
- 任务搜索功能
- 地理位置集成

### 第三阶段（2周）
- 任务接单功能
- 意向达成流程
- 权限控制实现

### 第四阶段（2周）
- 签到功能
- 完成确认功能
- 状态流转优化

### 第五阶段（1周）
- 缓存优化
- 性能调优
- 监控完善

### 第六阶段（1周）
- 测试完善
- 文档补充
- 部署上线

以上是线下家教平台任务服务的完整开发方案，涵盖了从架构设计到部署监控的全流程。