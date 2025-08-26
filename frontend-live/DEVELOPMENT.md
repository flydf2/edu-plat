# Live Service + Frontend Live 开发环境配置说明

## 项目结构

本项目包含两个部分：
- **live-service**: Go语言后端直播服务 (端口: 8098)
- **frontend-live**: Vue3 + TypeScript 前端直播客户端

## 已完成的工作

### 1. 后端API分析
已分析了live-service的完整API结构：

#### 直播间API (`/api/live/rooms`)
- `GET /api/live/rooms` - 获取直播间列表
- `GET /api/live/rooms/:roomId` - 获取直播间详情  
- `POST /api/live/rooms` - 创建直播间 (需认证)
- `PUT /api/live/rooms/:roomId` - 更新直播间 (需认证)
- `DELETE /api/live/rooms/:roomId` - 删除直播间 (需认证)
- `POST /api/live/rooms/:roomId/start` - 开始直播 (需认证)
- `POST /api/live/rooms/:roomId/stop` - 结束直播 (需认证)
- `POST /api/live/rooms/:roomId/pause` - 暂停直播 (需认证)
- `GET /api/live/rooms/my` - 获取我的直播间 (需认证)

#### 观众API (`/api/live/rooms/:roomId/viewers`)
- `GET /api/live/rooms/:roomId/viewers` - 获取观众列表
- `GET /api/live/rooms/:roomId/viewers/count` - 获取观看人数
- `POST /api/live/rooms/:roomId/viewers/join` - 加入直播间 (需认证)
- `POST /api/live/rooms/:roomId/viewers/leave` - 离开直播间 (需认证)
- `POST /api/live/rooms/:roomId/viewers/heartbeat` - 心跳保活 (需认证)

#### 聊天API (`/api/live/rooms/:roomId/chats`)
- `GET /api/live/rooms/:roomId/chats` - 获取聊天记录
- `GET /api/live/rooms/:roomId/chats/recent` - 获取最近消息
- `POST /api/live/rooms/:roomId/chats/message` - 发送消息 (需认证)
- `POST /api/live/rooms/:roomId/chats/gift` - 发送礼物 (需认证)
- `DELETE /api/live/rooms/:roomId/chats/:messageId` - 删除消息 (需认证)

### 2. 前端API层重构
- ✅ 更新了 `src/api/live.ts`，完整实现所有后端API接口
- ✅ 添加了正确的TypeScript类型定义
- ✅ 实现了三个API模块：`liveAPI`, `viewerAPI`, `chatAPI`
- ✅ 保持了向后兼容性

### 3. 前端Store层更新
- ✅ 更新了 `src/store/modules/live.ts`
- ✅ 添加了创建、更新、删除直播间的方法
- ✅ 添加了开始、暂停、结束直播的方法
- ✅ 修正了API响应数据格式的处理

### 4. 请求配置优化
- ✅ 更新了 `src/utils/request.ts`
- ✅ 开发环境指向 `http://localhost:8098`
- ✅ 生产环境使用相对路径 `/api`

### 5. 组件更新
- ✅ 更新了相关Vue组件以使用新的API结构
- ✅ 创建了API测试页面 `src/views/live/ApiTest.vue`

## 启动步骤

### 1. 启动后端服务 (live-service)
```bash
cd /System/Volumes/Data/webcode/service-edt-plat/services/live-service
go run cmd/http/main.go
```
后端将运行在: http://localhost:8098

### 2. 启动前端服务 (frontend-live)
```bash
cd /System/Volumes/Data/webcode/service-edt-plat/frontend-live
npm install  # 如果是第一次启动
npm run dev
```
前端将运行在: http://localhost:5173 (或其他端口)

### 3. 测试API连接
访问前端应用后，可以通过以下方式测试API：
- 访问 `/live/api-test` 页面进行API测试
- 查看浏览器控制台的网络请求
- 使用正常的直播功能

## API数据格式

### 后端响应格式
```typescript
// 成功响应
{
  "code": 200,
  "message": "success", 
  "data": { ... }
}

// 分页响应
{
  "code": 200,
  "message": "success",
  "data": {
    "rooms": [...],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 100
    }
  }
}
```

### 认证
- 后端使用JWT认证
- 前端需要在请求头中携带 `Authorization: Bearer <token>`
- 认证中间件自动处理token添加

## 注意事项

1. **CORS配置**: 后端已配置允许前端跨域访问
2. **数据库**: 确保MySQL数据库正常运行且配置正确
3. **Redis**: 部分功能可能需要Redis支持
4. **端口冲突**: 确保8098端口未被占用

## 下一步

1. 测试所有API接口的连通性
2. 完善错误处理和用户体验
3. 实现WebSocket实时功能（聊天、观众状态等）
4. 添加流媒体播放功能
5. 完善权限控制和安全性

## 故障排除

如果遇到连接问题：
1. 检查后端服务是否正常启动
2. 检查端口是否被占用
3. 查看浏览器控制台的错误信息
4. 检查网络请求的状态码和响应内容