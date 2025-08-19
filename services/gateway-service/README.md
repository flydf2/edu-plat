# API网关服务 (Gateway Service)

## 概述

API网关服务是家教平台微服务架构的统一入口，负责路由、认证、限流、负载均衡等功能。所有客户端请求都通过网关转发到相应的后端服务。

## 功能特性

### 🔀 API路由
- 统一API入口点 (http://localhost:8080)
- 基于路径前缀的智能路由
- 自动服务发现和负载均衡

### 🔐 认证授权
- JWT Token验证
- 自动用户信息提取
- 灵活的路径白名单配置

### 🚦 流量控制
- 请求限流保护
- 超时控制
- 重试机制

### 🏥 健康监控
- 服务健康检查
- 实时状态监控
- 故障自动切换

### 🌐 跨域支持
- CORS配置
- 多域名支持
- 安全头设置

## 服务端口分配

| 服务名称 | 端口 | 说明 |
|---------|------|------|
| gateway-service | 8080 | API网关 (客户端入口) |
| auth-service | 8082 | 认证服务 |
| user-service | 8083 | 用户服务 |
| course-service | 8084 | 课程服务 |
| order-service | 8085 | 订单服务 |
| payment-service | 8086 | 支付服务 |

## API路由规则

| 路径前缀 | 目标服务 | 示例 |
|---------|---------|------|
| `/api/v1/auth/*` | auth-service:8082 | 用户登录、注册 |
| `/api/v1/users/*` | user-service:8083 | 用户管理 |
| `/api/v1/courses/*` | course-service:8084 | 课程管理 |
| `/api/v1/orders/*` | order-service:8085 | 订单管理 |
| `/api/v1/payments/*` | payment-service:8086 | 支付处理 |

## 快速开始

### 1. 环境要求
- Go 1.21+
- Redis 6.0+
- 各后端服务已启动

### 2. 启动网关服务

#### 方式一：使用统一启动脚本（推荐）
```bash
# 启动所有服务（包括网关）
./scripts/start-all-services.sh

# 查看服务状态
./scripts/start-all-services.sh status

# 停止所有服务
./scripts/start-all-services.sh stop
```

#### 方式二：单独启动网关
```bash
cd services/gateway-service

# 安装依赖
go mod tidy

# 启动服务
go run cmd/main.go
```

### 3. 验证服务

```bash
# 检查网关健康状态
curl http://localhost:8080/health

# 查看所有服务状态
curl http://localhost:8080/status

# 测试API路由（需要先登录获取token）
curl -H "Authorization: Bearer <your-token>" \
     http://localhost:8080/api/v1/users/profile
```

## 配置说明

### 主配置文件：`configs/config.yaml`

```yaml
server:
  port: 8080              # 网关端口
  mode: debug             # 运行模式 (debug/release)

upstream:
  services:
    auth-service:
      url: http://localhost:8082
      prefix: /api/v1/auth
      health_check: /api/v1/auth/health
      timeout: 30s
      retry_count: 3
    # ... 其他服务配置

jwt:
  secret: your-secret-key
  expires_in: 24h
  skip_paths:             # 免认证路径
    - /api/v1/auth/health
    - /api/v1/auth/validate
    - /api/v1/auth/captcha
    - /api/v1/auth/verify-captcha
    - /api/v1/auth/login
    - /api/v1/auth/register
    - /health
    - /metrics

rate_limit:
  enabled: true
  requests_per_minute: 1000
  burst: 100

cors:
  enabled: true
  allow_origins:
    - "http://localhost:3000"
    - "http://localhost:8080"
```

## API使用示例

### 1. 用户注册
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com", 
    "password": "password123",
    "user_type": "student"
  }'
```

### 2. 用户登录
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

### 3. 获取用户信息（需要认证）
```bash
curl -H "Authorization: Bearer <your-token>" \
     http://localhost:8080/api/v1/users/profile
```

### 4. 获取课程列表
```bash
curl -H "Authorization: Bearer <your-token>" \
     "http://localhost:8080/api/v1/courses?page=1&size=10"
```

## 监控和日志

### 健康检查端点
- `GET /health` - 网关健康状态
- `GET /status` - 所有服务状态
- `GET /metrics` - 性能指标 (如启用)

### 日志查看
```bash
# 查看网关日志
tail -f logs/gateway-service.log

# 查看所有服务日志
./scripts/start-all-services.sh logs

# 查看特定服务日志
./scripts/start-all-services.sh logs auth-service
```

## 故障排除

### 常见问题

1. **端口被占用**
   ```bash
   # 检查端口占用
   lsof -i :8080
   
   # 终止占用进程
   kill -9 <PID>
   ```

2. **服务无法访问**
   ```bash
   # 检查后端服务状态
   curl http://localhost:8082/health  # auth-service
   curl http://localhost:8083/health  # user-service
   ```

3. **JWT认证失败**
   - 检查token是否过期
   - 确认JWT密钥配置一致
   - 验证Authorization头格式

4. **CORS错误**
   - 检查origin是否在允许列表中
   - 确认OPTIONS请求正常处理

### 调试模式

启用调试日志：
```yaml
log:
  level: debug
```

## 性能优化

### 连接池配置
```yaml
redis:
  pool_size: 20

health_check:
  interval: 30s
  timeout: 10s
```

### 限流调优
```yaml
rate_limit:
  requests_per_minute: 2000  # 根据实际负载调整
  burst: 200
```

## 安全考虑

1. **JWT密钥管理**
   - 使用强随机密钥
   - 定期轮换密钥
   - 不要在代码中硬编码

2. **HTTPS支持**
   - 生产环境启用TLS
   - 使用有效的SSL证书

3. **访问控制**
   - 限制允许的Origin
   - 设置合理的超时时间
   - 启用请求限流

## 扩展功能

- [ ] 服务注册发现 (Consul/Etcd)
- [ ] 分布式限流 (Redis)
- [ ] 请求链路追踪 (Jaeger)
- [ ] 性能指标收集 (Prometheus)
- [ ] 熔断器模式
- [ ] API版本管理

---

更多信息请参考项目文档：`docs/global_microservices-architecture.md` 