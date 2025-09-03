# WebSocket推流功能开发指南

## 概述

本文档介绍了如何使用WebSocket在浏览器中进行实时音视频推流，以及后端Go服务如何处理这些推流请求。

## 架构设计

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用      │    │   后端API服务   │    │  流媒体服务器   │
│                 │    │                 │    │                 │
│ ┌─────────────┐ │    │ ┌─────────────┐ │    │ ┌─────────────┐ │
│ │ WebSocket   │ │───▶│ │WebSocket    │ │───▶│ │ RTMP服务器  │ │
│ │ 推流器      │ │    │ │ 处理器      │ │    │ └─────────────┘ │
│ └─────────────┘ │    │ └─────────────┘ │    │ ┌─────────────┐ │
│ ┌─────────────┐ │    │ ┌─────────────┐ │    │ │ HLS分发器   │ │
│ │ 设备管理器  │ │───▶│ │设备控制服务 │ │    │ └─────────────┘ │
│ └─────────────┘ │    │ └─────────────┘ │    └─────────────────┘
│ ┌─────────────┐ │    │ ┌─────────────┐ │
│ │ 状态监控器  │ │◀───│ │状态管理服务 │ │
│ └─────────────┘ │    │ └─────────────┘ │
└─────────────────┘    └─────────────────┘
```

## 后端实现

### WebSocket路由

后端提供了两个WebSocket端点：

1. **推流端点**: `/api/v1/live/ws/publish/{streamKey}`
2. **观看端点**: `/api/v1/live/ws/watch/{roomId}`

### 消息协议

WebSocket连接使用JSON格式的消息进行通信：

```json
{
  "type": "消息类型",
  "payload": "消息内容"
}
```

支持的消息类型：

- `init`: 初始化连接
- `start`: 开始推流
- `stop`: 停止推流
- `pause`: 暂停推流
- `resume`: 恢复推流
- `connected`: 连接已建立
- `stream-ready`: 推流准备就绪
- `stream-started`: 推流已开始
- `stream-stopped`: 推流已停止
- `stream-paused`: 推流已暂停
- `stream-resumed`: 推流已恢复
- `error`: 错误信息

## 前端实现

前端使用[RTMPStreamer](file:///System/Volumes/Data/webcode/service-edt-plat/frontend-live/src/utils/rtmpStreamer.ts#L0-L390)类来处理WebSocket推流：

```typescript
import { RTMPStreamer } from '@/utils/rtmpStreamer'

// 创建推流器实例
const streamer = new RTMPStreamer(
  roomId,
  pushUrl,
  streamKey,
  (isStreaming) => {
    // 流状态变化回调
    console.log('推流状态:', isStreaming)
  }
)

// 启用WebSocket推流
streamer.setUseWebSocket(true)

// 开始推流
await streamer.startStreamingWithStream(mediaStream)
```

## 测试步骤

### 1. 启动服务

```bash
# 启动直播服务
cd /System/Volumes/Data/webcode/service-edt-plat/services/live-service
go run cmd/http/main.go
```

### 2. 创建直播间

使用JWT Token创建测试直播间：

```bash
curl -X POST "http://localhost:8098/api/v1/live/rooms" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title": "WebSocket推流测试", "description": "使用WebSocket进行推流测试", "category": "测试"}'
```

### 3. 获取推流信息

```bash
curl -X GET "http://localhost:8098/api/v1/live/publish/{roomId}/info" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 4. 前端连接WebSocket

前端应用会自动连接到WebSocket端点并开始推流。

## 故障排除

### 常见问题

1. **WebSocket连接失败**
   - 检查服务是否正常运行
   - 确认端点URL是否正确
   - 检查防火墙设置

2. **推流失败**
   - 检查推流密钥是否正确
   - 确认房间状态是否正确
   - 查看服务日志获取详细错误信息

3. **观看端连接失败**
   - 确认房间ID是否正确
   - 检查房间是否正在直播

### 日志查看

```bash
# 查看服务日志
tail -f /System/Volumes/Data/webcode/service-edt-plat/services/live-service/logs/app.log
```

## 性能优化

1. **连接管理**
   - 使用连接池管理WebSocket连接
   - 及时清理断开的连接

2. **数据传输**
   - 对二进制数据进行压缩
   - 使用合适的数据分片大小

3. **错误处理**
   - 实现自动重连机制
   - 添加连接超时处理

## 安全考虑

1. **认证授权**
   - 所有WebSocket连接都需要有效的JWT Token
   - 验证用户对房间的操作权限

2. **数据安全**
   - 敏感数据不通过WebSocket传输
   - 实现数据加密传输

3. **资源限制**
   - 限制单用户同时推流的数量
   - 控制推流数据的大小和频率