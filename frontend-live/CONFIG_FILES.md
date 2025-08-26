# 配置文件说明

本项目的配置文件体系已完整创建，包含以下配置文件：

## 环境变量配置

### 1. `.env` - 通用配置
```bash
# 通用配置 - 所有环境都会加载
VITE_APP_NAME=直播客户端
VITE_APP_DESCRIPTION=家教平台直播客户端应用

# 默认配置
VITE_DEFAULT_LANGUAGE=zh-CN
VITE_DEFAULT_THEME=light

# 功能开关
VITE_ENABLE_PWA=false
VITE_ENABLE_ANALYTICS=false
VITE_ENABLE_ERROR_TRACKING=false
```

### 2. `.env.development` - 开发环境配置
- **用途**: 开发环境专用配置
- **API 配置**:
  - 直播服务: `http://localhost:8098/api/v1`
  - 认证服务: `http://localhost:8080/api/v1`
  - 用户服务: `http://localhost:8080/api/v1`
- **特性**: 启用调试工具，关闭模拟API

### 3. `.env.production` - 生产环境配置
- **用途**: 生产环境专用配置
- **API 配置**: 使用相对路径，通过nginx代理
- **特性**: 关闭调试工具，启用错误追踪

## 应用配置

### 4. `src/config/app.ts` - 应用核心配置
**包含配置项**:
- **APP_CONFIG**: 应用基础信息、开发配置、主题配置
- **API_CONFIG**: API服务端点、重试配置
- **STREAM_CONFIG**: 流媒体服务、播放器配置、HLS配置
- **UPLOAD_CONFIG**: 文件上传限制、图片/视频配置
- **STORAGE_KEYS**: 本地存储键名管理
- **ROUTE_CONFIG**: 路由配置、权限路由
- **ERROR_CODES**: 错误码定义

### 5. `src/config/constants.ts` - 常量定义
**包含常量**:
- 直播间状态、用户角色
- 消息类型、直播分类
- 视频质量选项、播放器事件
- WebSocket事件、HTTP状态码
- 文件类型、主题语言配置
- 正则表达式、错误/成功消息

### 6. `src/config/index.ts` - 配置统一导出
- 统一导出所有配置模块
- 提供配置初始化函数
- 开发环境下打印配置信息

## 构建配置

### 7. `vite.config.js` - Vite构建配置
**主要配置**:
- **开发服务器**: 端口3001，支持HMR
- **代理配置**: 
  - `/api/live` → `localhost:8098`
  - `/api/auth` → `localhost:8080`
  - `/api/user` → `localhost:8080`
- **构建优化**: 代码分割、资源压缩
- **插件配置**: Vue、Element Plus自动导入

### 8. `tsconfig.json` - TypeScript配置
- 编译选项配置
- 路径别名设置

### 9. `env.d.ts` - 环境变量类型定义
- 为所有环境变量提供TypeScript类型支持
- 确保类型安全

## 部署配置

### 10. `Dockerfile` - Docker容器化配置
- 多阶段构建
- Nginx静态文件服务

### 11. `nginx.conf` - Nginx配置
- 静态文件服务
- API代理配置
- 安全头设置

### 12. `start.sh` - 开发启动脚本
- 环境检查
- 后端服务状态检查
- 多种启动模式支持

## API配置说明

### 微服务架构API分离
根据您的要求，API已配置为：

1. **用户服务 & 认证服务**: `localhost:8080/api/v1/`
   - 用户管理相关API
   - 认证登录相关API

2. **直播服务**: `localhost:8098/api/v1/`
   - 直播间管理
   - 流媒体相关API

### 开发环境 vs 生产环境
- **开发环境**: 直接调用指定端口的API
- **生产环境**: 通过nginx代理，使用相对路径

## 使用说明

### 启动开发环境
```bash
# 使用启动脚本（推荐）
./start.sh

# 或直接使用npm命令
npm run dev
```

### 构建生产版本
```bash
npm run build
```

### 其他脚本
```bash
npm run dev:debug    # 调试模式启动
npm run dev:fast     # 快速模式启动（强制重新构建）
npm run lint         # 代码检查
npm run format       # 代码格式化
npm run clean        # 清理缓存
```

## 配置修改指南

### 修改API地址
1. 开发环境: 修改 `.env.development`
2. 生产环境: 修改 `.env.production`

### 修改应用配置
1. 基础配置: 修改 `src/config/app.ts`
2. 常量配置: 修改 `src/config/constants.ts`

### 修改代理配置
修改 `vite.config.js` 中的 `server.proxy` 配置

## 注意事项

1. **环境变量命名**: 必须以 `VITE_` 开头才能在前端访问
2. **配置优先级**: `.env.development` > `.env` （开发环境）
3. **类型安全**: 所有环境变量都有TypeScript类型定义
4. **热更新**: 修改环境变量需要重启开发服务器
5. **生产部署**: 确保nginx配置正确代理API请求

## 配置验证

启动开发服务器后，可以在浏览器控制台看到配置信息输出，确认配置是否正确加载。