# 用户服务 (User Service)

## 📖 服务简介

用户服务是家教平台微服务系统的核心业务组件，负责用户信息管理、教师认证、用户关系维护等核心功能。该服务提供完整的用户生命周期管理，支持学生和教师两种主要用户类型。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   用户服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│  User Service   │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  User Mgmt      │    │  User Profiles  │
│                 │    │  Teacher Auth   │    │  Teacher Stats  │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **用户管理**: 用户注册、信息维护、状态管理
- **教师认证**: 身份验证、资质审核、认证状态
- **用户关系**: 关注、黑名单、好友关系
- **数据统计**: 用户活跃度、教师课程统计

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务) + gRPC
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0
- **容器化**: Docker + Docker Compose

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 用户管理
- **用户注册**: 学生和教师注册流程
- **信息维护**: 个人资料、头像、联系方式
- **状态管理**: 账户状态、封禁、删除
- **数据验证**: 手机号、邮箱、身份证验证

### 2. 教师认证
- **身份验证**: 身份证、学历证书验证
- **资质审核**: 教学经验、专业背景审核
- **认证状态**: 待审核、已认证、认证失败
- **认证流程**: 多步骤认证流程管理

### 3. 用户关系
- **关注系统**: 学生关注教师、教师互相关注
- **黑名单**: 用户黑名单管理
- **好友关系**: 好友添加、删除、分组
- **关系统计**: 关注数、粉丝数统计

### 4. 数据统计
- **用户活跃度**: 登录频率、在线时长
- **教师统计**: 课程数量、学生数量、评分
- **行为分析**: 用户行为模式分析
- **报表生成**: 用户数据报表

## 📁 项目结构

```
user-service/
├── 📁 cmd/                    # 服务入口
│   ├── main.go               # 主程序入口
│   └── grpc/                 # gRPC服务入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 grpc/              # gRPC处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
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
├── 📁 scripts/                # 脚本文件
├── 📁 docs/                   # 文档
├── 📁 bin/                    # 编译输出
├── go.mod                     # Go模块文件
├── Dockerfile                 # Docker镜像文件
├── docker-compose.yml         # Docker编排文件
└── README.md                  # 服务说明
```

## 🚀 快速开始

### 环境要求
- **Go**: 1.23.0+
- **MySQL**: 8.0+
- **Redis**: 6.0+
- **Docker**: 20.0+ (可选)

### 1. 安装依赖
```bash
cd services/user-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  http_port: 8081
  grpc_port: 50051
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: user_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

jwt:
  secret: your-jwt-secret
  expire_hours: 24
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
make build
./bin/user-service

# Docker模式
docker-compose up -d
```

### 4. 健康检查
```bash
# HTTP服务
curl http://localhost:8081/health

# gRPC服务
grpc_health_probe -addr=localhost:50051
```

## 📚 API接口

### 用户管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/users/register` | 用户注册 |
| `GET` | `/api/v1/users/profile` | 获取用户资料 |
| `PUT` | `/api/v1/users/profile` | 更新用户资料 |
| `DELETE` | `/api/v1/users/:id` | 删除用户 |
| `GET` | `/api/v1/users/search` | 搜索用户 |

### 教师认证接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/teachers/auth` | 提交教师认证 |
| `GET` | `/api/v1/teachers/auth/:id` | 获取认证状态 |
| `PUT` | `/api/v1/teachers/auth/:id` | 更新认证信息 |
| `GET` | `/api/v1/teachers/stats` | 获取教师统计 |

### 用户关系接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/users/follow` | 关注用户 |
| `DELETE` | `/api/v1/users/follow` | 取消关注 |
| `GET` | `/api/v1/users/following` | 获取关注列表 |
| `GET` | `/api/v1/users/followers` | 获取粉丝列表 |

## 🗄️ 数据库设计

### 核心表结构
- **users**: 用户基本信息
- **teacher_profiles**: 教师详细资料
- **teacher_course_stats**: 教师课程统计
- **user_relations**: 用户关系表
- **user_blacklists**: 用户黑名单
- **verification_records**: 认证记录

### 数据模型特点
- **分表设计**: 按用户类型分表存储
- **索引优化**: 查询性能优化
- **软删除**: 数据安全删除
- **审计字段**: 创建时间、更新时间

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
# 启动测试环境
docker-compose -f test/docker-compose.yml up -d

# 运行集成测试
go test -tags=integration ./...
```

### 性能测试
```bash
# 使用wrk进行压力测试
wrk -t12 -c400 -d30s http://localhost:8081/api/v1/users/search
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **并发数**: 当前活跃连接数
- **数据库性能**: 查询时间、连接池状态
- **资源使用**: CPU、内存、磁盘IO

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t user-service .

# 运行容器
docker run -d \
  --name user-service \
  -p 8081:8081 \
  -p 50051:50051 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  user-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: user-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: user-service
  template:
    metadata:
      labels:
        app: user-service
    spec:
      containers:
      - name: user-service
        image: user-service:latest
        ports:
        - containerPort: 8081
          name: http
        - containerPort: 50051
          name: grpc
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | user_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `HTTP_PORT` | 8081 | HTTP服务端口 |
| `GRPC_PORT` | 50051 | gRPC服务端口 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **Auth Service**: 用户认证和权限验证
- **File Service**: 头像和文件上传
- **Trace Service**: 分布式追踪
- **Redis**: 用户缓存和会话

### 被依赖服务
- **Course Service**: 课程创建和管理
- **Order Service**: 订单用户信息
- **Message Service**: 消息发送
- **Payment Service**: 支付用户信息

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 用户资料、关系数据
- **本地缓存**: 配置信息和静态数据
- **缓存预热**: 服务启动时预加载热门用户

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **服务不可用**: 健康检查和自动重启
4. **数据不一致**: 缓存和数据库同步

### 降级策略
- **认证失败**: 返回401状态码
- **数据查询**: 降级到基础数据
- **服务异常**: 返回503状态码

## 📚 开发指南

### 添加新用户类型
1. 在用户表中添加类型字段
2. 创建对应的资料表
3. 更新业务逻辑和API接口
4. 添加相应的测试用例

### 扩展用户关系
1. 在关系表中添加关系类型
2. 更新关系管理逻辑
3. 添加相应的API接口
4. 更新文档和测试

## 📞 联系方式

- **服务负责人**: User Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 用户服务是系统的核心业务服务，请确保在生产环境中使用高可用的数据库和缓存配置。