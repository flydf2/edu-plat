# WebSocket v2 WebRTC数据通道问题修复文档

## 问题描述

在之前的实现中，`pushToWebRTC` 函数每次调用都会创建一个新的数据通道，导致出现 "WebRTC data channel not ready" 错误。这是因为：

1. **数据通道创建是异步的**：需要等待 `OnOpen` 事件触发
2. **状态检查时机错误**：在数据通道未就绪时就尝试发送数据
3. **缺乏状态管理**：没有跟踪数据通道的就绪状态

## 错误现象

```
WebRTC data channel not ready
```

## 根本原因

### 1. 重复创建数据通道
```go
// 错误实现：每次调用都创建新通道
func (h *WebSocketV2Handler) pushToWebRTC(streamKey string, peerConnection *webrtc.PeerConnection, data []byte) {
    // 每次都创建新的数据通道
    dataChannel, err := peerConnection.CreateDataChannel("streaming", &webrtc.DataChannelInit{
        Ordered: &[]bool{true}[0],
    })
    // ...
}
```

### 2. 状态检查时机错误
```go
// 错误：立即检查状态，但通道可能还未打开
if dataChannel.ReadyState() == webrtc.DataChannelStateOpen {
    // 发送数据
} else {
    // 错误：通道未就绪
    h.logger.Warn("WebRTC data channel not ready")
}
```

### 3. 缺乏生命周期管理
- 没有跟踪数据通道的状态
- 没有复用已创建的数据通道
- 没有清理失效的数据通道

## 解决方案

### 1. 数据通道复用架构

#### 新增数据结构
```go
type WebSocketV2Handler struct {
    // ... 其他字段 ...
    
    // WebRTC数据通道管理
    webrtcDataChannels map[string]*webrtc.DataChannel // streamKey -> DataChannel
    dataChannelMutex   sync.RWMutex
}
```

#### 初始化
```go
func NewWebSocketV2Handler(...) *WebSocketV2Handler {
    return &WebSocketV2Handler{
        // ... 其他字段 ...
        webrtcDataChannels: make(map[string]*webrtc.DataChannel),
    }
}
```

### 2. 数据通道生命周期管理

#### 在 `startWebRTCPush` 中创建
```go
func (h *WebSocketV2Handler) startWebRTCPush(conn *websocket.Conn, streamKey string) {
    // ... 创建PeerConnection ...
    
    // 创建数据通道用于推流
    dataChannel, err := peerConnection.CreateDataChannel("streaming", &webrtc.DataChannelInit{
        Ordered: &[]bool{true}[0],
    })
    
    // 设置数据通道事件
    dataChannel.OnOpen(func() {
        h.logger.Info("WebRTC data channel opened", zap.String("streamKey", streamKey))
        
        // 存储数据通道引用
        h.dataChannelMutex.Lock()
        h.webrtcDataChannels[streamKey] = dataChannel
        h.dataChannelMutex.Unlock()
        
        // 发送数据通道就绪消息
        h.sendMessage(conn, WebSocketV2Message{
            Type:      "webrtc_data_channel_ready",
            StreamKey: streamKey,
            Payload:   "WebRTC data channel is ready for streaming",
            Timestamp: time.Now().Unix(),
        })
    })
    
    // 错误处理
    dataChannel.OnError(func(err error) {
        h.logger.Error("WebRTC data channel error", zap.Error(err))
        h.cleanupDataChannel(streamKey)
    })
    
    // 关闭处理
    dataChannel.OnClose(func() {
        h.logger.Info("WebRTC data channel closed", zap.String("streamKey", streamKey))
        h.cleanupDataChannel(streamKey)
    })
}
```

#### 在 `pushToWebRTC` 中使用
```go
func (h *WebSocketV2Handler) pushToWebRTC(streamKey string, peerConnection *webrtc.PeerConnection, data []byte) {
    // 检查是否已经有就绪的数据通道
    h.dataChannelMutex.RLock()
    dataChannel, exists := h.webrtcDataChannels[streamKey]
    h.dataChannelMutex.RUnlock()
    
    if !exists || dataChannel == nil {
        h.logger.Warn("WebRTC data channel not found or not ready", zap.String("streamKey", streamKey))
        return
    }
    
    // 检查数据通道状态
    if dataChannel.ReadyState() != webrtc.DataChannelStateOpen {
        h.logger.Warn("WebRTC data channel not ready",
            zap.String("streamKey", streamKey),
            zap.String("state", dataChannel.ReadyState().String()))
        return
    }
    
    // 发送数据
    err := dataChannel.Send(data)
    if err != nil {
        h.logger.Error("Failed to send data via WebRTC", zap.Error(err))
        h.cleanupDataChannel(streamKey)
    }
}
```

### 3. 清理和资源管理

#### 停止推流时清理
```go
func (h *WebSocketV2Handler) stopWebRTCPush(streamKey string) {
    // ... 清理PeerConnection ...
    
    // 清理数据通道
    h.dataChannelMutex.Lock()
    if dataChannel, exists := h.webrtcDataChannels[streamKey]; exists {
        if dataChannel.ReadyState() == webrtc.DataChannelStateOpen {
            dataChannel.Close()
        }
        delete(h.webrtcDataChannels, streamKey)
    }
    h.dataChannelMutex.Unlock()
}
```

#### 服务关闭时清理
```go
func (h *WebSocketV2Handler) Close() {
    // ... 其他清理 ...
    
    // 清理WebRTC数据通道
    h.dataChannelMutex.Lock()
    for _, dataChannel := range h.webrtcDataChannels {
        if dataChannel.ReadyState() == webrtc.DataChannelStateOpen {
            dataChannel.Close()
        }
    }
    h.webrtcDataChannels = make(map[string]*webrtc.DataChannel)
    h.dataChannelMutex.Unlock()
}
```

## 技术特点

### 1. 数据通道复用
- **一次创建**：在启动WebRTC推流时创建数据通道
- **多次使用**：后续推流直接使用已创建的数据通道
- **状态保持**：维护数据通道的就绪状态

### 2. 状态管理
- **就绪检查**：确保数据通道处于 `Open` 状态
- **状态同步**：通过事件回调同步数据通道状态
- **错误恢复**：自动清理失效的数据通道

### 3. 线程安全
- **读写锁**：使用 `sync.RWMutex` 保护并发访问
- **原子操作**：确保数据通道引用的原子性
- **并发支持**：支持多个推流同时进行

### 4. 生命周期管理
- **自动创建**：推流启动时自动创建数据通道
- **状态监控**：实时监控数据通道状态变化
- **自动清理**：异常情况下自动清理资源

## 消息流程

### 1. WebRTC推流启动
```
startWebRTCPush → CreateDataChannel → OnOpen → 存储引用 → 发送就绪消息
```

### 2. 数据推流
```
pushToWebRTC → 检查数据通道 → 验证状态 → 发送数据 → 错误处理
```

### 3. 推流停止
```
stopWebRTCPush → 关闭数据通道 → 清理引用 → 记录日志
```

## 新增消息类型

### `webrtc_data_channel_ready`
```json
{
    "type": "webrtc_data_channel_ready",
    "stream_key": "your_stream_key",
    "payload": "WebRTC data channel is ready for streaming",
    "timestamp": 1234567890
}
```

**用途**：通知客户端数据通道已就绪，可以开始发送数据

## 测试验证

### 测试脚本
使用 `test-webrtc-data-channel.js` 进行功能测试：

```bash
node test-webrtc-data-channel.js
```

### 测试要点
1. **数据通道创建**：验证数据通道成功创建
2. **状态同步**：验证就绪消息正确发送
3. **数据传输**：验证数据通过通道成功发送
4. **错误处理**：验证异常情况下的清理机制
5. **资源管理**：验证推流停止时的资源清理

## 性能优化

### 1. 连接池管理
- **预创建**：可以预创建一定数量的数据通道
- **负载均衡**：多个数据通道分担负载
- **连接复用**：避免频繁创建和销毁

### 2. 数据缓冲
- **发送缓冲**：添加数据发送缓冲队列
- **批量发送**：支持批量数据发送
- **流量控制**：实现流量控制和背压机制

### 3. 监控和统计
- **状态监控**：实时监控数据通道状态
- **性能统计**：统计数据传输性能指标
- **告警机制**：异常情况自动告警

## 注意事项

### 1. 数据通道限制
- **数量限制**：每个PeerConnection的数据通道数量有限
- **状态检查**：必须检查数据通道状态再使用
- **错误处理**：异常情况下及时清理资源

### 2. 并发安全
- **锁粒度**：合理控制锁的粒度，避免死锁
- **原子操作**：确保关键操作的原子性
- **资源竞争**：避免资源竞争和重复操作

### 3. 错误恢复
- **自动重连**：网络异常时自动重连
- **状态恢复**：连接恢复后状态自动恢复
- **数据重传**：重要数据支持重传机制

## 总结

通过实现数据通道复用、状态管理和生命周期管理，成功解决了 "WebRTC data channel not ready" 问题。新的架构具有以下优势：

1. **可靠性提升**：避免重复创建和状态检查错误
2. **性能优化**：数据通道复用，减少资源消耗
3. **维护性增强**：清晰的状态管理和错误处理
4. **扩展性支持**：支持多推流并发和负载均衡

该修复为WebRTC推流功能提供了稳定可靠的基础，为后续功能扩展奠定了坚实基础。
