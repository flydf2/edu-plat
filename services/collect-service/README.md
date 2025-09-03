# 收藏服务 (Collect Service)

## 📖 服务简介

收藏服务是家教平台微服务系统的用户行为核心组件，负责用户收藏、点赞、关注等核心功能。该服务为用户提供个性化的内容收藏和管理能力，支持多种收藏类型和智能推荐。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   收藏服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│ Collect Service │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  Collect Mgmt   │    │  Collect Data   │
│                 │    │  Like Mgmt      │    │  Like Data      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **收藏管理**: 收藏添加、删除、分类、搜索
- **点赞系统**: 点赞、取消点赞、点赞统计
- **关注管理**: 用户关注、取消关注、关注列表
- **推荐系统**: 基于收藏的智能推荐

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

### 1. 收藏管理
- **收藏添加**: 支持课程、教师、文章等多种类型收藏
- **收藏删除**: 单个和批量删除收藏
- **收藏分类**: 用户自定义收藏分类
- **收藏搜索**: 全文搜索和标签搜索

### 2. 点赞系统
- **点赞操作**: 点赞、取消点赞、点赞状态查询
- **点赞统计**: 实时点赞数量统计
- **点赞历史**: 用户点赞历史记录
- **点赞通知**: 点赞消息通知

### 3. 关注管理
- **用户关注**: 关注其他用户
- **取消关注**: 取消关注关系
- **关注列表**: 关注和粉丝列表
- **关注统计**: 关注数和粉丝数统计

### 4. 推荐系统
- **协同过滤**: 基于用户行为的协同过滤推荐
- **内容推荐**: 基于收藏内容的相似推荐
- **热门推荐**: 基于热度的推荐
- **个性化推荐**: 基于用户偏好的个性化推荐

## 📁 项目结构

```
collect-service/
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
cd services/collect-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8088
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: collect_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

collect:
  max_collections: 1000
  max_categories: 20
  enable_recommendation: true
  recommendation_limit: 20

like:
  max_likes_per_day: 100
  enable_notification: true
  notification_template: "用户 {username} 点赞了你的 {target_type}"
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/collect-service cmd/main.go
./bin/collect-service
```

### 4. 健康检查
```bash
curl http://localhost:8088/health
```

## 📚 API接口

### 收藏管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/collections` | 添加收藏 |
| `GET` | `/api/v1/collections/:id` | 获取收藏详情 |
| `PUT` | `/api/v1/collections/:id` | 更新收藏 |
| `DELETE` | `/api/v1/collections/:id` | 删除收藏 |
| `GET` | `/api/v1/collections` | 获取收藏列表 |
| `POST` | `/api/v1/collections/batch` | 批量操作收藏 |

### 点赞管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/likes` | 点赞 |
| `DELETE` | `/api/v1/likes` | 取消点赞 |
| `GET` | `/api/v1/likes/status` | 获取点赞状态 |
| `GET` | `/api/v1/likes/count` | 获取点赞数量 |
| `GET` | `/api/v1/likes/users` | 获取点赞用户列表 |

### 关注管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/follows` | 关注用户 |
| `DELETE` | `/api/v1/follows` | 取消关注 |
| `GET` | `/api/v1/follows/following` | 获取关注列表 |
| `GET` | `/api/v1/follows/followers` | 获取粉丝列表 |
| `GET` | `/api/v1/follows/status` | 获取关注状态 |

### 推荐接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/recommendations` | 获取推荐内容 |
| `GET` | `/api/v1/recommendations/similar` | 获取相似内容 |
| `GET` | `/api/v1/recommendations/popular` | 获取热门内容 |
| `GET` | `/api/v1/recommendations/personal` | 获取个性化推荐 |

## 🗄️ 数据库设计

### 核心表结构
- **collections**: 收藏记录
- **collection_categories**: 收藏分类
- **likes**: 点赞记录
- **follows**: 关注关系
- **user_preferences**: 用户偏好
- **recommendation_logs**: 推荐日志

### 数据模型特点
- **多类型支持**: 支持多种收藏对象类型
- **分类管理**: 用户自定义收藏分类
- **关系设计**: 用户与内容的关联关系
- **推荐数据**: 支持推荐算法的数据存储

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

### 推荐算法测试
```bash
# 测试推荐功能
curl -X GET "http://localhost:8088/api/v1/recommendations?user_id=1&limit=10"
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **收藏操作**: 收藏添加和删除性能
- **推荐性能**: 推荐算法执行性能
- **缓存命中率**: Redis缓存使用情况

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t collect-service .

# 运行容器
docker run -d \
  --name collect-service \
  -p 8088:8088 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  collect-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: collect-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: collect-service
  template:
    metadata:
      labels:
        app: collect-service
    spec:
      containers:
      - name: collect-service
        image: collect-service:latest
        ports:
        - containerPort: 8088
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | collect_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8088 | 服务端口 |
| `ENABLE_RECOMMENDATION` | true | 是否启用推荐 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **Course Service**: 课程信息查询
- **Redis**: 收藏和点赞缓存

### 被依赖服务
- **Course Service**: 课程收藏展示
- **User Service**: 用户关注统计
- **Analytics Service**: 用户行为分析

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 收藏列表、点赞状态、关注关系
- **本地缓存**: 配置信息和静态数据
- **推荐缓存**: 推荐结果缓存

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
- **推荐失败**: 降级到热门内容
- **缓存故障**: 直接查询数据库
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 数据安全
- **权限控制**: 基于用户的收藏权限控制
- **数据验证**: 收藏内容有效性验证
- **频率限制**: 操作频率限制
- **内容过滤**: 敏感内容过滤

### 访问安全
- **用户验证**: 严格的用户身份验证
- **操作审计**: 完整的操作记录
- **API限流**: 防止API滥用
- **IP白名单**: 支持IP地址白名单

## 📚 开发指南

### 添加新收藏类型
1. 在收藏表中添加类型字段
2. 实现类型处理逻辑
3. 更新API接口和文档
4. 添加相应的测试用例

### 扩展推荐算法
1. 实现新的推荐算法
2. 更新推荐配置
3. 添加算法测试
4. 更新文档和配置

## 📞 联系方式

- **服务负责人**: Collect Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 收藏服务是系统的用户行为核心，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的推荐算法和个性化服务。