# 网关服务 (Gateway Service)

## 📖 服务简介

网关服务是家教平台微服务系统的统一入口，负责API路由、负载均衡、认证授权、限流熔断、监控日志等核心功能。该服务作为系统的流量入口，确保所有请求的安全性和可靠性，并提供统一的API管理界面。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   客户端层       │    │   网关服务层     │    │   微服务层      │
│                 │    │                 │    │                 │
│  Web/Mobile    │◄──►│ Gateway Service │◄──►│  Auth Service   │
│  API Client    │    │                 │    │  User Service   │
│                 │    │  Route Mgmt     │    │  Course Service │
│                 │    │  Auth & Rate    │    │  Order Service  │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **路由管理**: 动态路由配置、服务发现
- **认证授权**: JWT验证、权限检查、角色控制
- **流量控制**: 限流、熔断、降级策略
- **监控日志**: 请求日志、性能监控、链路追踪

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **反向代理**: 自定义代理中间件
- **服务发现**: Consul/Etcd (计划中)
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0

### 中间件组件
- **认证中间件**: JWT验证、权限检查
- **限流中间件**: 基于Redis的分布式限流
- **熔断中间件**: 服务健康检查和熔断
- **日志中间件**: 请求日志记录和链路追踪

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **WebSocket**: 实时通信支持

## 🔧 核心功能

### 1. 路由管理
- **动态路由**: 支持运行时动态配置路由规则
- **服务发现**: 自动发现和注册微服务
- **负载均衡**: 多种负载均衡策略
- **路由缓存**: 路由规则缓存优化

### 2. 认证授权
- **JWT验证**: 统一的JWT令牌验证
- **权限检查**: 基于角色的访问控制
- **用户上下文**: 请求用户信息传递
- **会话管理**: 用户会话状态管理

### 3. 流量控制
- **限流控制**: 基于IP、用户、API的限流
- **熔断机制**: 服务熔断和降级
- **重试策略**: 智能重试和超时控制
- **降级策略**: 服务不可用时的降级处理

### 4. 监控日志
- **请求日志**: 完整的请求响应日志
- **性能监控**: 响应时间、吞吐量统计
- **链路追踪**: 分布式链路追踪
- **健康检查**: 服务健康状态监控

## 📁 项目结构

```
gateway-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 proxy/             # 代理服务
│   ├── 📁 router/            # 路由管理
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 config/            # 配置管理
│   └── 📁 utils/             # 工具函数
├── 📁 pkg/                    # 公共包
│   ├── 📁 auth/              # 认证相关
│   ├── 📁 rate_limit/        # 限流组件
│   ├── 📁 circuit_breaker/   # 熔断组件
│   └── 📁 logger/            # 日志工具
├── 📁 configs/                # 配置文件
│   └── config.yaml           # 服务配置
├── 📁 docs/                   # 文档
├── go.mod                     # Go模块文件
└── README.md                  # 服务说明
```

## 🚀 快速开始

### 环境要求
- **Go**: 1.23.0+
- **Redis**: 6.0+ (限流和缓存)

### 1. 安装依赖
```bash
cd services/gateway-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8096
  mode: debug

gateway:
  # 路由配置
  routes:
    - path: "/api/v1/auth/*"
      target: "http://auth-service:8082"
      auth: true
    - path: "/api/v1/users/*"
      target: "http://user-service:8081"
      auth: true
    - path: "/api/v1/courses/*"
      target: "http://course-service:8083"
      auth: false
    - path: "/api/v1/orders/*"
      target: "http://order-service:8084"
      auth: true
  
  # 限流配置
  rate_limit:
    enabled: true
    redis_host: localhost
    redis_port: 6379
    default_limit: 1000  # 每分钟请求数
    burst_limit: 200     # 突发请求数
  
  # 熔断配置
  circuit_breaker:
    enabled: true
    failure_threshold: 5
    recovery_timeout: 60s
    max_concurrent: 1000
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/gateway-service cmd/main.go
./bin/gateway-service
```

### 4. 健康检查
```bash
curl http://localhost:8096/health
```

## 📚 API接口

### 网关管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/gateway/health` | 网关健康检查 |
| `GET` | `/gateway/routes` | 获取路由配置 |
| `POST` | `/gateway/routes` | 添加路由规则 |
| `PUT` | `/gateway/routes/:id` | 更新路由规则 |
| `DELETE` | `/gateway/routes/:id` | 删除路由规则 |

### 监控接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/gateway/metrics` | 获取性能指标 |
| `GET` | `/gateway/stats` | 获取统计信息 |
| `GET` | `/gateway/services` | 获取服务状态 |

### 代理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `*` | `/api/v1/*` | 代理到对应微服务 |
| `*` | `/api/v2/*` | 代理到对应微服务 |

## 🔧 路由配置

### 路由规则格式
```yaml
routes:
  - path: "/api/v1/auth/*"           # 路径匹配
    target: "http://auth-service:8082"  # 目标服务
    auth: true                        # 是否需要认证
    rate_limit: 100                   # 限流配置
    timeout: 30s                      # 超时时间
    retry: 3                          # 重试次数
    circuit_breaker: true             # 是否启用熔断
```

### 路径匹配规则
- **精确匹配**: `/api/v1/users/profile`
- **前缀匹配**: `/api/v1/users/*`
- **正则匹配**: `/api/v1/users/[0-9]+`
- **参数匹配**: `/api/v1/users/:id`

## 🔒 安全特性

### 认证授权
- **JWT验证**: 统一的JWT令牌验证
- **权限检查**: 基于角色的访问控制
- **IP白名单**: 支持IP地址白名单
- **API密钥**: 支持API密钥认证

### 防护机制
- **限流保护**: 防止API滥用和攻击
- **熔断保护**: 防止服务雪崩
- **请求验证**: 请求参数和格式验证
- **CORS支持**: 跨域资源共享配置

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **链路追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **吞吐量**: 请求处理吞吐量
- **错误率**: 错误率和成功率统计
- **资源使用**: CPU、内存、网络使用情况

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t gateway-service .

# 运行容器
docker run -d \
  --name gateway-service \
  -p 8096:8096 \
  -e REDIS_HOST=redis \
  gateway-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gateway-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: gateway-service
  template:
    metadata:
      labels:
        app: gateway-service
    spec:
      containers:
      - name: gateway-service
        image: gateway-service:latest
        ports:
        - containerPort: 8096
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8096 | 服务端口 |
| `LOG_LEVEL` | info | 日志级别 |
| `ENV` | development | 运行环境 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **Redis**: 限流和缓存
- **Consul/Etcd**: 服务发现
- **所有微服务**: 路由目标

### 被依赖服务
- **所有客户端**: 统一API入口
- **监控系统**: 性能指标收集

## 📈 性能优化

### 缓存策略
- **路由缓存**: 路由规则缓存
- **服务状态缓存**: 服务健康状态缓存
- **限流缓存**: 限流计数器缓存

### 连接优化
- **连接池**: 后端服务连接池
- **长连接**: 保持与后端服务的长连接
- **连接复用**: HTTP/2连接复用

### 异步处理
- **异步日志**: 异步记录请求日志
- **异步监控**: 异步收集性能指标
- **批量处理**: 批量处理请求

## 🚨 故障处理

### 常见问题
1. **服务不可用**: 熔断和降级处理
2. **限流触发**: 返回429状态码
3. **认证失败**: 返回401状态码
4. **路由错误**: 返回404状态码

### 降级策略
- **服务熔断**: 自动熔断不可用服务
- **限流降级**: 超出限流时拒绝请求
- **超时处理**: 请求超时时返回错误

## 📚 开发指南

### 添加新中间件
1. 实现中间件接口
2. 注册到中间件链
3. 添加配置选项
4. 编写测试用例

### 扩展路由功能
1. 添加新的路由匹配规则
2. 实现自定义路由逻辑
3. 更新配置和文档
4. 添加相应的测试

## 📞 联系方式

- **服务负责人**: Gateway Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 网关服务是系统的流量入口，请确保在生产环境中使用高可用的配置，并实现完整的监控和告警机制。 