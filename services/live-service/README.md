# 直播服务 (Live Service)

## 📖 服务简介

直播服务是家教平台微服务系统的核心组件之一，负责提供完整的在线直播功能。该服务支持直播间管理、实时聊天、观众互动等功能，为教育平台提供高质量的直播教学体验。

## 📚 文档资源

### 开发文档
- [开发指南](DEVELOPMENT.md) - 完整的开发流程、环境配置和部署指南
- [推流功能开发指南](docs/streaming-development-guide.md) - 推流功能的详细开发文档
- [推流测试报告](docs/streaming-test-report.md) - 推流功能的完整测试过程和结果

### API文档
- [API接口文档](docs/api/) - 详细的API接口说明和使用示例

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   直播服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│  Live Service   │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  Room Mgmt      │    │   Live Data     │
│                 │    │  Chat System    │    │   Chat Data     │
│                 │    │  Viewer Mgmt    │    │   Stats Data    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **直播间管理**: 创建、更新、删除直播间
- **直播控制**: 开始、暂停、结束直播
- **观众管理**: 用户进入/离开直播间
- **实时聊天**: 文字消息、礼物互动
- **数据统计**: 观看数据、互动统计

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **认证**: JWT + 自定义认证中间件
- **追踪**: 分布式链路追踪

### 通信协议
- **HTTP**: RESTful API接口
- **WebSocket**: 实时聊天通信（计划中）
- **gRPC**: 微服务间通信（计划中）

## 🔧 核心功能

### 1. 直播间管理
- **创建直播间**: 设置标题、描述、分类等
- **更新直播间**: 修改直播间信息
- **删除直播间**: 删除不需要的直播间
- **直播间列表**: 获取直播间列表

### 2. 直播控制
- **开始直播**: 启动直播流
- **暂停直播**: 临时暂停直播
- **结束直播**: 结束直播并保存记录
- **直播状态**: 实时监控直播状态

### 3. 观众管理
- **加入直播间**: 用户进入直播间
- **离开直播间**: 用户离开直播间
- **观众列表**: 获取在线观众
- **观看统计**: 观看时长、人数统计

### 4. 实时聊天
- **发送消息**: 发送文字消息
- **礼物系统**: 发送虚拟礼物
- **消息管理**: 删除不当消息
- **系统消息**: 系统通知消息

### 5. 数据统计
- **观看统计**: 观看人数、时长统计
- **互动统计**: 点赞、分享、评论统计
- **收益统计**: 礼物收益统计
- **历史数据**: 历史直播数据分析

## 📁 项目结构

```
live-service/
├── 📁 cmd/                    # 服务入口
│   ├── http/                 # HTTP服务入口
│   │   └── main.go          # 主程序
│   └── migrate/             # 数据库迁移工具
│       └── main.go          # 迁移程序
├── 📁 internal/               # 内部包
│   ├── 📁 config/            # 配置管理
│   │   └── config.go        # 配置结构
│   ├── 📁 di/                # 依赖注入
│   │   └── di.go            # DI容器
│   ├── 📁 dto/               # 数据传输对象
│   │   └── response/        # 响应结构
│   ├── 📁 handler/           # HTTP处理器
│   │   ├── live_room_handler.go     # 直播间处理器
│   │   ├── live_viewer_handler.go   # 观众处理器
│   │   ├── live_chat_handler.go     # 聊天处理器
│   │   └── health_handler.go        # 健康检查
│   ├── 📁 middleware/        # 中间件
│   │   ├── auth.go          # JWT认证
│   │   ├── cors.go          # 跨域处理
│   │   ├── logging.go       # 日志记录
│   │   └── tracing.go       # 链路追踪
│   ├── 📁 model/             # 数据模型
│   │   ├── live_room.go     # 直播间模型
│   │   ├── live_viewer.go   # 观众模型
│   │   ├── live_chat.go     # 聊天模型
│   │   ├── live_stats.go    # 统计模型
│   │   └── user.go          # 用户模型
│   ├── 📁 repository/        # 数据访问层
│   │   ├── live_room_repository.go     # 直播间仓库
│   │   ├── live_viewer_repository.go   # 观众仓库
│   │   └── live_chat_repository.go     # 聊天仓库
│   └── 📁 service/           # 业务逻辑层
│       ├── live_room_service.go        # 直播间服务
│       ├── live_viewer_service.go      # 观众服务
│       └── live_chat_service.go        # 聊天服务
├── 📁 pkg/                    # 公共包
│   ├── 📁 database/          # 数据库连接
│   │   ├── mysql.go         # MySQL连接
│   │   └── redis.go         # Redis连接
│   ├── 📁 logger/            # 日志工具
│   │   └── logger.go        # 日志配置
│   └── 📁 utils/             # 工具函数
│       └── global.go        # 通用工具
├── 📁 migrations/             # 数据库迁移
│   ├── 20250825001_create_live_service_tables.go
│   └── migrations.go
├── 📁 configs/                # 配置文件
│   └── config.yaml           # 服务配置
├── 📁 docs/                   # 文档
└── README.md                  # 服务说明
```

## 🚀 快速开始

### 环境要求
- **Go**: 1.23.0+
- **MySQL**: 8.0+
- **Redis**: 6.0+

### 1. 克隆项目
```bash
cd services/live-service
```

### 2. 安装依赖
```bash
go mod init github.com/edt-platform/service-edt-plat/services/live-service
go mod tidy
```

### 3. 配置环境
```yaml
# configs/config.yaml
server:
  mode: debug
  port: 8095
  domain: http://localhost:8095

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: live_service
    charset: utf8mb4

redis:
  host: localhost
  port: 6379
  password: ""
  db: 3

jwt:
  secret: your-secret-key
  expires_in: 24h
```

### 4. 创建数据库
```sql
CREATE DATABASE live_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 5. 运行迁移
```bash
go run cmd/migrate/main.go -action=migrate
```

### 6. 启动服务
```bash
# 开发模式
go run cmd/http/main.go

# 生产模式
go build -o bin/live-service cmd/http/main.go
./bin/live-service
```

### 7. 健康检查
```bash
curl http://localhost:8095/health
```

## 📚 API接口

### 直播间管理接口
| 方法 | 路径 | 描述 | 认证 |
|------|------|------|------|
| `POST` | `/api/v1/rooms` | 创建直播间 | ✅ |
| `GET` | `/api/v1/rooms` | 获取直播间列表 | ❌ |
| `GET` | `/api/v1/rooms/{roomId}` | 获取直播间详情 | ❌ |
| `PUT` | `/api/v1/rooms/{roomId}` | 更新直播间 | ✅ |
| `DELETE` | `/api/v1/rooms/{roomId}` | 删除直播间 | ✅ |
| `GET` | `/api/v1/rooms/my` | 获取我的直播间 | ✅ |

### 直播控制接口
| 方法 | 路径 | 描述 | 认证 |
|------|------|------|------|
| `POST` | `/api/v1/rooms/{roomId}/start` | 开始直播 | ✅ |
| `POST` | `/api/v1/rooms/{roomId}/stop` | 结束直播 | ✅ |
| `POST` | `/api/v1/rooms/{roomId}/pause` | 暂停直播 | ✅ |

### 观众管理接口
| 方法 | 路径 | 描述 | 认证 |
|------|------|------|------|
| `POST` | `/api/v1/rooms/{roomId}/viewers/join` | 加入直播间 | ✅ |
| `POST` | `/api/v1/rooms/{roomId}/viewers/leave` | 离开直播间 | ✅ |
| `GET` | `/api/v1/rooms/{roomId}/viewers` | 获取观众列表 | ❌ |
| `GET` | `/api/v1/rooms/{roomId}/viewers/count` | 获取观看人数 | ❌ |
| `POST` | `/api/v1/rooms/{roomId}/viewers/heartbeat` | 心跳保活 | ✅ |

### 聊天系统接口
| 方法 | 路径 | 描述 | 认证 |
|------|------|------|------|
| `POST` | `/api/v1/rooms/{roomId}/chats/message` | 发送消息 | ✅ |
| `POST` | `/api/v1/rooms/{roomId}/chats/gift` | 发送礼物 | ✅ |
| `GET` | `/api/v1/rooms/{roomId}/chats` | 获取聊天记录 | ❌ |
| `GET` | `/api/v1/rooms/{roomId}/chats/recent` | 获取最近消息 | ❌ |
| `DELETE` | `/api/v1/rooms/{roomId}/chats/{messageId}` | 删除消息 | ✅ |

### 互动接口
| 方法 | 路径 | 描述 | 认证 |
|------|------|------|------|
| `POST` | `/api/v1/rooms/{roomId}/like` | 点赞直播间 | ❌ |
| `POST` | `/api/v1/rooms/{roomId}/share` | 分享直播间 | ❌ |
| `GET` | `/api/v1/rooms/{roomId}/stats` | 获取统计信息 | ❌ |

## 🗄️ 数据库设计

### 核心表结构
- **live_service_users**: 用户信息
- **live_service_rooms**: 直播间信息
- **live_service_viewers**: 观看记录
- **live_service_chats**: 聊天消息
- **live_service_stats**: 统计数据

### 数据模型特点
- **状态管理**: 完整的直播状态管理
- **实时统计**: 高效的观看数据统计
- **消息存储**: 完整的聊天记录保存
- **性能优化**: 索引优化和查询优化

## 🔒 安全特性

### 数据安全
- **权限控制**: 基于用户角色的权限控制
- **数据验证**: 严格的输入数据验证
- **SQL注入防护**: 使用ORM防止SQL注入
- **XSS防护**: 输入内容清理和转义

### 访问安全
- **JWT认证**: 基于JWT的用户认证
- **CORS控制**: 跨域访问控制
- **API限流**: 防止API滥用
- **日志审计**: 完整的操作日志记录

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **分布式追踪**: 请求链路追踪
- **性能监控**: API响应时间统计

### 关键指标
- **直播质量**: 直播稳定性和质量指标
- **用户活跃**: 观看时长和互动统计
- **系统性能**: 响应时间和吞吐量
- **错误监控**: 错误率和异常统计

## 🚀 部署

### Docker部署
```
# 构建镜像
docker build -t live-service .

# 运行容器
docker run -d \
  --name live-service \
  -p 8095:8095 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  live-service
```

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | live_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8095 | 服务端口 |

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **Trace Service**: 链路追踪

### 被依赖服务
- **Gateway Service**: API网关路由
- **Frontend**: 前端应用

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 直播间状态、观众信息
- **本地缓存**: 配置信息缓存
- **查询优化**: 数据库查询优化

### 数据库优化
- **索引优化**: 关键字段索引
- **连接池**: 数据库连接复用
- **分页查询**: 大数据量分页处理

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **服务不可用**: 健康检查和自动重启

### 降级策略
- **功能降级**: 非核心功能临时关闭
- **数据降级**: 降级到基础数据查询
- **服务降级**: 返回默认响应

## 📞 联系方式

- **服务负责人**: Live Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 直播服务是系统的核心功能组件，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的监控和告警机制。