# API网关服务 - 快速开始指南

## 🎉 成功完成！

API网关服务已成功实施并通过所有测试！现在您可以通过统一的入口地址调试和使用所有微服务。

## ✅ 已解决的问题

### 1. 端口冲突问题 ✅
- **原问题**: 多个服务使用相同端口 (8080, 8081)
- **解决方案**: 重新分配端口，避免冲突

| 服务名称 | 原端口 | 新端口 | 状态 |
|---------|-------|-------|------|
| gateway-service | - | **8080** | ✅ 新建 |
| auth-service | 8082 | **8082** | ✅ 保持 |
| user-service | 8080 | **8083** | ✅ 已修改 |
| course-service | 8081 | **8084** | ✅ 已修改 |
| order-service | 8080 | **8085** | ✅ 已修改 |
| payment-service | 8081 | **8086** | ✅ 已修改 |

### 2. 统一入口访问 ✅
- **原问题**: 需要记住多个服务的不同端口
- **解决方案**: 统一通过 `http://localhost:8080` 访问所有API

### 3. 认证和跨域 ✅
- **原问题**: 每个服务独自处理JWT认证和CORS
- **解决方案**: 网关层统一处理认证和跨域请求

### 4. 服务监控 ✅
- **原问题**: 无法统一监控所有服务状态
- **解决方案**: 网关提供健康检查和状态监控端点

## 🚀 立即开始使用

### 1. 启动网关服务

```bash
# 方式一：单独启动网关（用于测试）
cd services/gateway-service
go run cmd/main.go

# 方式二：使用统一启动脚本（推荐）
./scripts/start-all-services.sh
```

### 2. 验证服务状态

```bash
# 检查网关健康状态
curl http://localhost:8080/health

# 查看所有后端服务状态
curl http://localhost:8080/status

# 查看服务进程状态
./scripts/start-all-services.sh status
```

### 3. API调用示例

现在所有API调用都通过网关进行：

```bash
# 用户注册（免认证）
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "user_type": "student"
  }'

# 用户登录（免认证）
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'

# 获取用户信息（需要认证）
curl -H "Authorization: Bearer <your-token>" \
     http://localhost:8080/api/v1/users/profile

# 获取课程列表（需要认证）
curl -H "Authorization: Bearer <your-token>" \
     "http://localhost:8080/api/v1/courses?page=1&size=10"
```

### 4. 前端接入

```javascript
// 统一API基础地址
const API_BASE_URL = 'http://localhost:8080';

// 所有API调用都通过网关
const authAPI = {
  login: (credentials) => 
    fetch(`${API_BASE_URL}/api/v1/auth/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(credentials)
    }),
  
  register: (userData) =>
    fetch(`${API_BASE_URL}/api/v1/auth/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(userData)
    })
};

const userAPI = {
  getProfile: (token) =>
    fetch(`${API_BASE_URL}/api/v1/users/profile`, {
      headers: { 'Authorization': `Bearer ${token}` }
    }),
  
  updateProfile: (token, data) =>
    fetch(`${API_BASE_URL}/api/v1/users/profile`, {
      method: 'PUT',
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(data)
    })
};
```

## 🔧 网关功能特性

### ✅ 智能路由
- 基于URL前缀自动路由到对应服务
- 支持所有HTTP方法（GET, POST, PUT, DELETE等）
- 自动移除路径前缀传递给后端服务

### ✅ 认证授权
- 统一JWT Token验证
- 灵活的免认证路径配置
- 自动用户信息提取和传递

### ✅ 健康监控
- 实时监控所有后端服务健康状态
- 自动故障检测和隔离
- 提供服务状态查询接口

### ✅ 跨域支持
- 统一CORS配置
- 支持多域名白名单
- 自动处理OPTIONS预检请求

### ✅ 性能优化
- 请求超时控制
- 连接池管理
- 错误重试机制

## 📊 监控端点

| 端点 | 说明 | 认证 |
|------|------|------|
| `GET /health` | 网关健康状态 | 免认证 |
| `GET /status` | 所有服务状态 | 免认证 |
| `GET /metrics` | 性能指标 | 免认证 |

## 🛠️ 运维命令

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

## 🔍 故障排除

### 端口被占用
```bash
# 检查端口占用
lsof -i :8080

# 清理占用进程
./scripts/start-all-services.sh stop
```

### 服务无响应
```bash
# 检查服务状态
./scripts/start-all-services.sh status

# 重启问题服务
./scripts/start-all-services.sh restart
```

### JWT认证失败
- 确认所有服务使用相同的JWT密钥
- 检查token格式：`Authorization: Bearer <token>`
- 验证token是否过期

## 📚 相关文档

- **网关服务详细文档**: `services/gateway-service/README.md`
- **实施总结**: `docs/gateway-service-implementation.md`
- **API设计规范**: `docs/global_api-design.md`
- **微服务架构**: `docs/global_microservices-architecture.md`

## 🎯 下一步建议

### 开发环境
1. 启动网关服务
2. 根据需要启动对应的后端服务
3. 使用网关地址进行API调试

### 生产环境准备
1. 配置HTTPS证书
2. 设置生产环境的JWT密钥
3. 调整超时和限流参数
4. 配置监控和日志收集

---

**🎉 恭喜！您的家教平台微服务架构现在已经具备了企业级的API网关层，大大简化了开发和调试流程！** 