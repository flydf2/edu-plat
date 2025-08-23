# 通知服务 (Notice Service)

## 📖 服务简介

通知服务是家教平台微服务系统的消息通知核心组件，负责系统通知、用户通知、消息推送等核心功能。该服务为用户提供及时、准确的通知信息，支持多种通知方式和个性化设置，是平台信息传递的重要渠道。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   通知服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│ Notice Service  │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  Notice Mgmt    │    │  Notice Data    │
│                 │    │  Push Service   │    │  Push Data      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **通知管理**: 通知创建、发送、状态管理
- **推送服务**: 实时推送、离线推送、批量推送
- **模板管理**: 通知模板、变量替换、多语言支持
- **用户设置**: 通知偏好、免打扰设置、订阅管理

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **消息队列**: RabbitMQ (计划中)
- **推送服务**: FCM、APNS (计划中)
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **WebSocket**: 实时推送
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 通知管理
- **通知创建**: 支持多种通知类型和内容格式
- **通知发送**: 实时发送和定时发送
- **状态跟踪**: 发送状态、阅读状态、送达状态
- **批量操作**: 批量发送和批量管理

### 2. 推送服务
- **实时推送**: WebSocket实时消息推送
- **离线推送**: 移动端推送通知
- **邮件推送**: 邮件通知服务
- **短信推送**: 短信通知服务

### 3. 模板管理
- **通知模板**: 可配置的通知模板
- **变量替换**: 动态内容变量替换
- **多语言**: 多语言模板支持
- **版本管理**: 模板版本控制

### 4. 用户设置
- **通知偏好**: 用户通知类型偏好设置
- **免打扰**: 免打扰时间和模式设置
- **订阅管理**: 通知订阅和取消订阅
- **频率控制**: 通知频率限制设置

## 📁 项目结构

```
notice-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   ├── 📁 pusher/            # 推送服务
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
cd services/notice-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8092
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: notice_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

notice:
  max_title_length: 100
  max_content_length: 1000
  enable_template: true
  enable_multilang: true
  retention_days: 1095  # 3年

push:
  # WebSocket配置
  websocket:
    enabled: true
    path: "/ws/notice"
    ping_interval: 30s
    pong_wait: 60s
  
  # 邮件推送配置
  email:
    enabled: true
    smtp_host: smtp.gmail.com
    smtp_port: 587
    username: your-email@gmail.com
    password: your-password
  
  # 短信推送配置
  sms:
    enabled: false
    provider: "aliyun"
    access_key: your-access-key
    secret_key: your-secret-key
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/notice-service cmd/main.go
./bin/notice-service
```

### 4. 健康检查
```bash
curl http://localhost:8092/health
```

## 📚 API接口

### 通知管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/notices` | 创建通知 |
| `GET` | `/api/v1/notices/:id` | 获取通知详情 |
| `PUT` | `/api/v1/notices/:id` | 更新通知 |
| `DELETE` | `/api/v1/notices/:id` | 删除通知 |
| `GET` | `/api/v1/notices` | 获取通知列表 |
| `POST` | `/api/v1/notices/:id/send` | 发送通知 |
| `POST` | `/api/v1/notices/batch` | 批量发送通知 |

### 推送管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/push/send` | 发送推送 |
| `GET` | `/api/v1/push/status` | 获取推送状态 |
| `POST` | `/api/v1/push/batch` | 批量推送 |
| `GET` | `/api/v1/push/history` | 获取推送历史 |

### 模板管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/templates` | 创建模板 |
| `GET` | `/api/v1/templates` | 获取模板列表 |
| `PUT` | `/api/v1/templates/:id` | 更新模板 |
| `DELETE` | `/api/v1/templates/:id` | 删除模板 |
| `POST` | `/api/v1/templates/:id/test` | 测试模板 |

### 用户设置接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/settings` | 获取用户设置 |
| `PUT` | `/api/v1/settings` | 更新用户设置 |
| `POST` | `/api/v1/settings/subscribe` | 订阅通知 |
| `DELETE` | `/api/v1/settings/subscribe` | 取消订阅 |

## 🗄️ 数据库设计

### 核心表结构
- **notices**: 通知基本信息
- **notice_content**: 通知详细内容
- **notice_templates**: 通知模板
- **notice_sends**: 通知发送记录
- **user_notice_settings**: 用户通知设置
- **notice_subscriptions**: 通知订阅关系

### 数据模型特点
- **内容分离**: 通知基本信息和详细内容分离存储
- **模板支持**: 支持可配置的通知模板
- **发送记录**: 完整的发送状态记录
- **用户设置**: 个性化的用户通知设置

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

### 推送测试
```bash
# 测试通知发送
curl -X POST http://localhost:8092/api/v1/notices \
  -H "Content-Type: application/json" \
  -d '{"title": "测试通知", "content": "测试内容", "user_ids": [1,2,3]}'
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **推送性能**: 推送发送性能统计
- **送达率**: 通知送达成功率
- **缓存命中率**: Redis缓存使用情况

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t notice-service .

# 运行容器
docker run -d \
  --name notice-service \
  -p 8092:8092 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  notice-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: notice-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: notice-service
  template:
    metadata:
      labels:
        app: notice-service
    spec:
      containers:
      - name: notice-service
        image: notice-service:latest
        ports:
        - containerPort: 8092
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | notice_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8092 | 服务端口 |
| `ENABLE_TEMPLATE` | true | 是否启用模板 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **Message Service**: 消息推送
- **Redis**: 通知缓存和推送缓存

### 被依赖服务
- **所有业务服务**: 系统通知和用户通知
- **前端应用**: 实时通知推送
- **移动应用**: 推送通知

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 通知模板、用户设置、推送状态
- **本地缓存**: 配置信息和静态数据
- **推送缓存**: 推送结果缓存

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### 推送优化
- **异步推送**: 推送异步处理
- **批量推送**: 批量推送优化
- **重试机制**: 推送失败重试
- **限流控制**: 推送频率控制

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **推送失败**: 降级到基础推送
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **推送失败**: 降级到基础推送
- **缓存故障**: 直接查询数据库
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 数据安全
- **权限控制**: 基于用户的通知权限控制
- **内容验证**: 通知内容有效性验证
- **频率限制**: 通知发送频率限制
- **内容过滤**: 敏感内容过滤

### 访问安全
- **用户验证**: 严格的用户身份验证
- **操作审计**: 完整的操作记录
- **API限流**: 防止API滥用
- **IP白名单**: 支持IP地址白名单

## 📚 开发指南

### 添加新推送渠道
1. 实现推送接口
2. 添加配置选项
3. 更新推送逻辑
4. 添加相应的测试

### 扩展通知类型
1. 在通知表中添加类型字段
2. 实现类型处理逻辑
3. 更新API接口和文档
4. 添加相应的测试用例

## 📞 联系方式

- **服务负责人**: Notice Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 通知服务是系统的消息传递核心，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的推送服务和用户设置管理。