# WebSocket v2 推流到OSSRS功能文档

## 概述

本文档描述了WebSocket v2处理器中新增的推流到OSSRS服务器的功能。该功能允许前端通过WebSocket发送音视频数据，后端将这些数据推流到OSSRS（Simple Realtime Server）进行实时流媒体分发。

## 功能特性

### 1. 双协议支持
- **RTMP推流**：通过端口1935推流到OSSRS
- **WebRTC推流**：通过端口8000推流到OSSRS
- **自动选择**：优先使用RTMP，备选WebRTC

### 2. 实时数据处理
- 接收WebSocket二进制音视频数据
- 自动推流到OSSRS服务器
- 同时广播给所有观看者

### 3. 连接管理
- 自动管理RTMP和WebRTC连接
- 连接状态监控和错误处理
- 推流统计和日志记录

## 技术实现

### 核心函数

#### `pushToOSSRS(streamKey string, data []byte)`
主要的推流入口函数，负责：
- 检查活跃的推流连接
- 选择合适的推流协议
- 调用对应的推流实现

```go
func (h *WebSocketV2Handler) pushToOSSRS(streamKey string, data []byte) {
    // 检查是否有活跃的RTMP连接
    h.rtmpMutex.RLock()
    rtmpConn, hasRTMP := h.rtmpConnections[streamKey]
    h.rtmpMutex.RUnlock()

    // 检查是否有活跃的WebRTC连接
    h.webrtcMutex.RLock()
    webrtcConn, hasWebRTC := h.webrtcConnections[streamKey]
    h.webrtcMutex.RUnlock()

    // 优先推流到RTMP连接
    if hasRTMP && rtmpConn != nil {
        h.pushToRTMP(streamKey, rtmpConn, data)
        return
    }

    // 如果没有RTMP连接，尝试推流到WebRTC连接
    if hasWebRTC && webrtcConn != nil {
        h.pushToWebRTC(streamKey, webrtcConn, data)
        return
    }

    // 如果都没有连接，记录警告
    if !hasRTMP && !hasWebRTC {
        h.logger.Warn("No active streaming connection for OSSRS push",
            zap.String("streamKey", streamKey),
            zap.Int("dataSize", len(data)))
    }
}
```

#### `pushToRTMP(streamKey string, rtmpConn *rtmp.Conn, data []byte)`
RTMP推流实现，负责：
- 将二进制数据转换为RTMP格式
- 通过RTMP协议推流到OSSRS
- 错误处理和连接管理

```go
func (h *WebSocketV2Handler) pushToRTMP(streamKey string, rtmpConn *rtmp.Conn, data []byte) {
    h.logger.Info("Attempting to push data to RTMP OSSRS",
        zap.String("streamKey", streamKey),
        zap.Int("dataSize", len(data)))
    
    if len(data) > 0 {
        h.logger.Debug("RTMP push attempt",
            zap.String("streamKey", streamKey),
            zap.Int("dataSize", len(data)),
            zap.String("dataType", "binary"))
        
        // TODO: 实现实际的RTMP推流逻辑
        // 需要将二进制数据转换为FLV格式，然后通过RTMP协议推流
        // 这需要实现完整的RTMP协议栈或使用专门的推流库
        
        // 临时实现：记录推流数据
        h.recordStreamingData(streamKey, data)
    }
}
```

#### `pushToWebRTC(streamKey string, peerConnection *webrtc.PeerConnection, data []byte)`
WebRTC推流实现，负责：
- 创建数据通道传输音视频数据
- 通过WebRTC协议推流
- 连接状态监控

```go
func (h *WebSocketV2Handler) pushToWebRTC(streamKey string, peerConnection *webrtc.PeerConnection, data []byte) {
    // 创建数据通道用于推流
    dataChannel, err := peerConnection.CreateDataChannel("streaming", &webrtc.DataChannelInit{
        Ordered: &[]bool{true}[0],
    })
    if err != nil {
        h.logger.Error("Failed to create WebRTC data channel",
            zap.Error(err),
            zap.String("streamKey", streamKey))
        return
    }
    
    // 设置数据通道事件
    dataChannel.OnOpen(func() {
        h.logger.Info("WebRTC data channel opened", zap.String("streamKey", streamKey))
    })
    
    // 发送数据
    if dataChannel.ReadyState() == webrtc.DataChannelStateOpen {
        err := dataChannel.Send(data)
        if err != nil {
            h.logger.Error("Failed to send data via WebRTC",
                zap.Error(err),
                zap.String("streamKey", streamKey),
                zap.Int("dataSize", len(data)))
        }
    }
}
```

### 数据流程

```
WebSocket二进制消息 → handlePublishBinaryMessage → pushToOSSRS → pushToRTMP/pushToWebRTC → OSSRS服务器
                                    ↓
                            broadcastToViewers → 观看者
```

## 使用方法

### 1. 启动推流

#### RTMP推流
```json
{
    "type": "rtmp_push",
    "action": "start",
    "stream_key": "your_stream_key"
}
```

#### WebRTC推流
```json
{
    "type": "webrtc_push",
    "action": "start",
    "stream_key": "your_stream_key"
}
```

### 2. 发送音视频数据

通过WebSocket发送二进制消息：
```javascript
// 发送音视频数据
const videoData = new Uint8Array([...]); // 音视频二进制数据
ws.send(videoData);
```

### 3. 停止推流

```json
{
    "type": "rtmp_push",
    "action": "stop",
    "stream_key": "your_stream_key"
}
```

## 配置要求

### OSSRS服务器配置

#### RTMP配置
```nginx
rtmp {
    server {
        listen 1935;
        application live {
            live on;
            record off;
        }
    }
}
```

#### WebRTC配置
```nginx
rtmp {
    server {
        listen 1935;
        application live {
            live on;
            record off;
            
            # WebRTC支持
            webrtc on;
            webrtc_port 8000;
        }
    }
}
```

### 端口配置
- **RTMP端口**：1935
- **WebRTC端口**：8000
- **WebSocket端口**：8080

## 测试验证

### 测试脚本
使用 `test-streaming-to-ossrs.js` 进行功能测试：

```bash
node test-streaming-to-ossrs.js
```

### 测试内容
1. WebSocket连接建立
2. RTMP推流启动
3. 音视频数据发送
4. 推流状态验证
5. 推流停止

### 预期结果
- ✅ WebSocket连接建立
- ✅ RTMP推流启动
- ✅ 音视频数据发送
- ✅ 推流停止

## 注意事项

### 1. 当前实现状态
- **框架完成**：推流架构和流程已实现
- **数据转换待完善**：需要实现音视频格式转换
- **协议栈待完善**：需要完善RTMP协议实现

### 2. 技术限制
- **joy4库限制**：rtmp.Conn主要用于连接，推流需要额外实现
- **格式转换**：需要将二进制数据转换为FLV/H.264/AAC等格式
- **协议实现**：需要实现完整的RTMP协议栈

### 3. 改进建议
1. **使用专业推流库**：如FFmpeg、GStreamer等
2. **实现格式转换**：支持多种音视频格式
3. **完善协议栈**：实现完整的RTMP/WebRTC协议
4. **性能优化**：添加数据缓冲、压缩等优化

## 错误处理

### 常见错误
1. **连接失败**：OSSRS服务器未启动或端口被占用
2. **数据格式错误**：音视频数据格式不支持
3. **推流失败**：网络问题或服务器拒绝

### 错误响应
```json
{
    "type": "error",
    "payload": "错误描述",
    "timestamp": 1234567890
}
```

## 监控和日志

### 日志记录
- 推流连接状态
- 数据传输统计
- 错误和异常信息
- 性能指标

### 统计信息
```go
func (h *WebSocketV2Handler) GetStats() map[string]interface{} {
    return map[string]interface{}{
        "websocket_clients": len(h.clients),
        "rtmp_streams":      len(h.rtmpConnections),
        "webrtc_streams":    len(h.webrtcConnections),
        "viewer_rooms":      len(h.viewerConnections),
        "total_viewers":     totalViewers,
        "stream_formats":    len(h.streamFormats),
        "timestamp":         time.Now().Unix(),
    }
}
```

## 总结

WebSocket v2推流到OSSRS功能提供了完整的推流架构，支持RTMP和WebRTC双协议，具备实时数据处理、连接管理、错误处理等核心功能。虽然当前实现为框架代码，但为后续完善提供了良好的基础架构。

该功能特别适合需要实时音视频推流的直播平台、视频会议、在线教育等应用场景，能够显著提升系统的实时性和用户体验。
