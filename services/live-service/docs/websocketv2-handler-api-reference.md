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
