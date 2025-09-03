# 关系服务 (Relation Service)

## 📖 服务简介

关系服务是家教平台微服务系统的社交关系核心组件，负责用户关注、好友关系、黑名单等核心功能。该服务为用户提供丰富的社交互动能力，支持多种关系类型和智能推荐，是平台用户关系管理的重要基础。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   关系服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│ Relation Service│◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  Follow Mgmt    │    │  Relation Data  │
│                 │    │  Friend Mgmt    │    │  Friend Data    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **关注管理**: 用户关注、取消关注、关注列表
- **好友管理**: 好友添加、删除、好友列表
- **黑名单管理**: 黑名单添加、删除、黑名单列表
- **关系推荐**: 基于关系的智能推荐

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **搜索引擎**: Elasticsearch (计划中)
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 关注管理
- **关注操作**: 关注其他用户
- **取消关注**: 取消关注关系
- **关注列表**: 关注和粉丝列表
- **关注统计**: 关注数和粉丝数统计

### 2. 好友管理
- **好友添加**: 发送好友请求
- **好友确认**: 确认好友请求
- **好友删除**: 删除好友关系
- **好友列表**: 好友列表和分组

### 3. 黑名单管理
- **黑名单添加**: 添加用户到黑名单
- **黑名单删除**: 从黑名单移除用户
- **黑名单列表**: 黑名单用户列表
- **黑名单检查**: 检查用户是否在黑名单中

### 4. 关系推荐
- **关注推荐**: 基于用户行为的关注推荐
- **好友推荐**: 基于共同好友的推荐
- **相似用户**: 基于兴趣的相似用户推荐
- **热门用户**: 基于热度的用户推荐

## 📁 项目结构

```
relation-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   ├── 📁 recommender/       # 推荐算法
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
cd services/relation-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8093
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: relation_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

relation:
  max_following: 5000
  max_followers: 10000
  max_friends: 1000
  max_blacklist: 1000
  enable_recommendation: true
  recommendation_limit: 20

friend:
  auto_accept: false
  max_pending_requests: 100
  request_expire_days: 30
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/relation-service cmd/main.go
./bin/relation-service
```

### 4. 健康检查
```bash
curl http://localhost:8093/health
```

## 📚 API接口

### 关注管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/follows` | 关注用户 |
| `DELETE` | `/api/v1/follows` | 取消关注 |
| `GET` | `/api/v1/follows/following` | 获取关注列表 |
| `GET` | `/api/v1/follows/followers` | 获取粉丝列表 |
| `GET` | `/api/v1/follows/status` | 获取关注状态 |
| `GET` | `/api/v1/follows/count` | 获取关注统计 |

### 好友管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/friends/request` | 发送好友请求 |
| `PUT` | `/api/v1/friends/accept` | 接受好友请求 |
| `PUT` | `/api/v1/friends/reject` | 拒绝好友请求 |
| `DELETE` | `/api/v1/friends` | 删除好友 |
| `GET` | `/api/v1/friends` | 获取好友列表 |
| `GET` | `/api/v1/friends/requests` | 获取好友请求列表 |

### 黑名单管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/blacklist` | 添加到黑名单 |
| `DELETE` | `/api/v1/blacklist` | 从黑名单移除 |
| `GET` | `/api/v1/blacklist` | 获取黑名单列表 |
| `GET` | `/api/v1/blacklist/status` | 检查黑名单状态 |

### 推荐接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/recommendations/follow` | 获取关注推荐 |
| `GET` | `/api/v1/recommendations/friend` | 获取好友推荐 |
| `GET` | `/api/v1/recommendations/similar` | 获取相似用户 |
| `GET` | `/api/v1/recommendations/popular` | 获取热门用户 |

## 🗄️ 数据库设计

### 核心表结构
- **follows**: 关注关系
- **friends**: 好友关系
- **friend_requests**: 好友请求
- **blacklist**: 黑名单
- **user_relations**: 用户关系统计
- **relation_logs**: 关系变更日志

### 数据模型特点
- **关系设计**: 支持多种用户关系类型
- **状态管理**: 完整的关系状态管理
- **统计优化**: 高效的关系统计查询
- **日志记录**: 完整的关系变更记录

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

### 关系测试
```bash
# 测试关注功能
curl -X POST http://localhost:8093/api/v1/follows \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "target_id": 2}'
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **关系操作**: 关系添加和删除性能
- **推荐性能**: 推荐算法执行性能
- **缓存命中率**: Redis缓存使用情况

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t relation-service .

# 运行容器
docker run -d \
  --name relation-service \
  -p 8093:8093 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  relation-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: relation-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: relation-service
  template:
    metadata:
      labels:
        app: relation-service
    spec:
      containers:
      - name: relation-service
        image: relation-service:latest
        ports:
        - containerPort: 8093
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | relation_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8093 | 服务端口 |
| `ENABLE_RECOMMENDATION` | true | 是否启用推荐 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **Message Service**: 关系变更通知
- **Redis**: 关系缓存和推荐缓存

### 被依赖服务
- **User Service**: 用户关系统计
- **Course Service**: 教师关注展示
- **Analytics Service**: 用户关系分析

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 关系状态、统计数据、推荐结果
- **本地缓存**: 配置信息和静态数据
- **关系缓存**: 用户关系缓存

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### 推荐算法优化
- **算法选择**: 多种推荐算法支持
- **参数调优**: 推荐算法参数优化
- **实时计算**: 实时推荐计算
- **离线计算**: 离线推荐预计算

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **推荐失败**: 降级到热门推荐
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **推荐失败**: 降级到热门用户
- **缓存故障**: 直接查询数据库
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 数据安全
- **权限控制**: 基于用户的关系权限控制
- **关系验证**: 关系操作有效性验证
- **频率限制**: 关系操作频率限制
- **防刷机制**: 防止恶意关系操作

### 访问安全
- **用户验证**: 严格的用户身份验证
- **操作审计**: 完整的操作记录
- **API限流**: 防止API滥用
- **IP白名单**: 支持IP地址白名单

## 📚 开发指南

### 添加新关系类型
1. 在关系表中添加类型字段
2. 实现类型处理逻辑
3. 更新API接口和文档
4. 添加相应的测试用例

### 扩展推荐算法
1. 实现新的推荐算法
2. 更新推荐配置
3. 添加算法测试
4. 更新文档和配置

## 📞 联系方式

- **服务负责人**: Relation Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 关系服务是系统的社交关系核心，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的推荐算法和关系管理。