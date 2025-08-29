# WebSocket v2 Handler API 参考文档

## 概述

本文档详细介绍了 `WebSocketV2Handler` 的完整API接口、数据结构、消息格式和功能特性。该处理器是直播服务的核心组件，支持多种推流方式（RTMP、WebRTC、FFmpeg）和实时观看功能。

## 基本信息

- **文件路径**: `internal/handler/websocketv2_handler.go`
- **包名**: `handler`
- **主要功能**: WebSocket v2 推流和观看连接管理
- **支持协议**: WebSocket v2
- **数据格式**: JSON + Binary

## 核心结构体

### WebSocketV2Handler

主要的处理器结构体，管理所有WebSocket连接和推流状态。

```go
type WebSocketV2Handler struct {
    roomService   service.LiveRoomService
    streamService service.StreamService
    config        *config.Config
    logger        *zap.Logger
    
    upgrader websocket.Upgrader
    clients  map[string]*websocket.Conn // streamKey -> conn
    mutex    sync.RWMutex
    
    // 观看者连接管理
    viewerConnections map[string]map[string]*websocket.Conn // roomId -> connectionId -> conn
    viewerMutex       sync.RWMutex
    
    // 推流格式信息管理
    streamFormats map[string]*StreamFormat // streamKey -> StreamFormat
    formatMutex   sync.RWMutex
}
```

### StreamFormat

推流格式信息结构体，记录音视频流的详细参数。

```go
type StreamFormat struct {
    StreamKey    string `json:"stream_key"`    // 流密钥
    VideoCodec   string `json:"video_codec"`   // 视频编码格式 (H.264, H.265, VP8, VP9等)
    AudioCodec   string `json:"audio_codec"`   // 音频编码格式 (AAC, MP3, Opus等)
    VideoBitrate int    `json:"video_bitrate"` // 视频码率 (kbps)
    AudioBitrate int    `json:"audio_bitrate"` // 音频码率 (kbps)
    VideoWidth   int    `json:"video_width"`   // 视频宽度
    VideoHeight  int    `json:"video_height"`  // 视频高度
    FrameRate    int    `json:"frame_rate"`    // 帧率 (fps)
    SampleRate   int    `json:"sample_rate"`   // 音频采样率 (Hz)
    Channels     int    `json:"channels"`      // 音频声道数
    Container    string `json:"container"`     // 容器格式 (MP4, WebM, FLV等)
    ReportedAt   int64  `json:"reported_at"`   // 上报时间戳
}
```

### WebSocketV2Message

WebSocket消息的标准格式，支持多种操作类型。

```go
type WebSocketV2Message struct {
    Type       string      `json:"type" validate:"required,oneof=rtmp webrtc ffmpeg ffmpeg_goav"`
    StreamKey  string      `json:"stream_key,omitempty"`
    Action     string      `json:"action,omitempty" validate:"required,oneof=start offer stop ping pong"`
    Role       string      `json:"role,omitempty" validate:"required,oneof=publisher viewer"`
    Payload    interface{} `json:"payload,omitempty"`
    Timestamp  int64       `json:"timestamp,omitempty"`
    Sdp        string      `json:"sdp,omitempty"`
    RtmpURL    string      `json:"rtmp_url,omitempty"`
    WebrtcPort string      `json:"webrtc_port,omitempty"`
    RoomID     string      `json:"room_id,omitempty"`
    
    // 推流格式相关字段
    VideoCodec   string `json:"video_codec,omitempty"`
    AudioCodec   string `json:"audio_codec,omitempty"`
    VideoBitrate int    `json:"video_bitrate,omitempty"`
    AudioBitrate int    `json:"audio_bitrate,omitempty"`
    VideoWidth   int    `json:"video_width,omitempty"`
    VideoHeight  int    `json:"video_height,omitempty"`
    FrameRate    int    `json:"frame_rate,omitempty"`
    SampleRate   int    `json:"sample_rate,omitempty"`
    Channels     int    `json:"channels,omitempty"`
    Container    string `json:"container,omitempty"`
}
```

## API 端点

### 1. 推流端点

**路径**: `GET /api/v1/live/ws/v2/publish/:streamKey`

**功能**: 建立WebSocket推流连接

**参数**:
- `streamKey`: 流密钥，用于标识推流

**连接流程**:
1. 验证streamKey有效性
2. 升级HTTP连接到WebSocket
3. 获取房间信息
4. 发送连接成功消息
5. 发送房间信息
6. 发送现有推流格式信息（如果存在）

**响应消息**:
```json
{
    "type": "connected",
    "payload": "WebSocket v2 streaming connection established",
    "timestamp": 1640995200
}
```

### 2. 观看端点

**路径**: `GET /api/v1/live/ws/v2/watch/:roomId`

**功能**: 建立WebSocket观看连接

**参数**:
- `roomId`: 房间ID，用于标识观看的房间

**连接流程**:
1. 验证roomId有效性
2. 升级HTTP连接到WebSocket
3. 生成唯一连接ID
4. 发送连接成功消息
5. 发送房间信息
6. 发送可用的推流格式信息

**响应消息**:
```json
{
    "type": "connected",
    "payload": "WebSocket v2 watching connection established",
    "timestamp": 1640995200
}
```

## 消息类型和处理

### 推流端消息处理

#### 1. 初始化推流 (`init`)

**发送消息**:
```json
{
    "type": "ffmpeg",
    "action": "init",
    "stream_key": "live_stream_001",
    "timestamp": 1640995200
}
```

**响应消息**:
```json
{
    "type": "stream-ready",
    "payload": "Streaming service is ready",
    "timestamp": 1640995200
}
```

#### 2. 开始推流 (`start`)

**发送消息**:
```json
{
    "type": "ffmpeg",
    "action": "start",
    "stream_key": "live_stream_001",
    "timestamp": 1640995200
}
```

**响应消息**:
```json
{
    "type": "stream-started",
    "payload": "Streaming started",
    "timestamp": 1640995200
}
```

#### 3. 停止推流 (`stop`)

**发送消息**:
```json
{
    "type": "ffmpeg",
    "action": "stop",
    "stream_key": "live_stream_001",
    "timestamp": 1640995200
}
```

**响应消息**:
```json
{
    "type": "stream-stopped",
    "payload": "Streaming stopped",
    "timestamp": 1640995200
}
```

#### 4. 推流者加入房间 (`join`)

**发送消息**:
```json
{
    "type": "ffmpeg",
    "action": "join",
    "role": "publisher",
    "room_id": "room_001",
    "stream_key": "live_stream_001",
    "timestamp": 1640995200
}
```

**响应消息**:
```json
{
    "type": "publisher_joined",
    "room_id": "room_001",
    "stream_key": "live_stream_001",
    "payload": {
        "room_id": "room_001",
        "stream_key": "live_stream_001",
        "status": "joined",
        "message": "Publisher successfully joined the room"
    },
    "timestamp": 1640995200
}
```

#### 5. 推流者准备就绪 (`ready`)

**发送消息**:
```json
{
    "type": "ffmpeg",
    "action": "ready",
    "role": "publisher",
    "room_id": "room_001",
    "stream_key": "live_stream_001",
    "timestamp": 1640995200
}
```

**响应消息**:
```json
{
    "type": "publisher_ready",
    "room_id": "room_001",
    "stream_key": "live_stream_001",
    "payload": {
        "room_id": "room_001",
        "stream_key": "live_stream_001",
        "status": "ready",
        "message": "Publisher is ready to stream"
    },
    "timestamp": 1640995200
}
```

#### 6. 推流者离开房间 (`leave`)

**发送消息**:
```json
{
    "type": "ffmpeg",
    "action": "leave",
    "role": "publisher",
    "room_id": "room_001",
    "stream_key": "live_stream_001",
    "timestamp": 1640995200
}
```

**响应消息**:
```json
{
    "type": "publisher_left",
    "room_id": "room_001",
    "stream_key": "live_stream_001",
    "payload": {
        "room_id": "room_001",
        "stream_key": "live_stream_001",
        "status": "left",
        "message": "Publisher successfully left the room"
    },
    "timestamp": 1640995200
}
```

#### 7. 心跳检测 (`ping`)

**发送消息**:
```json
{
    "type": "ffmpeg",
    "action": "ping",
    "timestamp": 1640995200
}
```

**响应消息**:
```json
{
    "type": "pong",
    "timestamp": 1640995200
}
```

### 二进制消息处理

推流端发送的二进制消息（音视频数据）会被：

1. **广播给所有观看者**: 实时转发给房间内的所有观看者
2. **推流到OSSRS服务器**: 通过 `streamService.PushData()` 推送到RTMP服务器

**处理流程**:
```go
// 将音视频数据广播给所有观看者
h.broadcastToViewers(room.RoomID, message)

// 推流到OSSRS服务器
h.streamService.PushData(room.StreamKey, message)
```

## 观看端消息

### 1. 心跳消息

**接收消息**:
```json
{
    "type": "heartbeat",
    "payload": 1640995200,
    "timestamp": 1640995200
}
```

**说明**: 每30秒发送一次，用于保持连接活跃

### 2. 推流状态通知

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

### 3. 推流者状态通知

#### 推流者加入
```json
{
    "type": "publisher_status",
    "room_id": "room_001",
    "stream_key": "live_stream_001",
    "payload": {
        "action": "join",
        "room_id": "room_001",
        "stream_key": "live_stream_001",
        "status": "publisher_joined"
    },
    "timestamp": 1640995200
}
```

#### 推流者准备就绪
```json
{
    "type": "publisher_status",
    "room_id": "room_001",
    "stream_key": "live_stream_001",
    "payload": {
        "action": "ready",
        "room_id": "room_001",
        "stream_key": "live_stream_001",
        "status": "ready",
        "message": "Publisher is ready to stream"
    },
    "timestamp": 1640995200
}
```

#### 推流者离开
```json
{
    "type": "publisher_status",
    "room_id": "room_001",
    "stream_key": "live_stream_001",
    "payload": {
        "action": "leave",
        "room_id": "room_001",
        "stream_key": "live_stream_001",
        "status": "publisher_left"
    },
    "timestamp": 1640995200
}
```

### 4. 推流格式信息

```json
{
    "type": "stream_format_info",
    "stream_key": "live_stream_001",
    "payload": {
        "stream_key": "live_stream_001",
        "video_codec": "H.264",
        "audio_codec": "AAC",
        "video_bitrate": 2000,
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

## 核心功能特性

### 1. 连接管理

- **推流连接池**: 基于streamKey管理推流连接
- **观看连接管理**: 基于roomId管理观看者连接
- **自动清理**: 连接断开时自动清理相关资源

### 2. 实时广播

- **二进制数据转发**: 实时转发音视频数据给所有观看者
- **状态通知**: 推流状态变化时自动通知所有观看者
- **消息序列化**: 支持JSON和二进制消息的自动序列化

### 3. 推流格式管理

- **格式上报**: 支持客户端上报推流格式信息
- **格式存储**: 内存中存储推流格式信息
- **格式分发**: 将格式信息分发给相关观看者

### 4. 错误处理

- **连接验证**: 验证streamKey和roomId的有效性
- **错误响应**: 统一的错误消息格式
- **日志记录**: 详细的连接和操作日志

## 统计信息

### GetStats() 方法

返回当前处理器的统计信息：

```json
{
    "websocket_clients": 5,
    "viewer_rooms": 3,
    "total_viewers": 12,
    "stream_formats": 2,
    "timestamp": 1640995200
}
```

**字段说明**:
- `websocket_clients`: 当前推流连接数
- `viewer_rooms`: 有观看者的房间数
- `total_viewers`: 总观看者连接数
- `stream_formats`: 已记录的推流格式数
- `timestamp`: 统计时间戳

## 使用示例

### 前端推流连接示例

```javascript
// 建立推流连接
const streamKey = 'live_stream_001';
const ws = new WebSocket(`ws://localhost:8080/api/v1/live/ws/v2/publish/${streamKey}`);

ws.onopen = function() {
    console.log('推流连接已建立');
    
    // 发送初始化消息
    ws.send(JSON.stringify({
        type: 'ffmpeg',
        action: 'init',
        stream_key: streamKey,
        timestamp: Date.now()
    }));
};

ws.onmessage = function(event) {
    const message = JSON.parse(event.data);
    console.log('收到消息:', message);
    
    switch(message.type) {
        case 'stream-ready':
            // 开始推流
            ws.send(JSON.stringify({
                type: 'ffmpeg',
                action: 'start',
                stream_key: streamKey,
                timestamp: Date.now()
            }));
            break;
        case 'stream-started':
            console.log('推流已开始');
            break;
    }
};

// 发送音视频数据
function sendVideoData(videoData) {
    if (ws.readyState === WebSocket.OPEN) {
        ws.send(videoData); // 发送二进制数据
    }
}
```

### 前端观看连接示例

```javascript
// 建立观看连接
const roomId = 'room_001';
const ws = new WebSocket(`ws://localhost:8080/api/v1/live/ws/v2/watch/${roomId}`);

ws.onopen = function() {
    console.log('观看连接已建立');
};

ws.onmessage = function(event) {
    if (event.data instanceof Blob) {
        // 处理二进制音视频数据
        handleVideoData(event.data);
    } else {
        // 处理JSON消息
        const message = JSON.parse(event.data);
        console.log('收到消息:', message);
        
        switch(message.type) {
            case 'stream_started':
                console.log('直播已开始');
                break;
            case 'stream_stopped':
                console.log('直播已结束');
                break;
            case 'publisher_status':
                console.log('推流者状态变化:', message.payload);
                break;
        }
    }
};

function handleVideoData(videoBlob) {
    // 处理音视频数据，例如播放或录制
    const videoUrl = URL.createObjectURL(videoBlob);
    // 在video元素中播放
    document.getElementById('videoPlayer').src = videoUrl;
}
```

## 注意事项

1. **连接管理**: 确保在页面卸载时正确关闭WebSocket连接
2. **错误处理**: 实现重连机制处理网络异常
3. **心跳检测**: 定期发送ping消息保持连接活跃
4. **二进制数据**: 音视频数据通过二进制消息传输，确保数据完整性
5. **状态同步**: 推流状态变化会自动通知所有观看者，无需手动同步

## 更新日志

- **v2.0**: 重构为WebSocket v2版本，支持多种推流方式
- **v2.1**: 添加推流格式管理和状态通知功能
- **v2.2**: 优化连接管理和错误处理
- **v2.3**: 完善统计信息和监控功能

## 前端接口更新记录

### 2024-01-XX - 前端接口与后端API对齐更新

#### 主要更新内容

1. **WebSocket连接URL更新**
   - 从 `/api/v2/live/ws/publish/:streamKey` 更新为 `/api/v1/live/ws/v2/publish/:streamKey`
   - 默认端口从 8098 更新为 8080

2. **消息类型统一**
   - 所有推流相关消息类型统一为 `ffmpeg`
   - 移除了旧的 `publisher` 和 `stream` 类型

3. **消息处理流程重构**
   - 连接成功后自动发送 `init` 消息
   - 收到 `stream-ready` 后自动发送 `start` 消息
   - 添加了 `sendJoinRoomMessage()` 和 `sendStartStreamMessage()` 方法

4. **新增方法**
   - `sendJoinRoomMessage()`: 发送加入房间消息
   - `sendStartStreamMessage()`: 发送开始推流消息
   - `sendHeartbeat()`: 发送心跳消息（ping）
   - `leaveRoom()`: 发送离开房间消息

5. **消息格式标准化**
   - 所有消息都包含 `type`, `action`, `stream_key`, `timestamp` 等标准字段
   - 推流者相关消息包含 `role: 'publisher'` 字段
   - 房间相关消息包含 `room_id` 字段

6. **状态管理优化**
   - 简化了消息处理逻辑，移除了复杂的嵌套判断
   - 统一了状态变化通知机制
   - 优化了错误处理和重连逻辑

#### 兼容性说明

- 更新后的接口完全符合后端 WebSocket V2 Handler API 规范
- 保持了原有的功能特性，包括暂停/恢复、码率设置等
- 向后兼容，不影响现有使用方式

#### 使用建议

- 建议在推流开始前调用 `sendHeartbeat()` 保持连接活跃
- 在页面卸载前调用 `leaveRoom()` 正确离开房间
- 使用 `sendFormatMessage()` 上报推流格式信息（如果支持）

## 测试页面更新记录

### 2024-01-XX - ImprovedRealtimeRTMPStreamTest.vue 更新

#### 主要更新内容

1. **WebSocket URL 更新**
   - 默认端口从 8098 更新为 8080
   - 简化了 URL 构建逻辑，移除了不必要的推流类型判断

2. **推流流程优化**
   - 移除了复杂的 `wsTypeConfig` 配置
   - 简化了推流开始逻辑，现在完全依赖推流器的内部状态管理
   - 推流器会自动处理消息发送，无需手动配置

3. **新增功能按钮**
   - `发送心跳`: 手动发送心跳消息，用于测试连接状态
   - `离开房间`: 手动发送离开房间消息，用于测试房间管理

4. **心跳检测机制**
   - 自动心跳检测：推流开始后每30秒自动发送心跳
   - 心跳状态显示：在状态面板中显示心跳检测状态
   - 心跳管理：推流停止时自动停止心跳检测

5. **状态管理增强**
   - 心跳状态显示：显示心跳检测是否活跃
   - 更好的错误处理：在停止测试时自动发送离开房间消息
   - 资源清理优化：确保所有定时器和连接都被正确清理

6. **代码结构优化**
   - 移除了冗余的推流类型判断逻辑
   - 统一了消息发送方式，所有消息都通过推流器发送
   - 简化了配置设置，移除了不必要的 `setWsTypeConfig` 调用

#### 兼容性说明

- 更新后的测试页面完全兼容新的推流器接口
- 保持了原有的所有功能特性
- 新增功能都是可选的，不影响基本推流功能

#### 使用说明

1. **基本推流流程**：
   - 配置推流参数
   - 点击"开始测试"启动推流
   - 推流器会自动处理所有WebSocket消息

2. **心跳检测**：
   - 推流开始后自动启动心跳检测
   - 可以手动点击"发送心跳"测试连接
   - 状态面板显示心跳检测状态

3. **房间管理**：
   - 推流开始后自动加入房间
   - 可以手动点击"离开房间"测试
   - 停止测试时自动离开房间

4. **调试功能**：
   - 日志面板显示所有操作记录
   - 状态面板显示实时状态信息
   - 支持手动测试各种功能

## 推流状态管理修复记录

### 2024-01-XX - 推流状态管理问题修复

#### 问题描述

用户反馈显示"推流已开始"但实际上没有推流的问题。经过分析发现：

1. **状态混淆**：原来的代码中，`MediaRecorder.onstart` 事件触发时就会设置 `isStreaming = true`，但这只是录制开始，不是真正的推流开始
2. **逻辑错误**：推流状态应该在收到服务器的 `stream-started` 消息后才设置为 `true`
3. **用户体验差**：用户无法区分"录制开始"和"推流开始"两个不同的状态

#### 修复内容

1. **状态分离**：
   - 新增 `isRecording` 状态，用于跟踪 MediaRecorder 的录制状态
   - `isStreaming` 状态只在收到服务器确认后才设置为 `true`
   - 两个状态独立管理，避免混淆

2. **事件处理优化**：
   - `MediaRecorder.onstart`：只设置录制状态，不设置推流状态
   - `MediaRecorder.onstop`：同时重置录制和推流状态
   - WebSocket `stream-started` 消息：设置推流状态为 `true`

3. **状态检查方法**：
   - `isCurrentlyStreaming()`：检查是否正在推流
   - `isCurrentlyRecording()`：检查是否正在录制
   - `isCurrentlyPaused()`：检查是否已暂停

4. **测试页面增强**：
   - 状态面板显示录制状态和推流状态
   - 状态文本更清晰：区分"正在录制，等待推流确认"和"正在推流"
   - 状态颜色区分：录制中显示警告色，推流中显示成功色

#### 修复后的状态流程

1. **推流启动**：
   - 用户点击"开始测试"
   - MediaRecorder 开始录制 → `isRecording = true`
   - 状态显示："正在录制，等待推流确认"（警告色）
   - 发送 `ready` 消息给服务器

2. **推流确认**：
   - 收到服务器 `stream-started` 消息
   - 设置 `isStreaming = true`
   - 状态显示："正在推流"（成功色）

3. **推流停止**：
   - 用户点击"停止测试"或收到 `stream-stopped` 消息
   - 重置所有状态：`isRecording = false`, `isStreaming = false`

#### 技术细节

- 使用 `setInterval` 定期检查 MediaRecorder 状态
- 状态变化时自动更新 UI 显示
- 组件卸载时自动清理定时器
- 保持向后兼容，不影响现有功能

#### 验证方法

1. 启动推流测试
2. 观察状态面板：
   - 应该先显示"正在录制，等待推流确认"（警告色）
   - 收到服务器确认后显示"正在推流"（成功色）
3. 检查控制台日志，确认状态变化顺序正确

#### 注意事项

- 推流状态现在完全依赖服务器确认
- 录制状态和推流状态是独立的
- 如果 WebSocket 连接失败，推流状态将保持为 `false`
- 建议在生产环境中添加超时机制，避免无限等待

## 实际推流功能修复记录

### 2024-01-XX - 实际推流功能缺失问题修复

#### 问题描述

用户反馈显示"推流已开始"但实际上没有实际推流的问题。经过深入分析发现：

1. **MediaRecorder 只是录制，没有推流**：`ondataavailable` 事件只是记录了数据块，但没有将数据发送到服务器
2. **WebSocket 消息只是控制消息**：发送的 `ready`、`start` 等消息只是控制指令，不是实际的音视频数据
3. **缺少实际的数据传输**：没有实现将录制的音视频数据通过 WebSocket 发送到服务器

#### 根本原因

原来的实现混淆了"录制"和"推流"的概念：
- **录制**：MediaRecorder 在浏览器端录制音视频数据
- **推流**：将录制的数据发送到服务器，再由服务器推流到 RTMP 服务器

#### 修复内容

1. **添加音视频数据传输功能**：
   - 新增 `sendVideoData()` 方法，处理音视频数据的发送
   - 在 `ondataavailable` 事件中调用 `sendVideoData()` 发送数据
   - 将 Blob 数据转换为 ArrayBuffer 通过 WebSocket 发送

2. **完善状态管理**：
   - 新增 `isRecording` 状态，独立于 `isStreaming` 状态
   - `isRecording`：MediaRecorder 录制状态
   - `isStreaming`：服务器推流确认状态

3. **数据发送逻辑**：
   - 录制开始后立即开始发送音视频数据
   - 不等待服务器确认，确保数据连续性
   - 服务器确认后继续发送，未确认时也发送（避免数据丢失）

#### 修复后的数据流程

1. **录制开始**：
   - MediaRecorder 开始录制 → `isRecording = true`
   - 开始生成音视频数据块

2. **数据发送**：
   - `ondataavailable` 事件触发
   - 调用 `sendVideoData()` 发送数据到服务器
   - 数据通过 WebSocket 二进制消息传输

3. **推流确认**：
   - 收到服务器 `stream-started` 消息
   - 设置 `isStreaming = true`
   - 继续发送音视频数据

4. **推流停止**：
   - 收到 `stream-stopped` 消息或手动停止
   - 重置所有状态：`isRecording = false`, `isStreaming = false`

#### 技术实现细节

1. **数据转换**：
   ```typescript
   const reader = new FileReader();
   reader.onload = () => {
     if (reader.result instanceof ArrayBuffer) {
       this.ws!.send(reader.result); // 发送二进制数据
     }
   };
   reader.readAsArrayBuffer(videoData);
   ```

2. **状态检查**：
   ```typescript
   if (!this.isRecording) {
     console.warn('录制未开始，跳过音视频数据发送');
     return;
   }
   ```

3. **数据发送时机**：
   - 录制开始后立即发送
   - 不依赖服务器推流状态
   - 确保数据连续性

#### 验证方法

1. **启动推流测试**：
   - 观察控制台日志，应该看到"收到媒体数据块"和"音视频数据已发送到服务器"
   - 状态面板显示"正在录制，等待推流确认"

2. **检查网络面板**：
   - WebSocket 连接应该发送二进制数据
   - 数据大小应该与录制的音视频数据匹配

3. **服务器端验证**：
   - 服务器应该收到音视频数据
   - 数据应该被推流到 RTMP 服务器

#### 注意事项

1. **数据连续性**：即使服务器未确认推流，数据也会继续发送，避免丢失
2. **带宽使用**：音视频数据会持续占用带宽，确保网络稳定
3. **服务器处理**：服务器需要能够处理二进制音视频数据
4. **错误处理**：网络异常时会有相应的错误日志

#### 性能优化建议

1. **数据块大小**：调整 `chunkInterval` 平衡延迟和性能
2. **编码格式**：选择浏览器支持的高效编码格式
3. **网络监控**：监控 WebSocket 连接状态和数据发送情况
4. **错误重试**：实现数据发送失败的重试机制
