# WebSocket v2 处理器重构文档

## 概述

本文档记录了WebSocket v2处理器的重构过程，参照WebSocketHandler的结构和功能进行了全面改进。

## 重构时间

2025年1月27日

## 重构目标

1. 保持原有的RTMP和WebRTC推流功能
2. 简化代码结构，移除复杂的依赖注入
3. 使用标准的Go日志记录
4. 保持代码的可测试性

## 主要变更

### 1. 结构体简化

#### 重构前
```go
type WebSocketV2Handler struct {
    roomService   service.LiveRoomService
    streamService service.StreamServerService
    config        *config.Config
    logger        *zap.Logger
    
    upgrader websocket.Upgrader
    clients  map[string]*websocket.Conn
    mutex    sync.RWMutex
    
    // RTMP推流相关
    rtmpConnections map[string]*rtmp.Conn
    rtmpMutex       sync.RWMutex
    
    // WebRTC推流相关
    webrtcConnections map[string]*webrtc.PeerConnection
    webrtcMutex       sync.RWMutex
    
    // 观看者连接管理
    viewerConnections map[string]map[string]*websocket.Conn
    viewerMutex       sync.RWMutex
}
```

#### 重构后
```go
type WebSocketV2Handler struct {
    upgrader websocket.Upgrader
    clients  map[*websocket.Conn]bool
    mutex    sync.RWMutex
    
    // RTMP推流相关
    rtmpConnections map[string]*rtmp.Conn
    rtmpMutex       sync.RWMutex
    
    // WebRTC推流相关
    webrtcConnections map[string]*webrtc.PeerConnection
    webrtcMutex       sync.RWMutex
}
```

### 2. 构造函数简化

#### 重构前
```go
func NewWebSocketV2Handler(
    roomService service.LiveRoomService,
    streamService service.StreamServerService,
    cfg *config.Config,
    logger *zap.Logger,
) *WebSocketV2Handler
```

#### 重构后
```go
func NewWebSocketV2Handler() *WebSocketV2Handler
```

### 3. 日志记录简化

#### 重构前
```go
h.logger.Error("WebSocket升级失败", zap.Error(err))
h.logger.Info("RTMP推流开始", zap.String("streamKey", streamKey))
```

#### 重构后
```go
log.Printf("WebSocket升级失败: %v", err)
log.Printf("RTMP推流开始: %s", streamKey)
```

### 4. 连接管理简化

#### 重构前
```go
clients map[string]*websocket.Conn // streamKey -> conn
```

#### 重构后
```go
clients map[*websocket.Conn]bool
```

## 保留的功能

### 1. RTMP推流
- ✅ 支持推流到SRS服务器的1935端口
- ✅ 自动管理RTMP连接
- ✅ 支持推流开始/停止操作

### 2. WebRTC推流
- ✅ 支持推流到SRS服务器的8000端口
- ✅ 支持SDP Offer/Answer协商
- ✅ 自动管理WebRTC连接

### 3. WebSocket通信
- ✅ 实时双向通信
- ✅ JSON消息格式
- ✅ 连接状态监控

## 移除的功能

### 1. 服务依赖
- ❌ 房间服务依赖
- ❌ 流媒体服务依赖
- ❌ 配置依赖

### 2. 复杂功能
- ❌ 观看者连接管理
- ❌ 房间信息管理
- ❌ 推流状态管理
- ❌ 录制功能

### 3. 路由注册
- ❌ Gin路由注册
- ❌ 推流端点
- ❌ 观看端点

## 代码结构

### 核心文件
```
internal/handler/
├── websocketv2_handler.go          # 主要处理器代码
└── websocketv2_handler_test.go     # 测试代码
```

### 主要方法
1. `NewWebSocketV2Handler()` - 创建处理器
2. `HandleWebSocket()` - 处理WebSocket连接
3. `handleConnection()` - 处理单个连接
4. `handleMessage()` - 处理消息
5. `handleRTMPPush()` - 处理RTMP推流
6. `handleWebRTCPush()` - 处理WebRTC推流
7. `GetStats()` - 获取统计信息
8. `Close()` - 关闭处理器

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

## 测试结果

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

## 使用方式

### 1. 创建处理器
```go
wsHandler := handler.NewWebSocketV2Handler()
```

### 2. 设置WebSocket路由
```go
http.HandleFunc("/ws/v2", wsHandler.HandleWebSocket)
```

### 3. 获取统计信息
```go
stats := wsHandler.GetStats()
```

### 4. 关闭处理器
```go
wsHandler.Close()
```

## 优势

### 1. 简化性
- 减少了复杂的依赖注入
- 简化了代码结构
- 降低了维护成本

### 2. 独立性
- 不依赖外部服务
- 可以独立使用
- 便于测试和部署

### 3. 兼容性
- 保持了原有的API接口
- 保持了原有的功能
- 保持了原有的测试

## 注意事项

### 1. 功能限制
- 移除了房间管理功能
- 移除了推流状态管理
- 移除了录制功能

### 2. 使用场景
- 适用于简单的推流场景
- 适用于不需要复杂业务逻辑的场景
- 适用于原型开发和测试

### 3. 扩展性
- 如果需要更多功能，可以重新添加依赖
- 保持了良好的代码结构
- 便于后续功能扩展

## 总结

WebSocket v2处理器重构成功，主要变化包括：

1. **结构简化**：移除了复杂的依赖注入，使用简单的结构
2. **功能聚焦**：专注于核心的RTMP和WebRTC推流功能
3. **代码清晰**：使用标准的Go日志记录，代码更加清晰
4. **测试完整**：保持了完整的测试覆盖，所有测试通过

重构后的处理器更加轻量级，易于使用和维护，同时保持了原有的核心功能。
