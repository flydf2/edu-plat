# API网关服务实施总结

## 项目概述

为家教平台微服务架构实施了统一的API网关层，解决了服务调试和管理的复杂性问题。网关作为所有客户端请求的统一入口，提供路由、认证、监控等核心功能。

## 实施背景

### 原有问题
1. **端口冲突**: 多个服务使用相同端口 (8080, 8081)
2. **调试复杂**: 需要记住多个服务的不同端口
3. **认证分散**: 每个服务独自处理JWT认证
4. **缺乏监控**: 无法统一监控所有服务状态
5. **CORS问题**: 前端需要配置多个服务地址

### 解决方案
创建API网关服务，统一处理所有外部请求，提供：
- 统一入口点 (http://localhost:8080)
- 智能路由到后端服务
- 集中认证和授权
- 服务健康监控
- 负载均衡和故障切换

## 架构设计

### 服务端口重新分配

| 服务名称 | 原端口 | 新端口 | 状态 |
|---------|-------|-------|------|
| gateway-service | - | **8080** | ✅ 新建 |
| auth-service | 8082 | **8082** | ✅ 保持 |
| user-service | 8080 | **8083** | ✅ 已修改 |
| course-service | 8081 | **8084** | ✅ 已修改 |
| order-service | 8080 | **8085** | ✅ 已修改 |
| payment-service | 8081 | **8086** | ✅ 已修改 |

### 网关路由规则

```
客户端请求 -> API网关(8080) -> 后端服务
┌─────────────────────────────────────────┐
│ http://localhost:8080/api/v1/auth/*     │ -> auth-service:8082
│ http://localhost:8080/api/v1/users/*    │ -> user-service:8083  
│ http://localhost:8080/api/v1/courses/*  │ -> course-service:8084
│ http://localhost:8080/api/v1/orders/*   │ -> order-service:8085
│ http://localhost:8080/api/v1/payments/* │ -> payment-service:8086
└─────────────────────────────────────────┘
```

## 技术实现

### 核心组件

1. **配置管理** (`internal/config/`)
   - 支持YAML配置文件
   - 服务发现配置
   - 热重载能力

2. **代理引擎** (`internal/proxy/`)
   - HTTP反向代理
   - 智能路由匹配
   - 健康检查机制
   - 故障切换逻辑

3. **认证中间件** (`internal/middleware/auth.go`)
   - JWT Token验证
   - 用户信息提取
   - 路径白名单支持

4. **CORS中间件** (`internal/middleware/cors.go`)
   - 跨域请求处理
   - 安全头设置
   - 预检请求支持

### 关键特性

1. **健康监控**
   ```go
   // 每30秒检查一次服务健康状态
   // GET /health - 网关自身状态
   // GET /status - 所有后端服务状态
   ```

2. **智能路由**
   ```go
   // 基于URL前缀匹配后端服务
   // 自动移除路径前缀
   // 支持多种负载均衡算法
   ```

3. **认证集成**
   ```go
   // 统一JWT验证
   // 自动用户信息传递
   // 灵活的免认证路径配置
   ```

## 配置说明

### 网关配置 (`services/gateway-service/configs/config.yaml`)

```yaml
server:
  port: 8080                    # 网关端口
  mode: debug                   # 运行模式

upstream:
  services:                     # 后端服务配置
    auth-service:
      url: http://localhost:8082
      prefix: /api/v1/auth
      health_check: /api/v1/auth/health
      timeout: 30s
      retry_count: 3

jwt:
  secret: your-secret-key       # JWT密钥
  skip_paths:                   # 免认证路径
    - /api/v1/auth/login
    - /api/v1/auth/register
    - /health

rate_limit:                     # 限流配置
  enabled: true
  requests_per_minute: 1000
  burst: 100

cors:                          # CORS配置
  enabled: true
  allow_origins:
    - "http://localhost:3000"
    - "http://localhost:8080"
```

### 服务端口配置更新

各服务配置文件已更新端口设置：

1. **user-service**: `http_port: 8080` → `8083`
2. **course-service**: `http_port: 8081` → `8084`  
3. **order-service**: `http_port: 8080` → `8085`
4. **payment-service**: `http_port: 8081` → `8086`
5. **auth-service**: `grpc_port: 9091` → `9092` (避免冲突)

## 运维工具

### 统一启动脚本 (`scripts/start-all-services.sh`)

```bash
# 启动所有服务
./scripts/start-all-services.sh

# 查看服务状态  
./scripts/start-all-services.sh status

# 停止所有服务
./scripts/start-all-services.sh stop

# 重启所有服务
./scripts/start-all-services.sh restart

# 查看日志
./scripts/start-all-services.sh logs [service_name]
```

### 功能特性

1. **智能端口检测**: 启动前检查端口占用
2. **健康状态监控**: 实时检查服务可用性
3. **优雅关闭**: 捕获信号，安全停止服务
4. **日志管理**: 统一日志收集和查看
5. **PID管理**: 进程跟踪和管理

## 使用指南

### 1. 开发环境启动

```bash
# 1. 启动所有服务
cd /path/to/service-edt-plat
./scripts/start-all-services.sh

# 2. 验证网关状态
curl http://localhost:8080/health

# 3. 查看所有服务状态
curl http://localhost:8080/status
```

### 2. API调用示例

```bash
# 用户注册 (免认证)
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username": "test", "password": "123456", "user_type": "student"}'

# 用户登录 (免认证)
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "test", "password": "123456"}'

# 获取用户信息 (需要认证)
curl -H "Authorization: Bearer <token>" \
     http://localhost:8080/api/v1/users/profile

# 获取课程列表 (需要认证)
curl -H "Authorization: Bearer <token>" \
     "http://localhost:8080/api/v1/courses?page=1&size=10"
```

### 3. 前端接入

```javascript
// 统一API基础地址
const API_BASE_URL = 'http://localhost:8080';

// 所有API调用都通过网关
const api = {
  auth: {
    login: (data) => fetch(`${API_BASE_URL}/api/v1/auth/login`, {...}),
    register: (data) => fetch(`${API_BASE_URL}/api/v1/auth/register`, {...})
  },
  users: {
    getProfile: () => fetch(`${API_BASE_URL}/api/v1/users/profile`, {...}),
    updateProfile: (data) => fetch(`${API_BASE_URL}/api/v1/users/profile`, {...})
  },
  courses: {
    list: (params) => fetch(`${API_BASE_URL}/api/v1/courses?${params}`, {...}),
    create: (data) => fetch(`${API_BASE_URL}/api/v1/courses`, {...})
  }
};
```

## 监控和调试

### 服务监控端点

- **网关健康**: `GET /health`
- **服务状态**: `GET /status`  
- **性能指标**: `GET /metrics` (可选)

### 日志管理

```bash
# 实时查看网关日志
tail -f logs/gateway-service.log

# 查看特定服务日志
tail -f logs/auth-service.log
tail -f logs/user-service.log

# 查看所有服务日志
tail -f logs/*.log
```

### 故障排除

1. **端口冲突**
   ```bash
   # 检查端口占用
   lsof -i :8080
   
   # 停止冲突进程
   ./scripts/start-all-services.sh stop
   ```

2. **服务无响应**
   ```bash
   # 检查服务状态
   ./scripts/start-all-services.sh status
   
   # 重启问题服务
   ./scripts/start-all-services.sh restart
   ```

3. **认证问题**
   - 确认JWT密钥在所有服务中一致
   - 检查token格式和过期时间
   - 验证免认证路径配置

## 性能考虑

### 当前配置
- **并发连接**: 支持高并发HTTP连接
- **超时设置**: 30秒请求超时
- **重试机制**: 最多3次重试
- **健康检查**: 30秒间隔

### 优化建议
1. **连接池**: 配置合适的连接池大小
2. **缓存**: 对认证结果进行适当缓存
3. **限流**: 根据实际负载调整限流参数
4. **监控**: 添加性能指标收集

## 安全措施

1. **JWT认证**: 所有API (除白名单) 都需要有效token
2. **CORS配置**: 严格限制允许的来源域名
3. **请求限流**: 防止恶意攻击和过载
4. **超时保护**: 防止长时间阻塞请求
5. **健康检查**: 及时发现和隔离故障服务

## 后续优化计划

### 短期目标
- [ ] 添加性能指标收集 (Prometheus)
- [ ] 实现分布式限流 (Redis)
- [ ] 增加请求链路追踪 (Jaeger)

### 中期目标  
- [ ] 服务注册发现 (Consul/Etcd)
- [ ] 熔断器模式实现
- [ ] API版本管理
- [ ] 动态配置热更新

### 长期目标
- [ ] 服务网格集成 (Istio)
- [ ] 多数据中心支持
- [ ] 高可用部署方案

## 总结

API网关的实施显著简化了微服务的开发、调试和运维流程：

### ✅ 已解决的问题
1. **统一入口**: 所有API调用通过单一地址 (localhost:8080)
2. **端口冲突**: 重新分配端口，避免冲突
3. **认证集中**: 统一JWT处理，减少重复代码
4. **监控完善**: 实时监控所有服务健康状态
5. **运维简化**: 一键启动/停止所有服务

### 🎯 带来的价值
1. **开发效率**: 减少环境配置复杂度
2. **调试便捷**: 统一接口，简化测试流程  
3. **运维友好**: 集中监控和管理
4. **扩展性强**: 易于添加新服务和功能
5. **生产就绪**: 完整的监控、日志、安全机制

该网关服务为家教平台的微服务架构奠定了坚实的基础，为后续的功能扩展和性能优化提供了良好的平台支撑。

---

**实施时间**: 2024年12月
**技术栈**: Go + Gin + JWT + Redis
**文档版本**: 1.0.0 