# 点赞服务 (Like Service)

## 📖 服务简介

点赞服务是家教平台微服务系统的互动核心组件，负责用户点赞、取消点赞、点赞统计等核心功能。该服务为用户提供丰富的互动体验，支持多种点赞类型和实时统计，是平台用户活跃度的重要指标。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   点赞服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│  Like Service   │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  Like Mgmt      │    │  Like Data      │
│                 │    │  Stats Mgmt     │    │  Stats Data     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **点赞管理**: 点赞、取消点赞、点赞状态查询
- **统计服务**: 实时点赞数量统计、排行榜
- **通知服务**: 点赞消息通知、实时推送
- **数据分析**: 点赞趋势分析、用户行为分析

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **消息队列**: RabbitMQ (计划中)
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 点赞管理
- **点赞操作**: 支持课程、教师、文章等多种类型点赞
- **取消点赞**: 用户取消点赞操作
- **点赞状态**: 实时查询用户点赞状态
- **批量操作**: 支持批量点赞和取消点赞

### 2. 统计服务
- **实时统计**: 实时更新点赞数量统计
- **排行榜**: 基于点赞数的热门内容排行榜
- **趋势分析**: 点赞数量变化趋势分析
- **用户统计**: 用户点赞行为统计

### 3. 通知服务
- **点赞通知**: 被点赞用户实时通知
- **消息推送**: 支持多种推送方式
- **通知设置**: 用户通知偏好设置
- **消息历史**: 完整的通知消息历史

### 4. 数据分析
- **行为分析**: 用户点赞行为模式分析
- **内容分析**: 内容受欢迎程度分析
- **趋势预测**: 基于历史数据的趋势预测
- **报表生成**: 定期生成分析报表

## 📁 项目结构

```
like-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   ├── 📁 notifier/          # 通知服务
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
cd services/like-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8090
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: like_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

like:
  max_likes_per_day: 100
  enable_notification: true
  notification_template: "用户 {username} 点赞了你的 {target_type}"
  stats_update_interval: 5s

notification:
  # 邮件通知配置
  email:
    enabled: true
    smtp_host: smtp.gmail.com
    smtp_port: 587
    username: your-email@gmail.com
    password: your-password
  
  # 推送通知配置
  push:
    enabled: true
    fcm_key: your-fcm-key
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/like-service cmd/main.go
./bin/like-service
```

### 4. 健康检查
```bash
curl http://localhost:8090/health
```

## 📚 API接口

### 点赞管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/likes` | 点赞 |
| `DELETE` | `/api/v1/likes` | 取消点赞 |
| `GET` | `/api/v1/likes/status` | 获取点赞状态 |
| `GET` | `/api/v1/likes/count` | 获取点赞数量 |
| `GET` | `/api/v1/likes/users` | 获取点赞用户列表 |
| `POST` | `/api/v1/likes/batch` | 批量点赞操作 |

### 统计查询接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/stats/total` | 获取总点赞数 |
| `GET` | `/api/v1/stats/trend` | 获取点赞趋势 |
| `GET` | `/api/v1/stats/ranking` | 获取点赞排行榜 |
| `GET` | `/api/v1/stats/user` | 获取用户点赞统计 |
| `GET` | `/api/v1/stats/content` | 获取内容点赞统计 |

### 通知管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/notifications` | 获取通知列表 |
| `PUT` | `/api/v1/notifications/:id/read` | 标记通知已读 |
| `DELETE` | `/api/v1/notifications/:id` | 删除通知 |
| `PUT` | `/api/v1/notifications/settings` | 更新通知设置 |

### 数据分析接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/analytics/behavior` | 获取用户行为分析 |
| `GET` | `/api/v1/analytics/content` | 获取内容分析 |
| `GET` | `/api/v1/analytics/trends` | 获取趋势分析 |
| `GET` | `/api/v1/analytics/reports` | 获取分析报表 |

## 🗄️ 数据库设计

### 核心表结构
- **likes**: 点赞记录
- **like_stats**: 点赞统计数据
- **notifications**: 通知消息
- **user_notification_settings**: 用户通知设置
- **like_analytics**: 点赞分析数据

### 数据模型特点
- **实时统计**: 支持实时点赞数量统计
- **通知管理**: 完整的通知消息管理
- **数据分析**: 支持多维度数据分析
- **性能优化**: 高效的查询和统计性能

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

### 性能测试
```bash
# 测试点赞功能
curl -X POST http://localhost:8090/api/v1/likes \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "target_id": 1, "target_type": "course"}'
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **点赞性能**: 点赞操作性能统计
- **统计性能**: 统计数据更新性能
- **缓存命中率**: Redis缓存使用情况

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t like-service .

# 运行容器
docker run -d \
  --name like-service \
  -p 8090:8090 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  like-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: like-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: like-service
  template:
    metadata:
      labels:
        app: like-service
    spec:
      containers:
      - name: like-service
        image: like-service:latest
        ports:
        - containerPort: 8090
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | like_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8090 | 服务端口 |
| `ENABLE_NOTIFICATION` | true | 是否启用通知 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **Message Service**: 消息推送
- **Redis**: 点赞状态和统计缓存

### 被依赖服务
- **Course Service**: 课程点赞展示
- **User Service**: 用户点赞统计
- **Analytics Service**: 点赞数据分析

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 点赞状态、统计数据、排行榜
- **本地缓存**: 配置信息和静态数据
- **统计缓存**: 实时统计数据缓存

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### 实时统计优化
- **异步更新**: 统计数据异步更新
- **批量处理**: 批量统计数据更新
- **增量计算**: 支持增量统计计算
- **缓存预热**: 统计数据缓存预热

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **通知失败**: 降级到基础通知
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **通知失败**: 降级到基础通知
- **统计失败**: 使用缓存数据
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 数据安全
- **权限控制**: 基于用户的点赞权限控制
- **数据验证**: 点赞内容有效性验证
- **频率限制**: 点赞操作频率限制
- **防刷机制**: 防止恶意点赞刷量

### 访问安全
- **用户验证**: 严格的用户身份验证
- **操作审计**: 完整的操作记录
- **API限流**: 防止API滥用
- **IP白名单**: 支持IP地址白名单

## 📚 开发指南

### 添加新点赞类型
1. 在点赞表中添加类型字段
2. 实现类型处理逻辑
3. 更新API接口和文档
4. 添加相应的测试用例

### 扩展通知功能
1. 添加新的通知渠道
2. 实现通知逻辑和模板
3. 更新配置和文档
4. 添加相应的测试

## 📞 联系方式

- **服务负责人**: Like Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 点赞服务是系统的互动核心，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的防刷机制和通知服务。