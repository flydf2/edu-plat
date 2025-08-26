# API 域名配置说明

## 更新内容

已将前端API接口配置为指向不同的微服务域名：

### 1. 用户服务 API (user.ts)
- **域名**: `localhost:8080/api/v1/`
- **服务**: 用户服务 (user-service)
- **功能**: 用户个人信息、头像上传、密码修改等

### 2. 认证服务 API (auth.ts)
- **域名**: `localhost:8080/api/v1/`
- **服务**: 认证服务 (auth-service)
- **功能**: 用户登录、注册、验证码、Token管理等

### 3. 直播服务 API (live.ts)  
- **域名**: `localhost:8098/api/v1/`
- **服务**: 直播服务 (live-service)
- **功能**: 直播间管理、观众管理、聊天功能等

## 技术实现

### 独立的 Axios 实例
为了支持不同的服务域名，每个API文件现在都使用独立的axios实例：

#### 用户服务 (user.ts)
```typescript
const userRequest = axios.create({
  baseURL: import.meta.env.DEV ? 'http://localhost:8080/api/v1' : '/api/v1',
  timeout: 10000,
  // ...其他配置
})
```

#### 认证服务 (auth.ts)
```typescript
const authRequest = axios.create({
  baseURL: import.meta.env.DEV ? 'http://localhost:8080/api/v1' : '/api/v1',
  timeout: 10000,
  // ...其他配置
})
```

#### 直播服务 (live.ts)
```typescript
const liveRequest = axios.create({
  baseURL: import.meta.env.DEV ? 'http://localhost:8098/api/v1' : '/api/v1',
  timeout: 10000,
  // ...其他配置
})
```

### 统一的认证和错误处理
每个axios实例都配置了：
- JWT token 自动添加
- 401错误统一处理
- 用户友好的错误提示
- 自动登出机制

## API 路径更新

### 用户服务 API
```typescript
// 原路径: /user/profile  
// 新路径: /user/profile (使用userRequest实例)
userAPI.getUserProfile() // -> GET http://localhost:8080/api/v1/user/profile
```

### 认证服务 API
```typescript
// 原路径: /auth/login
// 新路径: /auth/login (使用authRequest实例)
authAPI.login(data) // -> POST http://localhost:8080/api/v1/auth/login
```

### 直播服务 API
```typescript
// 原路径: /api/live/rooms
// 新路径: /live/rooms (使用liveRequest实例)
liveAPI.getLiveRooms() // -> GET http://localhost:8098/api/v1/live/rooms
```

## 开发环境 vs 生产环境

### 开发环境
- 用户服务: `http://localhost:8080/api/v1/`
- 认证服务: `http://localhost:8080/api/v1/`
- 直播服务: `http://localhost:8098/api/v1/`

### 生产环境
- 用户服务: `/api/v1/` (需要配置反向代理)
- 认证服务: `/api/v1/` (需要配置反向代理)
- 直播服务: `/api/v1/` (需要配置反向代理)

## 测试功能

API测试页面 (`/live/api-test`) 已更新：
- 同时测试两个服务的连接性
- 提供详细的连接状态报告
- 支持独立测试各个API功能

## 配置验证

启动前端后，访问 `/live/api-test` 页面：
1. 点击"测试后端连接"验证服务连通性
2. 测试各个API功能模块
3. 查看详细的错误诊断信息

## 注意事项

1. **端口依赖**: 确保对应的后端服务在正确端口运行
   - 用户服务: localhost:8080
   - 直播服务: localhost:8098

2. **CORS配置**: 后端服务需要正确配置CORS以允许前端跨域访问

3. **认证令牌**: JWT token会自动添加到所有需要认证的请求中

4. **错误处理**: 统一的错误处理机制，用户体验一致

## 后续优化

1. 可以考虑实现API网关统一入口
2. 添加服务发现和负载均衡
3. 实现请求重试和熔断机制
4. 添加请求缓存策略