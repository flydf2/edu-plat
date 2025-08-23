# 认证服务 (Auth Service)

## 📖 服务简介

认证服务是家教平台微服务系统的核心安全组件，负责用户身份验证、授权管理和会话控制。该服务采用JWT（JSON Web Token）技术，提供安全可靠的身份认证解决方案。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   认证服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│  Auth Service   │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  JWT + Captcha  │    │  User Tokens    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **认证中间件**: JWT验证、权限检查
- **用户会话管理**: Token生成、刷新、失效
- **安全防护**: 验证码、密码加密、防暴力破解
- **权限控制**: 角色基础访问控制(RBAC)

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **认证**: JWT v5.3.0 + 自定义中间件
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0 + SQLMock
- **验证码**: Captcha v1.1.0

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 用户认证
- **登录验证**: 用户名/密码 + 验证码
- **JWT生成**: 访问令牌和刷新令牌
- **会话管理**: Token有效期控制
- **安全退出**: Token失效和清理

### 2. 权限管理
- **角色定义**: 学生、教师、管理员
- **权限检查**: API访问权限验证
- **中间件**: 认证和授权中间件
- **动态权限**: 基于角色的动态权限控制

### 3. 安全防护
- **密码加密**: bcrypt哈希加密
- **验证码**: 图形验证码防机器人
- **限流控制**: API访问频率限制
- **日志审计**: 登录行为记录

### 4. 会话管理
- **Token存储**: Redis缓存管理
- **自动刷新**: 访问令牌自动续期
- **并发控制**: 单用户多设备登录
- **黑名单**: 失效Token管理

## 📁 项目结构

```
auth-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   └── 📁 utils/             # 工具函数
├── 📁 pkg/                    # 公共包
│   ├── 📁 auth/              # 认证相关
│   ├── 📁 config/            # 配置管理
│   └── 📁 database/          # 数据库连接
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
cd services/auth-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8082
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: auth_service
    charset: utf8mb4

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0

jwt:
  secret: your-jwt-secret
  expire_hours: 24
  refresh_expire_hours: 168
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/auth-service cmd/main.go
./bin/auth-service
```

### 4. 健康检查
```bash
curl http://localhost:8082/health
```

## 📚 API接口

### 认证接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/auth/login` | 用户登录 |
| `POST` | `/api/v1/auth/logout` | 用户退出 |
| `POST` | `/api/v1/auth/refresh` | 刷新Token |
| `POST` | `/api/v1/auth/verify` | 验证Token |
| `GET` | `/api/v1/auth/captcha` | 获取验证码 |

### 权限接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/auth/permissions` | 获取用户权限 |
| `POST` | `/api/v1/auth/check` | 检查访问权限 |
| `GET` | `/api/v1/auth/roles` | 获取角色列表 |

## 🔒 安全特性

### JWT安全
- **密钥管理**: 环境变量配置密钥
- **Token过期**: 短期访问令牌 + 长期刷新令牌
- **签名验证**: HMAC-SHA256签名算法
- **Payload加密**: 敏感信息不存储在Token中

### 防护机制
- **密码策略**: 强密码要求
- **登录限制**: 失败次数限制
- **IP白名单**: 管理员访问控制
- **审计日志**: 完整操作记录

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

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **错误率**: 认证失败率监控
- **并发数**: 当前活跃会话数
- **资源使用**: CPU、内存、数据库连接

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t auth-service .

# 运行容器
docker run -d \
  --name auth-service \
  -p 8082:8082 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  auth-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: auth-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: auth-service
  template:
    metadata:
      labels:
        app: auth-service
    spec:
      containers:
      - name: auth-service
        image: auth-service:latest
        ports:
        - containerPort: 8082
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | auth_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `JWT_SECRET` | | JWT签名密钥 |
| `SERVER_PORT` | 8082 | 服务端口 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息查询
- **Trace Service**: 分布式追踪
- **Redis**: 会话缓存
- **MySQL**: 用户数据存储

### 被依赖服务
- **Gateway Service**: API网关认证
- **所有业务服务**: 权限验证

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 用户会话和权限信息
- **本地缓存**: 配置信息和静态数据
- **缓存预热**: 服务启动时预加载

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离

## 🚨 故障处理

### 常见问题
1. **JWT过期**: 自动刷新机制
2. **数据库连接**: 连接池重试
3. **Redis故障**: 降级到数据库
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **认证失败**: 返回401状态码
- **权限检查**: 默认拒绝访问
- **服务异常**: 返回503状态码

## 📚 开发指南

### 添加新权限
1. 在权限表中添加权限记录
2. 更新权限检查逻辑
3. 添加相应的API接口
4. 更新文档和测试

### 自定义中间件
1. 实现中间件接口
2. 注册到路由中间件链
3. 添加配置选项
4. 编写测试用例

## 📞 联系方式

- **服务负责人**: Auth Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 认证服务是系统的安全核心，请确保在生产环境中使用强密钥和安全的配置。