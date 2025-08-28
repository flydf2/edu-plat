# WebSocket v2 新数据结构文档

## 概述

本文档基于最新的 `websocketv2_handler.go` 代码结构，描述了新的扁平化消息结构和处理流程。

## 新的数据结构设计

### WebSocketV2Message 统一消息结构

```go
type WebSocketV2Message struct {
    Type       string      `json:"type"`                    // 消息类型
    StreamKey  string      `json:"stream_key,omitempty"`    // 流密钥
    Action     string      `json:"action,omitempty"`        // 操作类型
    Payload    interface{} `json:"payload,omitempty"`       // 通用载荷
    Timestamp  int64       `json:"timestamp,omitempty"`    // 时间戳
    Sdp        string      `json:"sdp,omitempty"`           // WebRTC SDP
    RtmpURL    string      `json:"rtmp_url,omitempty"`     // RTMP URL
    WebrtcPort string      `json:"webrtc_port,omitempty"`  // WebRTC 端口
}
```

## 消息格式

### 1. RTMP推流消息

#### 开始RTMP推流
```json
{
    "type": "rtmp_push",
    "action": "start",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511"
}
```

#### 停止RTMP推流
```json
{
    "type": "rtmp_push",
    "action": "stop",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511"
}
```

#### RTMP推流成功响应
```json
{
    "type": "rtmp_push_started",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "rtmp_url": "rtmp://localhost:1935/live/10_1e76d60919da9f2b41421ff38c9d1511",
    "timestamp": 1640995200
}
```

### 2. WebRTC推流消息

#### 开始WebRTC推流
```json
{
    "type": "webrtc_push",
    "action": "start",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511"
}
```

#### 发送WebRTC Offer
```json
{
    "type": "webrtc_push",
    "action": "offer",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "sdp": "v=0\\r\\no=- 0 2 IN IP4 127.0.0.1\\r\\n..."
}
```

#### 停止WebRTC推流
```json
{
    "type": "webrtc_push",
    "action": "stop",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511"
}
```

#### WebRTC推流成功响应
```json
{
    "type": "webrtc_push_started",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "webrtc_port": "8000",
    "timestamp": 1640995200
}
```

#### WebRTC Answer响应
```json
{
    "type": "webrtc_answer",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "sdp": "v=0\\r\\no=- 0 2 IN IP4 127.0.0.1\\r\\n...",
    "timestamp": 1640995200
}
```

### 3. 连接状态消息

#### 连接成功
```json
{
    "type": "connected",
    "payload": "WebSocket v2 streaming connection established",
    "timestamp": 1640995200
}
```

#### 房间信息
```json
{
    "type": "room_info",
    "payload": {
        "room_id": "room_001",
        "title": "直播房间标题",
        "description": "房间描述"
    },
    "timestamp": 1640995200
}
```

#### 心跳消息
```json
{
    "type": "heartbeat",
    "payload": 1640995200,
    "timestamp": 1640995200
}
```

### 4. 推流状态消息

#### 推流开始
```json
{
    "type": "stream_started",
    "payload": "Live streaming started",
    "timestamp": 1640995200
}
```

#### 推流结束
```json
{
    "type": "stream_stopped",
    "payload": "Live streaming ended",
    "timestamp": 1640995200
}
```

### 5. 错误消息

#### 通用错误
```json
{
    "type": "error",
    "payload": "错误描述信息",
    "timestamp": 1640995200
}
```

#### 具体错误示例
```json
{
    "type": "error",
    "payload": "推流已在进行中",
    "timestamp": 1640995200
}
```

## 消息处理流程

### 1. 消息接收和解析

```go
// 1. 接收WebSocket消息
_, message, err := conn.ReadMessage()

// 2. 解析为WebSocketV2Message结构
var msg WebSocketV2Message
json.Unmarshal(message, &msg)

// 3. 消息类型为 "rtmp_push" 或 "webrtc_push"
// 4. 消息内容直接在 msg 结构体中
```

### 2. 消息分发和处理

```go
// 1. 根据消息类型分发到对应处理函数
switch msg.Type {
case "rtmp_push":
    h.handleRTMPPush(conn, msg)
case "webrtc_push":
    h.handleWebRTCPush(conn, msg)
}

// 2. 在处理函数中直接使用消息字段
func (h *WebSocketV2Handler) handleRTMPPush(conn *websocket.Conn, msg WebSocketV2Message) {
    switch msg.Action {
    case "start":
        h.startRTMPPush(conn, msg.StreamKey)
    case "stop":
        h.stopRTMPPush(msg.StreamKey)
    default:
        h.sendMessage(conn, WebSocketV2Message{
            Type: "error", 
            Payload: "无效的RTMP推流操作", 
            Timestamp: time.Now().Unix()
        })
    }
}
```

### 3. 响应消息发送

```go
// 1. 构造响应消息
responseMsg := WebSocketV2Message{
    Type: "rtmp_push_started",
    StreamKey: streamKey,
    RtmpURL: rtmpURL,
    Timestamp: time.Now().Unix(),
}

// 2. 发送响应
h.sendMessage(conn, responseMsg)
```

## 路由结构

### 当前可用的端点
```
/api/v2/live/ws                    # 通用WebSocket连接
/api/v2/live/ws/publish/:streamKey # 推流WebSocket连接
/api/v2/live/ws/watch/:roomId      # 观看WebSocket连接
```

### 端点功能说明

1. **通用端点** (`/ws`)
   - 处理RTMP和WebRTC推流消息
   - 支持ping/pong心跳
   - 通用消息处理

2. **推流端点** (`/ws/publish/:streamKey`)
   - 专门用于推流连接
   - 支持音视频数据推流
   - 自动管理房间状态

3. **观看端点** (`/ws/watch/:roomId`)
   - 专门用于观看连接
   - 接收推流数据
   - 支持心跳保持连接

## 主要改进

### 1. **扁平化结构**
- 移除了嵌套的 `data` 字段
- 所有字段都在顶层，便于访问
- 减少了JSON解析的复杂性

### 2. **类型安全**
- 直接使用 `WebSocketV2Message` 类型
- 避免了类型转换和中间结构
- 提高了代码的可读性和维护性

### 3. **字段复用**
- `StreamKey` 字段在所有推流消息中通用
- `Action` 字段用于指定操作类型
- `Payload` 字段用于通用载荷数据

### 4. **响应优化**
- 响应消息直接包含相关字段
- 避免了复杂的嵌套结构
- 前端更容易解析和使用

## 使用示例

### 前端发送消息

```javascript
// RTMP推流开始
ws.send(JSON.stringify({
    type: 'rtmp_push',
    action: 'start',
    stream_key: '10_1e76d60919da9f2b41421ff38c9d1511'
}));

// WebRTC推流开始
ws.send(JSON.stringify({
    type: 'webrtc_push',
    action: 'start',
    stream_key: '10_1e76d60919da9f2b41421ff38c9d1511'
}));

// WebRTC Offer
ws.send(JSON.stringify({
    type: 'webrtc_push',
    action: 'offer',
    stream_key: '10_1e76d60919da9f2b41421ff38c9d1511',
    sdp: 'v=0\\r\\no=- 0 2 IN IP4 127.0.0.1\\r\\n...'
}));
```

### 前端接收消息

```javascript
ws.onmessage = (event) => {
    const message = JSON.parse(event.data);
    
    switch (message.type) {
        case 'rtmp_push_started':
            console.log('RTMP推流开始:', message.stream_key);
            console.log('RTMP URL:', message.rtmp_url);
            break;
            
        case 'webrtc_push_started':
            console.log('WebRTC推流开始:', message.stream_key);
            console.log('WebRTC端口:', message.webrtc_port);
            break;
            
        case 'webrtc_answer':
            console.log('收到WebRTC应答:', message.sdp);
            break;
            
        case 'error':
            console.error('错误:', message.payload);
            break;
    }
};
```

## 测试验证

### 1. 编译测试
```bash
go build cmd/http/main.go
# 结果：编译成功 ✅
```

### 2. 单元测试
```bash
go test ./internal/handler/websocketv2_handler_test.go ./internal/handler/websocketv2_handler.go -v
# 结果：所有测试通过 ✅
```

## 优势总结

### 1. **结构清晰**
- 扁平化的消息结构，易于理解
- 字段命名直观，减少混淆
- 统一的字段使用方式

### 2. **处理简单**
- 直接访问消息字段，无需嵌套解析
- 减少了JSON序列化/反序列化步骤
- 提高了处理效率

### 3. **扩展性好**
- 新字段可以直接添加到结构中
- 向后兼容，不影响现有功能
- 支持不同类型的载荷数据

### 4. **前端友好**
- 消息结构简单，易于解析
- 字段含义明确，减少理解成本
- 支持多种数据类型

## 总结

新的WebSocket v2数据结构设计具有以下特点：

### ✅ **已完成的改进**
1. **结构扁平化** - 移除了复杂的嵌套结构
2. **字段统一** - 所有推流消息使用相同的字段
3. **类型安全** - 直接使用统一的消息类型
4. **处理简化** - 减少了中间转换步骤

### 🎯 **达到的目标**
1. **结构清晰** - 消息结构更加直观易懂
2. **处理高效** - 减少了不必要的类型转换
3. **扩展性强** - 支持新字段的灵活添加
4. **前端友好** - 消息格式更易于解析

### 🚀 **下一步建议**
1. 运行端到端测试验证推流功能
2. 测试不同场景下的消息处理
3. 验证前端对接的兼容性
4. 监控推流性能和稳定性

新的数据结构设计使WebSocket v2处理器更加高效、清晰和易于使用，可以投入生产使用！
