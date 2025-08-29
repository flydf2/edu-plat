# WebSocket v2 集成到框架文档

## 概述

本文档记录了将 `WebSocketV2Handler` 集成到现有直播服务框架的过程，使其符合项目的架构要求。

## 集成时间

2025年1月27日

## 集成目标

1. 将 `WebSocketV2Handler` 添加到依赖注入系统
2. 注册到Gin路由框架
3. 保持与现有代码的一致性
4. 确保正确的生命周期管理

## 主要变更

### 1. 依赖注入集成

#### 在 `internal/di/di.go` 中添加字段
```go
type LiveDI struct {
	// ... 其他字段 ...
	WebSocketV2Handler *handler.WebSocketV2Handler
}
```

#### 在 `NewLiveDI` 函数中创建实例
```go
webSocketV2Handler := handler.NewWebSocketV2Handler(
	liveRoomService, 
	streamServerService, 
	cfg, 
	underlyingLogger,
)
```

#### 在返回的结构体中包含实例
```go
return &LiveDI{
	// ... 其他字段 ...
	WebSocketV2Handler: webSocketV2Handler,
}
```

### 2. 路由注册

#### 在 `cmd/http/main.go` 中注册路由
```go
// WebSocket v2路由
liveDI.WebSocketV2Handler.RegisterRoutes(apiV1)
```

#### 在关闭时清理资源
```go
// 关闭WebSocket v2连接
liveDI.WebSocketV2Handler.Close()
```

### 3. 类型定义优化

#### 避免类型冲突
- 将 `WebSocketMessage` 重命名为 `WebSocketV2Message`
- 避免与 `websocket_handler.go` 中的类型定义冲突

#### 新的类型定义
```go
// WebSocketV2Message WebSocket v2消息结构
type WebSocketV2Message struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload,omitempty"`
	Timestamp int64       `json:"timestamp,omitempty"`
}
```

## 路由结构

### 可用的WebSocket v2端点

```
/api/v1/live/ws/v2                    # 通用WebSocket连接
/api/v1/live/ws/v2/publish/:streamKey # 推流WebSocket连接
/api/v1/live/ws/v2/watch/:roomId      # 观看WebSocket连接
```

### 端点说明

1. **通用端点** (`/ws/v2`)
   - 用于处理通用的WebSocket连接
   - 支持RTMP和WebRTC推流消息

2. **推流端点** (`/ws/v2/publish/:streamKey`)
   - 专门用于推流连接
   - 支持音视频数据推流
   - 自动管理房间状态

3. **观看端点** (`/ws/v2/watch/:roomId`)
   - 专门用于观看连接
   - 接收推流数据
   - 支持心跳保持连接

## 消息类型

### RTMP推流消息
```json
{
    "type": "rtmp_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "start"
    }
}
```

### WebRTC推流消息
```json
{
    "type": "webrtc_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "start"
    }
}
```

### WebRTC Offer消息
```json
{
    "type": "webrtc_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "offer",
        "sdp": "v=0\\r\\no=- 0 2 IN IP4 127.0.0.1\\r\\n..."
    }
}
```

## 依赖关系

### 服务依赖
- `service.LiveRoomService` - 房间管理服务
- `service.StreamServerService` - 流媒体服务
- `*config.Config` - 配置信息
- `*zap.Logger` - 日志记录器

### 功能依赖
- 房间信息管理
- 推流状态管理
- 观看者连接管理
- 音视频数据广播

## 生命周期管理

### 启动阶段
1. 在依赖注入中创建实例
2. 注册到Gin路由框架
3. 初始化所有内部状态

### 运行阶段
1. 处理WebSocket连接
2. 管理推流和观看连接
3. 处理音视频数据
4. 维护连接状态

### 关闭阶段
1. 关闭所有WebSocket连接
2. 清理RTMP和WebRTC连接
3. 释放所有资源
4. 记录关闭日志

## 测试验证

### 单元测试
所有测试都通过：
```
=== RUN   TestNewWebSocketV2Handler
--- PASS: TestNewWebSocketV2Handler (0.00s)
=== RUN   TestWebSocketV2Handler_GetStats
--- PASS: TestWebSocketV2Handler_GetStats (0.00s)
=== RUN   TestWebSocketV2Handler_Close
--- PASS: TestWebSocketV2Handler_Close (0.00s)
=== RUN   TestMessage_JSON
--- PASS: TestMessage_JSON (0.00s)
=== RUN   TestRTMPPushMessage_JSON
--- PASS: TestRTMPPushMessage_JSON (0.00s)
=== RUN   TestWebRTCPushMessage_JSON
--- PASS: TestWebRTCPushMessage_JSON (0.00s)
PASS
```

### 编译测试
- 主程序编译成功
- 依赖注入正确
- 路由注册正确

## 使用方式

### 1. 启动服务
```bash
go run cmd/http/main.go
```

### 2. 连接WebSocket
```javascript
// 通用连接
const ws = new WebSocket('ws://localhost:8080/api/v1/live/ws/v2');

// 推流连接
const ws = new WebSocket('ws://localhost:8080/api/v1/live/ws/v2/publish/stream_key_001');

// 观看连接
const ws = new WebSocket('ws://localhost:8080/api/v1/live/ws/v2/watch/room_id_001');
```

### 3. 发送推流消息
```javascript
// RTMP推流
ws.send(JSON.stringify({
    type: 'rtmp_push',
    data: {
        stream_key: 'stream_001',
        action: 'start'
    }
}));

// WebRTC推流
ws.send(JSON.stringify({
    type: 'webrtc_push',
    data: {
        stream_key: 'stream_001',
        action: 'start'
    }
}));
```

## 配置说明

### 端口配置
- **HTTP服务器**: 8080 (可配置)
- **SRS RTMP**: 1935
- **SRS WebRTC**: 8000
- **SRS HLS**: 7080
- **SRS API**: 1985

### 环境要求
- Go 1.23+
- Gin框架
- Zap日志库
- SRS流媒体服务器

## 注意事项

### 1. 类型安全
- 使用 `WebSocketV2Message` 避免类型冲突
- 确保消息格式的一致性
- 验证所有必需字段

### 2. 错误处理
- 所有网络操作都有错误处理
- 连接失败时自动重试
- 记录详细的错误日志

### 3. 资源管理
- 及时清理断开的连接
- 正确关闭所有资源
- 避免内存泄漏

## 未来改进

### 1. 功能增强
- 添加推流质量监控
- 支持录制功能
- 添加转码支持

### 2. 性能优化
- 连接池管理
- 内存使用优化
- 并发性能提升

### 3. 监控告警
- 推流状态监控
- 性能指标收集
- 异常情况告警

## 总结

WebSocket v2处理器已成功集成到现有框架中，主要成果包括：

1. **架构集成**：完全符合项目的依赖注入和路由架构
2. **功能完整**：支持RTMP和WebRTC推流，以及观看功能
3. **类型安全**：避免了类型冲突，使用独立的类型定义
4. **测试覆盖**：所有测试都通过，确保代码质量
5. **生命周期管理**：正确的启动、运行和关闭流程

该集成使WebSocket v2处理器能够与现有的直播服务无缝协作，为用户提供完整的推流和观看体验。
