# 任务服务开发文档

## 项目概述

任务服务是线下家教平台的核心服务之一，负责管理家教任务和申请流程。该服务基于Gin框架和GORM构建，采用分层架构设计。

## 项目结构

```
services/task-service/
├── cmd/
│   └── main.go                 # 主程序入口
├── configs/
│   └── config.yaml             # 配置文件
├── docs/
│   └── task_service_development.md  # 开发文档
├── internal/
│   ├── config/                 # 配置管理
│   │   └── config.go
│   ├── di/                     # 依赖注入
│   │   └── container.go
│   ├── dto/                    # 数据传输对象
│   │   └── task_dto.go
│   ├── handler/                # HTTP处理器
│   │   ├── task_handler.go
│   │   └── application_handler.go
│   ├── middleware/             # 中间件
│   ├── model/                  # 数据模型
│   │   ├── task.go
│   │   └── collect.go
│   ├── repository/             # 数据访问层
│   │   ├── task_repository.go
│   │   └── application_repository.go
│   ├── router/                 # 路由配置
│   │   └── task_router.go
│   └── service/                # 业务逻辑层
│       ├── task_service.go
│       └── application_service.go
├── migrations/
│   └── 202412300001_create_task_tables.go  # 数据库迁移
├── pkg/                        # 公共库
├── test/                       # 测试文件
└── go.mod                      # Go模块文件
```

## 核心功能

### 1. 任务管理
- 创建家教任务（家长发布需求/老师发布服务）
- 更新任务信息
- 删除任务
- 获取任务详情和列表
- 任务状态管理（激活/暂停/完成/取消）
- 任务搜索和推荐

### 2. 申请管理
- 提交任务申请
- 处理申请（接受/拒绝）
- 取消申请
- 查看申请列表和详情

### 3. 地理位置服务
- 基于位置的搜索
- 距离计算
- 地图集成

## API 接口

### 任务管理接口

#### 创建任务
```http
POST /api/v1/tasks
Content-Type: application/json

{
  "title": "数学家教",
  "description": "需要初中数学辅导",
  "task_type": "tutoring_request",
  "subject": "数学",
  "grade": "初中",
  "price": 200,
  "price_unit": "hour",
  "location": {
    "lat": 31.2304,
    "lng": 121.4737,
    "address": "上海市浦东新区"
  },
  "schedule": {
    "type": "weekly",
    "times": ["周一 19:00-21:00", "周三 19:00-21:00"]
  }
}
```

#### 获取任务列表
```http
GET /api/v1/tasks?page=1&pageSize=20&subject=数学&grade=初中
```

#### 搜索任务
```http
GET /api/v1/tasks/search?keyword=数学&lat=31.2304&lng=121.4737&radius=5000
```

### 申请管理接口

#### 创建申请
```http
POST /api/v1/tasks/{task_id}/applications
Content-Type: application/json

{
  "cover_letter": "我有5年数学教学经验...",
  "expected_price": 180,
  "available_times": ["周一 19:00-21:00", "周三 19:00-21:00"]
}
```

#### 处理申请
```http
POST /api/v1/applications/{application_id}/handle
Content-Type: application/json

{
  "action": "accept",
  "reason": "经验丰富，价格合理"
}
```

## 数据模型

### 任务模型 (Task)
- 基本信息：标题、描述、类型、状态
- 学科信息：学科、年级、难度
- 价格信息：价格、价格单位、支付方式
- 位置信息：经纬度、地址
- 时间安排：时间类型、具体时段
- 统计信息：浏览量、申请数

### 申请模型 (Application)
- 基本信息：任务ID、申请人ID、状态
- 申请内容：求职信、期望价格、可用时间
- 处理信息：处理人ID、处理时间、处理原因
- 时间信息：创建时间、更新时间

## 开发指南

### 环境要求
- Go 1.21+
- MySQL 8.0+
- Redis (可选)

### 数据库设置
```sql
CREATE DATABASE task_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 运行项目

#### 1. 安装依赖
```bash
go mod tidy
```

#### 2. 运行数据库迁移
```bash
go run migrations/202412300001_create_task_tables.go
```

#### 3. 启动服务
```bash
go run cmd/main.go
```

服务将在 http://localhost:8080 启动

### 配置说明

配置文件位于 `configs/config.yaml`，主要配置项：

```yaml
database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: ""
    database: task_service
    charset: utf8mb4

server:
  http_port: 8080
  mode: debug
```

## 测试

### 运行单元测试
```bash
go test ./...
```

### 运行集成测试
```bash
go test ./test/...
```

## 部署

### Docker部署
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o task-service cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/task-service .
EXPOSE 8080
CMD ["./task-service"]
```

### 环境变量
- `DATABASE_URL`: 数据库连接字符串
- `PORT`: 服务端口
- `JWT_SECRET`: JWT密钥

## 监控和日志

### 健康检查
- GET /health - 服务健康状态

### 日志格式
使用结构化日志，包含：
- 请求ID
- 用户ID
- 操作类型
- 响应时间
- 错误信息

## 性能优化

### 数据库优化
- 使用索引优化查询
- 分页查询避免全表扫描
- 合理使用缓存

### API优化
- 支持分页查询
- 合理使用缓存
- 压缩响应数据

## 安全考虑

### 认证授权
- JWT Token认证
- 基于角色的权限控制
- 资源访问权限验证

### 数据安全
- 敏感数据加密存储
- SQL注入防护
- XSS攻击防护

## 故障排查

### 常见问题
1. **数据库连接失败**
   - 检查数据库配置
   - 确认网络连通性

2. **权限错误**
   - 检查JWT Token有效性
   - 确认用户权限

3. **查询性能问题**
   - 检查SQL执行计划
   - 确认索引使用情况

## 版本更新

### 版本1.0.0
- 基础任务管理功能
- 申请管理功能
- 地理位置搜索
- 基础认证授权

### 后续计划
- 支付集成
- 消息通知
- 评价系统
- 推荐算法优化