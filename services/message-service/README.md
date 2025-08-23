# 消息服务 (Message Service)

## 📖 服务简介

消息服务是家教平台微服务系统的通信核心组件，负责即时通讯、消息推送、通知管理等核心功能。该服务支持多种消息类型，包括系统通知、课程消息、订单消息等，并提供实时推送和离线消息存储能力。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   客户端层       │    │   消息服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Web/Mobile    │◄──►│ Message Service │◄──►│   MySQL + Redis │
│  WebSocket     │    │                 │    │                 │
│                 │    │  Message Mgmt   │    │  Message Data   │
│                 │    │  Push Service   │    │  Push Data      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **消息管理**: 消息发送、接收、存储、查询
- **推送服务**: 实时推送、离线推送、批量推送
- **通知管理**: 系统通知、业务通知、模板管理
- **会话管理**: 用户会话、群组会话、消息历史

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **WebSocket**: Gorilla WebSocket
- **消息队列**: RabbitMQ (计划中)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0

### 通信协议
- **HTTP**: RESTful API接口
- **WebSocket**: 实时双向通信
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 消息管理
- **消息发送**: 支持文本、图片、文件等多种消息类型
- **消息接收**: 实时接收和离线消息存储
- **消息查询**: 按时间、类型、会话等条件查询
- **消息状态**: 已读、未读、已发送等状态管理

### 2. 推送服务
- **实时推送**: WebSocket实时消息推送
- **离线推送**: 离线消息存储和推送
- **批量推送**: 支持批量消息推送
- **推送统计**: 推送成功率和失败率统计

### 3. 通知管理
- **系统通知**: 平台公告、系统维护等通知
- **业务通知**: 课程提醒、订单状态等通知
- **模板管理**: 消息模板和变量替换
- **通知设置**: 用户通知偏好设置

### 4. 会话管理
- **用户会话**: 一对一聊天会话
- **群组会话**: 多人聊天会话
- **消息历史**: 完整的消息记录
- **会话状态**: 在线状态、最后活跃时间

## 📁 项目结构

```
message-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 websocket/         # WebSocket处理
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   └── 📁 utils/             # 工具函数
├── 📁 pkg/                    # 公共包
│   ├── 📁 config/            # 配置管理
│   ├── 📁 database/          # 数据库连接
│   ├── 📁 logger/            # 日志工具
│   └── 📁 validator/         # 数据验证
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
cd services/message-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8086
  mode: debug

websocket:
  enabled: true
  path: "/ws"
  ping_interval: 30s
  pong_wait: 60s
  max_message_size: 512

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: message_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

message:
  max_length: 1000
  retention_days: 365
  batch_size: 100
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/message-service cmd/main.go
./bin/message-service
```

### 4. 健康检查
```bash
curl http://localhost:8086/health
```

## 📚 API接口

### 消息管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/messages/send` | 发送消息 |
| `GET` | `/api/v1/messages/:id` | 获取消息详情 |
| `GET` | `/api/v1/messages` | 获取消息列表 |
| `PUT` | `/api/v1/messages/:id/read` | 标记消息已读 |
| `DELETE` | `/api/v1/messages/:id` | 删除消息 |

### 会话管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/conversations` | 创建会话 |
| `GET` | `/api/v1/conversations` | 获取会话列表 |
| `GET` | `/api/v1/conversations/:id` | 获取会话详情 |
| `PUT` | `/api/v1/conversations/:id` | 更新会话 |
| `DELETE` | `/api/v1/conversations/:id` | 删除会话 |

### 通知管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/notifications/send` | 发送通知 |
| `GET` | `/api/v1/notifications` | 获取通知列表 |
| `PUT` | `/api/v1/notifications/:id/read` | 标记通知已读 |
| `GET` | `/api/v1/notifications/templates` | 获取通知模板 |

### WebSocket接口
| 路径 | 描述 |
|------|------|
| `/ws` | WebSocket连接端点 |
| `/ws/chat` | 聊天WebSocket端点 |
| `/ws/notification` | 通知WebSocket端点 |

## 🗄️ 数据库设计

### 核心表结构
- **messages**: 消息记录
- **conversations**: 会话信息
- **conversation_users**: 会话用户关联
- **notifications**: 通知记录
- **notification_templates**: 通知模板
- **user_notification_settings**: 用户通知设置

### 数据模型特点
- **消息存储**: 支持大文本和文件消息
- **会话管理**: 一对一和群组会话支持
- **通知模板**: 可配置的通知模板系统
- **用户设置**: 个性化的通知偏好设置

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

### WebSocket测试
```bash
# 使用wscat测试WebSocket
wscat -c ws://localhost:8086/ws
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **WebSocket连接**: 活跃连接数统计
- **消息处理**: 消息发送和接收性能
- **推送成功率**: 推送成功率和失败率

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t message-service .

# 运行容器
docker run -d \
  --name message-service \
  -p 8086:8086 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  message-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: message-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: message-service
  template:
    metadata:
      labels:
        app: message-service
    spec:
      containers:
      - name: message-service
        image: message-service:latest
        ports:
        - containerPort: 8086
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | message_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8086 | 服务端口 |
| `WS_ENABLED` | true | 是否启用WebSocket |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **Redis**: 消息缓存和会话管理
- **MySQL**: 消息持久化存储

### 被依赖服务
- **所有业务服务**: 消息发送和通知
- **前端应用**: 实时消息推送
- **移动应用**: 推送通知

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 活跃会话、在线用户
- **本地缓存**: 配置信息和静态数据
- **消息缓存**: 热门消息和会话缓存

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### WebSocket优化
- **连接池**: WebSocket连接管理
- **心跳机制**: 连接保活和检测
- **负载均衡**: 多实例负载均衡
- **消息队列**: 异步消息处理

## 🚨 故障处理

### 常见问题
1. **WebSocket断开**: 自动重连机制
2. **消息丢失**: 消息确认和重发机制
3. **推送失败**: 降级到HTTP通知
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **实时推送失败**: 降级到HTTP轮询
- **WebSocket不可用**: 降级到HTTP长轮询
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 消息安全
- **用户验证**: 严格的用户身份验证
- **权限控制**: 基于角色的消息访问控制
- **内容过滤**: 消息内容安全过滤
- **加密传输**: 敏感消息加密传输

### 连接安全
- **连接验证**: WebSocket连接身份验证
- **频率限制**: 消息发送频率限制
- **IP白名单**: 支持IP地址白名单
- **会话管理**: 安全的会话管理

## 📚 开发指南

### 添加新消息类型
1. 在消息表中添加类型字段
2. 实现消息处理逻辑
3. 更新API接口和文档
4. 添加相应的测试用例

### 扩展推送功能
1. 添加新的推送渠道
2. 实现推送逻辑和模板
3. 更新配置和文档
4. 添加相应的测试

## 📞 联系方式

- **服务负责人**: Message Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 消息服务是系统的通信核心，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的消息确认和重发机制。