# WebSocket v2 处理器开发文档

## 概述

本文档记录了WebSocket v2处理器的开发过程，该处理器支持RTMP和WebRTC推流到SRS服务器。

## 开发时间

2025年1月27日

## 功能特性

### 1. RTMP推流支持
- 使用`github.com/nareix/joy4`库进行RTMP推流
- 支持推流到SRS服务器的1935端口
- 支持推流开始、停止操作
- 自动管理RTMP连接

### 2. WebRTC推流支持
- 使用`github.com/pion/webrtc/v3`库进行WebRTC推流
- 支持推流到SRS服务器的8000端口
- 支持SDP Offer/Answer协商
- 自动管理WebRTC连接

### 3. WebSocket通信
- 基于`github.com/gorilla/websocket`库
- 支持JSON消息格式
- 支持连接管理和状态监控
- 支持广播消息

## 技术架构

### 核心组件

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

### 消息类型

#### RTMP推流消息
```json
{
    "type": "rtmp_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "start"
    }
}
```

#### WebRTC推流消息
```json
{
    "type": "webrtc_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "start"
    }
}
```

#### WebRTC Offer消息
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

## 依赖包

### 新增依赖
- `github.com/nareix/joy4` - RTMP推流支持
- `github.com/pion/webrtc/v3` - WebRTC支持

### 现有依赖
- `github.com/gorilla/websocket` - WebSocket支持

## 使用方法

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

## 端口配置

### SRS服务器端口
- **RTMP推流端口**: 1935
- **WebRTC端口**: 8000
- **HLS播放端口**: 7080
- **API管理端口**: 1985

### WebSocket服务器端口
- **WebSocket端口**: 8080 (示例)

## 测试

### 运行测试
```bash
# 运行Go测试
go test ./internal/handler -v

# 运行JavaScript客户端测试
node test-websocketv2-client.js
```

### 测试覆盖
- 处理器创建和初始化
- 统计信息获取
- 连接关闭
- JSON消息序列化/反序列化
- RTMP推流操作
- WebRTC推流操作

## 文件结构

```
internal/handler/
├── websocketv2_handler.go          # 主要处理器代码
└── websocketv2_handler_test.go     # 测试代码

examples/
└── websocketv2_usage.go            # 使用示例

test-websocketv2-client.js          # JavaScript客户端测试
```

## 注意事项

### 1. 安全性
- 生产环境中应该限制WebSocket来源
- 应该添加身份验证和授权机制
- 应该限制推流数量和带宽

### 2. 性能
- 使用goroutine处理并发连接
- 使用读写锁保护共享资源
- 及时清理断开的连接

### 3. 错误处理
- 所有网络操作都有错误处理
- 连接失败时自动重试
- 记录详细的错误日志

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

WebSocket v2处理器成功实现了RTMP和WebRTC推流功能，完全使用Go语言开发，不依赖外部命令。该处理器可以：

1. **支持RTMP推流**：通过1935端口推流到SRS服务器
2. **支持WebRTC推流**：通过8000端口推流到SRS服务器
3. **提供WebSocket接口**：支持实时通信和状态管理
4. **自动管理连接**：自动处理连接的创建、维护和清理

该处理器为直播服务提供了完整的推流解决方案，可以满足不同客户端的推流需求。
