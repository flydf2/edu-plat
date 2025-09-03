# WebSocket v2 连接信息自动发送功能文档

## 概述

本文档描述了WebSocket v2处理器中新增的连接成功后自动发送房间信息和推流格式信息的功能。当客户端建立WebSocket连接后，服务端会自动发送相关的房间信息和推流格式信息，无需客户端主动请求。

## 功能特性

### 1. **自动信息发送**
- 连接成功后自动发送连接确认消息
- 自动发送房间信息
- 自动发送推流格式信息（如果存在）

### 2. **推流端点信息发送**
- 推流连接建立后自动获取房间信息
- 自动发送房间详情
- 自动发送已存在的推流格式信息

### 3. **观看端点信息发送**
- 观看连接建立后自动发送房间信息
- 自动发送相关的推流格式信息
- 支持多个流的格式信息发送

## 消息流程

### 1. **推流端点连接流程**

```
客户端连接 → 验证streamKey → 获取房间信息 → 发送连接确认 → 发送房间信息 → 发送推流格式信息 → 开始处理推流
```

#### 详细步骤：

1. **连接建立**
   - 客户端连接到 `/ws/publish/:streamKey`
   - 服务端验证streamKey有效性

2. **房间信息获取**
   - 通过streamKey获取对应的房间信息
   - 如果streamKey无效，发送错误消息并关闭连接

3. **信息自动发送**
   - 发送连接成功消息
   - 发送房间信息
   - 发送推流格式信息（如果之前已上报）

4. **推流处理**
   - 开始处理推流消息
   - 支持文本消息和二进制消息

### 2. **观看端点连接流程**

```
客户端连接 → 验证roomId → 发送连接确认 → 发送房间信息 → 发送推流格式信息 → 开始心跳保持
```

#### 详细步骤：

1. **连接建立**
   - 客户端连接到 `/ws/watch/:roomId`
   - 生成唯一的观看者连接ID

2. **信息自动发送**
   - 发送连接成功消息
   - 发送房间信息
   - 发送所有相关的推流格式信息

3. **心跳保持**
   - 定期发送心跳消息
   - 保持连接活跃状态

## 消息格式

### 1. **连接成功消息**

```json
{
    "type": "connected",
    "payload": "WebSocket v2 streaming connection established",
    "timestamp": 1640995200
}
```

### 2. **房间信息消息**

```json
{
    "type": "room_info",
    "payload": {
        "room_id": "room_001",
        "title": "直播房间标题",
        "description": "房间描述",
        "user_id": 123,
        "status": "live",
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z"
    },
    "timestamp": 1640995200
}
```

### 3. **推流格式信息消息**

```json
{
    "type": "stream_format_info",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "payload": {
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "video_codec": "H.264",
        "audio_codec": "AAC",
        "video_bitrate": 2500,
        "audio_bitrate": 128,
        "video_width": 1920,
        "video_height": 1080,
        "frame_rate": 30,
        "sample_rate": 44100,
        "channels": 2,
        "container": "MP4",
        "reported_at": 1640995200
    },
    "timestamp": 1640995200
}
```

### 4. **错误消息**

```json
{
    "type": "error",
    "payload": "Invalid stream key",
    "timestamp": 1640995200
}
```

## 使用示例

### 1. **推流端连接示例**

```javascript
// 建立推流连接
const ws = new WebSocket('ws://localhost:8080/api/v1/live/ws/publish/streamKey');

ws.on('open', () => {
    console.log('推流连接已建立');
});

ws.on('message', (event) => {
    const message = JSON.parse(event.data);
    
    switch (message.type) {
        case 'connected':
            console.log('连接成功:', message.payload);
            break;
            
        case 'room_info':
            console.log('房间信息:', message.payload);
            // 可以在这里配置推流参数
            break;
            
        case 'stream_format_info':
            console.log('推流格式信息:', message.payload);
            // 根据格式信息配置推流器
            break;
            
        case 'error':
            console.error('连接错误:', message.payload);
            break;
    }
});
```

### 2. **观看端连接示例**

```javascript
// 建立观看连接
const ws = new WebSocket('ws://localhost:8080/api/v1/live/ws/watch/roomId');

ws.on('open', () => {
    console.log('观看连接已建立');
});

ws.on('message', (event) => {
    const message = JSON.parse(event.data);
    
    switch (message.type) {
        case 'connected':
            console.log('连接成功:', message.payload);
            break;
            
        case 'room_info':
            console.log('房间信息:', message.payload);
            // 显示房间标题和描述
            break;
            
        case 'stream_format_info':
            console.log('推流格式信息:', message.payload);
            // 根据格式信息配置播放器
            configurePlayer(message.payload);
            break;
            
        case 'heartbeat':
            console.log('心跳消息:', message.payload);
            break;
    }
});

function configurePlayer(format) {
    // 根据格式信息配置播放器
    if (format.video_codec === 'H.264') {
        // 配置H.264解码器
    }
    
    if (format.audio_codec === 'AAC') {
        // 配置AAC解码器
    }
    
    // 设置分辨率、帧率等参数
    player.setResolution(format.video_width, format.video_height);
    player.setFrameRate(format.frame_rate);
}
```

## 测试验证

### 1. **使用测试脚本**

```bash
# 安装依赖
npm install ws

# 测试连接信息自动发送
node test-connection-info.js
```

### 2. **测试脚本功能**

- 自动连接WebSocket推流端点
- 接收并验证连接成功消息
- 接收并验证房间信息
- 接收并验证推流格式信息（如果存在）
- 自动总结接收到的信息

### 3. **预期结果**

```
✅ WebSocket连接已建立
等待接收连接信息...
📥 收到消息: {"type":"connected","payload":"WebSocket v2 streaming connection established","timestamp":1640995200}
✅ 收到连接成功消息
📥 收到消息: {"type":"room_info","payload":{...},"timestamp":1640995200}
✅ 收到房间信息
房间ID: room_001
房间标题: 直播房间标题
📥 收到消息: {"type":"stream_format_info","stream_key":"...","payload":{...},"timestamp":1640995200}
✅ 收到推流格式信息
视频编码: H.264
音频编码: AAC
分辨率: 1920x1080
帧率: 30

🎉 连接信息接收完成！
✅ 连接成功消息: 已接收
✅ 房间信息: 已接收
✅ 推流格式信息: 已接收
```

## 技术实现

### 1. **连接处理流程**

```go
func (h *WebSocketV2Handler) HandlePublishWebSocket(c *gin.Context) {
    // 1. 获取streamKey并升级连接
    // 2. 验证streamKey并获取房间信息
    // 3. 发送连接成功消息
    // 4. 发送房间信息
    // 5. 发送推流格式信息（如果存在）
    // 6. 开始处理推流
}
```

### 2. **信息发送逻辑**

```go
// 发送连接成功消息
successMsg := WebSocketV2Message{
    Type:      "connected",
    Payload:   "WebSocket v2 streaming connection established",
    Timestamp: time.Now().Unix(),
}
conn.WriteJSON(successMsg)

// 发送房间信息
roomInfoMsg := WebSocketV2Message{
    Type:      "room_info",
    Payload:   room,
    Timestamp: time.Now().Unix(),
}
conn.WriteJSON(roomInfoMsg)

// 发送推流格式信息（如果存在）
h.formatMutex.RLock()
if streamFormat, exists := h.streamFormats[streamKey]; exists {
    formatInfoMsg := WebSocketV2Message{
        Type:      "stream_format_info",
        StreamKey: streamKey,
        Payload:   streamFormat,
        Timestamp: time.Now().Unix(),
    }
    conn.WriteJSON(formatInfoMsg)
}
h.formatMutex.RUnlock()
```

## 优势特点

### 1. **自动化程度高**
- 无需客户端主动请求信息
- 连接建立后自动发送所有必要信息
- 减少客户端和服务端的交互次数

### 2. **信息完整性**
- 确保客户端获得完整的房间信息
- 自动同步推流格式信息
- 支持实时格式信息更新

### 3. **用户体验好**
- 连接后立即获得所有必要信息
- 无需等待用户操作
- 支持播放器自动配置

### 4. **开发效率高**
- 前端无需实现复杂的信息获取逻辑
- 服务端统一管理信息发送
- 减少前后端协调成本

## 注意事项

### 1. **信息顺序**
- 连接成功消息总是第一个发送
- 房间信息在连接成功消息之后发送
- 推流格式信息在房间信息之后发送

### 2. **错误处理**
- 如果streamKey无效，会发送错误消息并关闭连接
- 如果房间信息获取失败，会发送错误消息
- 推流格式信息不存在时不会发送错误，只是不发送该消息

### 3. **性能考虑**
- 信息发送是同步的，不会阻塞连接处理
- 使用读写锁保护格式信息的并发访问
- 支持大量并发连接的信息发送

## 总结

连接信息自动发送功能大大简化了客户端的开发工作，使客户端能够在连接建立后立即获得所有必要的信息，无需额外的请求和等待。这个功能特别适合：

1. **直播推流应用** - 推流器可以立即获得房间信息和格式要求
2. **直播观看应用** - 播放器可以立即配置最佳播放参数
3. **管理后台** - 可以实时监控连接状态和信息完整性

通过这个功能，WebSocket v2处理器提供了更加完善和用户友好的连接体验。
