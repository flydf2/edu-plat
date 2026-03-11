# Live Service WebSocket API 接口文档

## 概述
本文档描述了Live Service微服务的所有WebSocket API接口，包括WebSocket v1和v2版本，以及各种推流方式（RTMP、WebRTC、FFmpeg、FFmpeg-Goav）的详细说明。

## 基础信息
- **协议**: WebSocket
- **版本**: v1, v2
- **基础路径**: `/api/v1/live/ws`, `/api/v2/live/ws`
- **消息格式**: JSON
- **编码**: UTF-8

## WebSocket v1 接口

### 1. 推流WebSocket端点

#### 1.1 推流连接
- **路径**: `GET /api/v1/live/ws/publish/:streamKey`
- **描述**: 建立推流WebSocket连接
- **参数**:
  - `streamKey`: 流密钥，用于标识推流
- **用途**: 用于接收推流数据并转发到流媒体服务器

#### 1.2 观看WebSocket端点
- **路径**: `GET /api/v1/live/ws/watch/:roomId`
- **描述**: 建立观看WebSocket连接
- **参数**:
  - `roomId`: 直播间ID
- **用途**: 用于向观众推送直播流数据

### 2. WebSocket v1 消息格式

#### 2.1 基础消息结构
```json
{
  "type": "消息类型",
  "payload": "消息内容",
  "timestamp": 1234567890
}
```

#### 2.2 支持的消息类型
- `stream_data`: 流数据
- `control`: 控制命令
- `status`: 状态信息
- `error`: 错误信息

## WebSocket v2 接口

### 1. 连接端点
- **路径**: `/api/v2/live/ws`
- **描述**: WebSocket v2版本的统一连接端点
- **特点**: 支持多种推流方式，统一的连接管理

### 2. WebSocket v2 消息格式

#### 2.1 基础消息结构
```json
{
  "type": "推流类型",
  "stream_key": "流密钥",
  "action": "操作类型",
  "role": "角色",
  "payload": "消息内容",
  "timestamp": 1234567890
}
```

#### 2.2 推流类型 (type)
- `rtmp`: RTMP推流
- `webrtc`: WebRTC推流
- `ffmpeg`: FFmpeg推流
- `ffmpeg_goav`: FFmpeg-Goav推流

#### 2.3 操作类型 (action)
- `start`: 开始推流
- `offer`: WebRTC offer
- `stop`: 停止推流
- `ping`: 心跳检测
- `pong`: 心跳响应
- `stream_format`: 流格式信息
- `join`: 加入房间
- `ready`: 准备就绪
- `leave`: 离开房间
- `init`: 初始化

#### 2.4 角色 (role)
- `publisher`: 推流者
- `viewer`: 观看者

### 3. 推流方式详解

#### 3.1 RTMP推流

##### 3.1.1 开始RTMP推流
```json
{
  "type": "rtmp",
  "stream_key": "room_123_stream",
  "action": "start",
  "role": "publisher",
  "rtmp_url": "rtmp://localhost:1935/live",
  "timestamp": 1234567890
}
```

##### 3.1.2 RTMP推流状态
- **连接建立**: 建立与SRS服务器的RTMP连接
- **流数据转发**: 接收WebSocket数据并转发到RTMP流
- **连接管理**: 自动重连、错误处理

#### 3.2 WebRTC推流

##### 3.2.1 开始WebRTC推流
```json
{
  "type": "webrtc",
  "stream_key": "room_123_stream",
  "action": "start",
  "role": "publisher",
  "webrtc_port": "8080",
  "timestamp": 1234567890
}
```

##### 3.2.2 WebRTC Offer处理
```json
{
  "type": "webrtc",
  "stream_key": "room_123_stream",
  "action": "offer",
  "role": "publisher",
  "sdp": "WebRTC SDP offer内容",
  "timestamp": 1234567890
}
```

##### 3.2.3 WebRTC数据通道 (Data Channel)
- **数据通道ID**: 可配置的数据通道标识符
- **默认ID**: 1
- **用途**: 用于传输控制信息和元数据
- **状态管理**: 连接状态监控和错误处理

#### 3.3 FFmpeg推流

##### 3.3.1 开始FFmpeg推流
```json
{
  "type": "ffmpeg",
  "stream_key": "room_123_stream",
  "action": "start",
  "role": "publisher",
  "timestamp": 1234567890
}
```

##### 3.3.2 FFmpeg配置参数
- **视频编码**: H.264, H.265, VP8, VP9等
- **音频编码**: AAC, MP3, Opus等
- **分辨率**: 可配置的视频分辨率
- **码率**: 视频和音频码率设置
- **帧率**: 视频帧率控制

#### 3.4 FFmpeg-Goav推流

##### 3.4.1 开始FFmpeg-Goav推流
```json
{
  "type": "ffmpeg_goav",
  "stream_key": "room_123_stream",
  "action": "start",
  "role": "publisher",
  "timestamp": 1234567890
}
```

##### 3.4.2 Goav特性
- **Go语言原生**: 基于Go语言的音视频处理库
- **性能优化**: 针对Go语言优化的音视频处理
- **配置转换**: 自动从FFmpeg配置转换为Goav配置

### 4. Channel 使用详解

#### 4.1 Channel包结构

##### 4.1.1 核心Provider接口
```go
type Provider interface {
    Start() error
    Stop() error
    GetStats() map[string]interface{}
    IsConnected() bool
}
```

##### 4.1.2 Provider类型
- **RTMPProvider**: RTMP推流提供者
- **WebRTCProvider**: WebRTC推流提供者
- **FFmpegProvider**: FFmpeg推流提供者
- **FFmpegGoavProvider**: FFmpeg-Goav推流提供者
- **RedisStreamProvider**: Redis流推流提供者

#### 4.2 RTMP Channel使用

##### 4.2.1 创建RTMP Provider
```go
ossrsConfig := &channel.OSSRSConfig{
    ServerURL: "rtmp://localhost:1935/live",
    AppName:   "live",
    StreamKey: "test_stream",
}

rtmpProvider := channel.NewRTMPProvider("test_stream", ossrsConfig, logger)
```

##### 4.2.2 RTMP数据通道
- **数据通道**: 用于传输流数据
- **缓冲区管理**: 可配置的缓冲区大小
- **流控制**: 自动流量控制

#### 4.3 WebRTC Channel使用

##### 4.3.1 创建WebRTC Provider
```go
webrtcConfig := &channel.WebRTCConfig{
    DataChannelID: 1,
    // 其他配置...
}

webrtcProvider := channel.NewWebRTCProvider("test_stream", ossrsConfig, webrtcConfig, logger)
```

##### 4.3.2 WebRTC数据通道管理
- **数据通道创建**: 自动创建和管理数据通道
- **状态监控**: 实时监控数据通道状态
- **错误处理**: 自动重连和错误恢复
- **数据传输**: 支持二进制和文本数据传输

##### 4.3.3 数据通道事件处理
```go
// 数据通道打开事件
dataChannel.OnOpen(func() {
    logger.Info("数据通道已打开")
})

// 数据通道关闭事件
dataChannel.OnClose(func() {
    logger.Info("数据通道已关闭")
})

// 数据通道错误事件
dataChannel.OnError(func(err error) {
    logger.Error("数据通道错误", zap.Error(err))
})
```

#### 4.4 FFmpeg Channel使用

##### 4.4.1 创建FFmpeg Provider
```go
ffmpegConfig := &channel.FFmpegConfig{
    VideoCodec:   "libx264",
    AudioCodec:   "aac",
    VideoBitrate: 2000,
    AudioBitrate: 128,
    VideoWidth:   1920,
    VideoHeight:  1080,
    FrameRate:    30,
    SampleRate:   44100,
    Channels:     2,
}

ffmpegProvider := channel.NewFFmpegProvider("test_stream", ossrsConfig, ffmpegConfig, logger)
```

##### 4.4.2 FFmpeg流处理
- **视频编码**: 支持多种视频编码格式
- **音频编码**: 支持多种音频编码格式
- **质量控制**: 可配置的码率和分辨率
- **格式转换**: 自动格式转换和优化

#### 4.5 FFmpeg-Goav Channel使用

##### 4.5.1 创建FFmpeg-Goav Provider
```go
// 从FFmpeg配置转换为Goav配置
goavConfig := channel.ConvertFFmpegConfigToGoav(ffmpegConfig)

goavProvider := channel.NewFFmpegGoavProvider("test_stream", ossrsConfig, goavConfig, logger)
```

##### 4.5.2 Goav特性
- **Go语言原生**: 无需外部FFmpeg依赖
- **性能优化**: 针对Go语言优化的处理流程
- **配置兼容**: 与FFmpeg配置完全兼容

#### 4.6 Redis Stream Channel使用

##### 4.6.1 创建Redis Stream Provider
```go
redisConfig := map[string]interface{}{
    "stream_key": "test_stream",
    "max_length": 1000,
    // 其他配置...
}

redisProvider := channel.NewRedisStreamProvider("test_stream", ossrsConfig, redisClient, redisConfig, logger)
```

##### 4.6.2 Redis流特性
- **流式存储**: 基于Redis Stream的数据存储
- **持久化**: 支持数据持久化和恢复
- **分布式**: 支持分布式部署和扩展

### 5. 流格式信息

#### 5.1 流格式上报
```json
{
  "type": "ffmpeg",
  "stream_key": "room_123_stream",
  "action": "stream_format",
  "role": "publisher",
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
  "reported_at": 1234567890
}
```

#### 5.2 流格式字段说明
- **video_codec**: 视频编码格式
- **audio_codec**: 音频编码格式
- **video_bitrate**: 视频码率 (kbps)
- **audio_bitrate**: 音频码率 (kbps)
- **video_width**: 视频宽度
- **video_height**: 视频高度
- **frame_rate**: 帧率 (fps)
- **sample_rate**: 音频采样率 (Hz)
- **channels**: 音频声道数
- **container**: 容器格式

### 6. 连接管理

#### 6.1 连接状态监控
- **连接计数**: 实时监控连接数量
- **状态跟踪**: 跟踪每个连接的状态
- **自动清理**: 自动清理断开的连接

#### 6.2 观看者连接管理
- **房间分组**: 按房间ID分组管理观看者连接
- **连接标识**: 每个连接都有唯一标识符
- **状态同步**: 实时同步观看者状态

### 7. 错误处理

#### 7.1 常见错误类型
- **连接错误**: WebSocket连接失败
- **认证错误**: 流密钥验证失败
- **格式错误**: 流格式不支持
- **网络错误**: 网络连接问题

#### 7.2 错误恢复机制
- **自动重连**: 连接断开时自动重连
- **错误重试**: 操作失败时自动重试
- **降级处理**: 支持降级到备用方案

### 8. 性能优化

#### 8.1 连接池管理
- **连接复用**: 复用现有连接
- **负载均衡**: 自动负载均衡
- **资源控制**: 控制并发连接数量

#### 8.2 数据处理优化
- **缓冲区管理**: 优化缓冲区大小
- **批量处理**: 支持批量数据处理
- **异步处理**: 异步处理提高性能

## 使用示例

### 1. 建立WebSocket连接
```javascript
const ws = new WebSocket('ws://localhost:8080/api/v2/live/ws');

ws.onopen = function() {
    console.log('WebSocket连接已建立');
    
    // 开始RTMP推流
    ws.send(JSON.stringify({
        type: 'rtmp',
        stream_key: 'room_123_stream',
        action: 'start',
        role: 'publisher',
        rtmp_url: 'rtmp://localhost:1935/live',
        timestamp: Date.now()
    }));
};
```

### 2. 处理推流数据
```javascript
ws.onmessage = function(event) {
    const message = JSON.parse(event.data);
    
    if (message.action === 'ready') {
        console.log('推流准备就绪');
        // 开始发送流数据
    }
};
```

## 注意事项

1. **流密钥安全**: 确保流密钥的安全性，避免泄露
2. **连接限制**: 注意连接数量限制，避免资源耗尽
3. **错误处理**: 实现完善的错误处理和恢复机制
4. **性能监控**: 监控连接性能和资源使用情况
5. **安全认证**: 在生产环境中实现适当的认证机制
6. **数据格式**: 确保流数据格式的正确性和兼容性
