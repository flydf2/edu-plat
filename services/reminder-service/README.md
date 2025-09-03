# 提醒服务 (Reminder Service)

## 📖 服务简介

提醒服务是家教平台微服务系统的智能提醒核心组件，负责处理平台上的各种提醒类型，包括学习提醒、考试提醒、任务提醒、课程提醒等。该服务为用户提供个性化的提醒服务，支持多种提醒方式、智能调度和用户偏好设置，是平台用户体验提升的重要基础。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   提醒服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│ Reminder Service│◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │ Reminder Mgmt   │    │  Reminder Data  │
│                 │    │ Scheduler       │    │  Schedule Data  │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **提醒管理**: 提醒创建、编辑、删除、状态管理
- **智能调度**: 基于时间和用户行为的智能提醒调度
- **多渠道推送**: 站内消息、邮件、短信、推送通知
- **用户偏好**: 个性化提醒设置和偏好管理

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **消息队列**: RabbitMQ (计划中)
- **定时任务**: Cron调度器
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化
- **WebSocket**: 实时提醒推送

## 🔧 核心功能

### 1. 提醒管理
- **提醒创建**: 支持多种提醒类型创建
- **提醒编辑**: 提醒内容和属性修改
- **提醒删除**: 提醒删除和批量删除
- **提醒状态**: 完整的状态流转管理

### 2. 智能调度
- **时间调度**: 基于时间的提醒调度
- **行为调度**: 基于用户行为的智能调度
- **优先级管理**: 提醒优先级和冲突处理
- **批量调度**: 支持批量提醒调度

### 3. 多渠道推送
- **站内消息**: 平台内部消息推送
- **邮件通知**: 邮件提醒服务
- **短信通知**: 短信提醒服务
- **推送通知**: 移动端推送通知

### 4. 用户偏好
- **提醒方式**: 用户偏好的提醒方式设置
- **时间偏好**: 用户偏好的提醒时间设置
- **频率控制**: 提醒频率和强度控制
- **分类偏好**: 不同类型提醒的偏好设置

## 📁 项目结构

```
reminder-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   ├── 📁 scheduler/         # 提醒调度器
│   ├── 📁 notifier/          # 通知推送器
│   └── 📁 utils/             # 工具函数
├── 📁 pkg/                    # 公共包
│   ├── 📁 config/            # 配置管理
│   ├── 📁 database/          # 数据库连接
│   ├── 📁 logger/            # 日志工具
│   ├── 📁 validator/         # 数据验证
│   └── 📁 scheduler/         # 调度工具
├── 📁 configs/                # 配置文件
│   └── config.yaml           # 服务配置
├── 📁 migrations/             # 数据库迁移
├── 📁 test/                   # 测试文件
├── 📁 docs/                   # 文档
├── go.mod                     # Go模块文件
└── README.md                  # 服务说明
```

## 🚀 快速开始

### 环境要求
- **Go**: 1.23.0+
- **MySQL**: 8.0+
- **Redis**: 6.0+

### 1. 安装依赖
```bash
cd services/reminder-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8095
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: reminder_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

reminder:
  max_concurrent: 100
  retry_count: 3
  enable_scheduler: true
  enable_notification: true

scheduler:
  worker_pool_size: 10
  queue_size: 1000
  check_interval: 30s
  max_retry_delay: 1h

notification:
  email:
    enabled: true
    smtp_host: smtp.gmail.com
    smtp_port: 587
    username: your-email@gmail.com
    password: your-password
  
  sms:
    enabled: false
    provider: twilio
    account_sid: your-account-sid
    auth_token: your-auth-token
  
  push:
    enabled: true
    fcm_key: your-fcm-key
    apns_key: your-apns-key
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/reminder-service cmd/main.go
./bin/reminder-service
```

### 4. 健康检查
```bash
curl http://localhost:8095/health
```

## 📚 API接口

### 提醒管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/reminders` | 创建提醒 |
| `GET` | `/api/v1/reminders` | 获取提醒列表 |
| `GET` | `/api/v1/reminders/:id` | 获取提醒详情 |
| `PUT` | `/api/v1/reminders/:id` | 更新提醒 |
| `DELETE` | `/api/v1/reminders/:id` | 删除提醒 |
| `POST` | `/api/v1/reminders/:id/status` | 更新提醒状态 |

### 调度管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/reminders/:id/schedule` | 调度提醒 |
| `GET` | `/api/v1/reminders/:id/schedule` | 获取提醒调度 |
| `PUT` | `/api/v1/reminders/:id/schedule` | 更新提醒调度 |
| `DELETE` | `/api/v1/reminders/:id/schedule` | 取消提醒调度 |

### 用户偏好接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/users/:id/preferences` | 获取用户偏好 |
| `PUT` | `/api/v1/users/:id/preferences` | 更新用户偏好 |
| `POST` | `/api/v1/users/:id/preferences/test` | 测试提醒设置 |

### 通知接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/notifications/send` | 发送通知 |
| `GET` | `/api/v1/notifications/history` | 获取通知历史 |
| `POST` | `/api/v1/notifications/batch` | 批量发送通知 |

## 🗄️ 数据库设计

### 核心表结构
- **reminders**: 提醒基本信息
- **reminder_schedules**: 提醒调度信息
- **reminder_templates**: 提醒模板
- **user_preferences**: 用户偏好设置
- **notification_logs**: 通知发送日志
- **reminder_histories**: 提醒执行历史

### 数据模型特点
- **提醒类型**: 支持多种提醒类型扩展
- **调度设计**: 灵活的调度策略支持
- **模板系统**: 可复用的提醒模板
- **历史记录**: 完整的提醒执行记录

## 🧪 测试

### 单元测试
```bash
# 运行所有测试
go test ./...

# 运行特定测试
go test ./internal/service

# 生成测试覆盖率
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### 集成测试
```bash
# 启动测试数据库
docker-compose -f test/docker-compose.yml up -d

# 运行集成测试
go test -tags=integration ./...
```

### 提醒测试
```bash
# 测试提醒创建
curl -X POST http://localhost:8095/api/v1/reminders \
  -H "Content-Type: application/json" \
  -d '{"title": "测试提醒", "content": "这是一个测试提醒", "type": "learning", "scheduled_at": "2024-01-01T10:00:00Z"}'
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **调度性能**: 提醒调度器性能
- **推送性能**: 通知推送性能
- **成功率**: 提醒发送成功率统计

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t reminder-service .

# 运行容器
docker run -d \
  --name reminder-service \
  -p 8095:8095 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  reminder-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: reminder-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: reminder-service
  template:
    metadata:
      labels:
        app: reminder-service
    spec:
      containers:
      - name: reminder-service
        image: reminder-service:latest
        ports:
        - containerPort: 8095
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | reminder_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8095 | 服务端口 |
| `ENABLE_SCHEDULER` | true | 是否启用调度器 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **Message Service**: 站内消息推送
- **Redis**: 提醒缓存和调度缓存

### 被依赖服务
- **Course Service**: 课程提醒服务
- **Task Service**: 任务提醒服务
- **User Service**: 用户提醒统计
- **Analytics Service**: 提醒数据分析

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 提醒信息、调度数据、用户偏好
- **本地缓存**: 配置信息和静态数据
- **提醒缓存**: 热门提醒和用户提醒缓存

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### 调度优化
- **工作池**: 并发提醒处理
- **队列管理**: 提醒优先级队列
- **负载均衡**: 提醒分配负载均衡
- **失败重试**: 提醒失败自动重试

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **调度失败**: 提醒调度器故障处理
4. **推送失败**: 通知推送服务故障处理

### 降级策略
- **调度失败**: 降级到简单队列处理
- **推送失败**: 降级到站内消息
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 数据安全
- **权限控制**: 基于用户的提醒权限控制
- **提醒验证**: 提醒操作有效性验证
- **频率限制**: 提醒创建频率限制
- **防刷机制**: 防止恶意提醒创建

### 访问安全
- **用户验证**: 严格的用户身份验证
- **操作审计**: 完整的操作记录
- **API限流**: 防止API滥用
- **IP白名单**: 支持IP地址白名单

## 📚 开发指南

### 添加新提醒类型
1. 在提醒表中添加类型字段
2. 实现类型处理逻辑
3. 更新API接口和文档
4. 添加相应的测试用例

### 扩展通知渠道
1. 实现新的通知渠道
2. 更新通知配置
3. 添加渠道测试
4. 更新文档和配置

## 📞 联系方式

- **服务负责人**: Reminder Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 提醒服务是系统的用户体验核心，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的提醒调度和通知推送系统。