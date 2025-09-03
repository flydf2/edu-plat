# WebSocket v2 推流格式上报功能文档

## 概述

本文档描述了WebSocket v2处理器中新增的推流格式上报功能，允许前端在推流之前上报音视频流的格式信息，帮助服务端更好地处理流媒体数据。

## 功能特性

### 1. **推流格式信息上报**
- 支持上报视频编码格式（H.264、H.265、VP8、VP9等）
- 支持上报音频编码格式（AAC、MP3、Opus等）
- 支持上报码率、分辨率、帧率等参数
- 支持上报容器格式信息

### 2. **实时格式信息管理**
- 自动存储和管理推流格式信息
- 支持查询特定流的格式信息
- 支持获取所有流的格式统计

### 3. **格式信息广播**
- 自动向观看者广播格式更新信息
- 支持实时格式变更通知

## 数据结构

### StreamFormat 结构体

```go
type StreamFormat struct {
    StreamKey     string `json:"stream_key"`     // 流密钥
    VideoCodec    string `json:"video_codec"`    // 视频编码格式
    AudioCodec    string `json:"audio_codec"`    // 音频编码格式
    VideoBitrate  int    `json:"video_bitrate"`  // 视频码率 (kbps)
    AudioBitrate  int    `json:"audio_bitrate"`  // 音频码率 (kbps)
    VideoWidth    int    `json:"video_width"`    // 视频宽度
    VideoHeight   int    `json:"video_height"`   // 视频高度
    FrameRate     int    `json:"frame_rate"`     // 帧率 (fps)
    SampleRate    int    `json:"sample_rate"`    // 音频采样率 (Hz)
    Channels      int    `json:"channels"`       // 音频声道数
    Container     string `json:"container"`      // 容器格式
    ReportedAt    int64  `json:"reported_at"`    // 上报时间戳
}
```

### WebSocketV2Message 扩展字段

```go
type WebSocketV2Message struct {
    // ... 原有字段 ...
    
    // 推流格式相关字段
    VideoCodec    string `json:"video_codec,omitempty"`    // 视频编码格式
    AudioCodec    string `json:"audio_codec,omitempty"`    // 音频编码格式
    VideoBitrate  int    `json:"video_bitrate,omitempty"`  // 视频码率
    AudioBitrate  int    `json:"audio_bitrate,omitempty"`  // 音频码率
    VideoWidth    int    `json:"video_width,omitempty"`    // 视频宽度
    VideoHeight   int    `json:"video_height,omitempty"`   // 视频高度
    FrameRate     int    `json:"frame_rate,omitempty"`     // 帧率
    SampleRate    int    `json:"sample_rate,omitempty"`    // 音频采样率
    Channels      int    `json:"channels,omitempty"`       // 音频声道数
    Container     string `json:"container,omitempty"`      // 容器格式
}
```

## 消息格式

### 1. 推流格式上报消息

#### 发送格式上报
```json
{
    "type": "stream_format",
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
    "container": "MP4"
}
```

#### 成功响应
```json
{
    "type": "stream_format_reported",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "payload": "Stream format reported successfully",
    "timestamp": 1640995200
}
```

#### 格式更新广播（给观看者）
```json
{
    "type": "stream_format_updated",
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

### 2. 错误消息

#### 缺少必要字段
```json
{
    "type": "error",
    "payload": "Stream key is required for format report",
    "timestamp": 1640995200
}
```

## 使用流程

### 1. **前端推流格式上报流程**

```javascript
// 1. 建立WebSocket连接
const ws = new WebSocket('ws://localhost:8080/api/v1/live/ws/publish/streamKey');

// 2. 连接成功后上报格式信息
ws.onopen = () => {
    const formatMessage = {
        type: 'stream_format',
        stream_key: 'streamKey',
        video_codec: 'H.264',
        audio_codec: 'AAC',
        video_bitrate: 2500,
        audio_bitrate: 128,
        video_width: 1920,
        video_height: 1080,
        frame_rate: 30,
        sample_rate: 44100,
        channels: 2,
        container: 'MP4'
    };
    
    ws.send(JSON.stringify(formatMessage));
};

// 3. 处理响应
ws.onmessage = (event) => {
    const message = JSON.parse(event.data);
    
    if (message.type === 'stream_format_reported') {
        console.log('格式上报成功，可以开始推流');
        // 开始推流...
    }
};
```

### 2. **观看者接收格式信息流程**

```javascript
// 1. 建立观看连接
const ws = new WebSocket('ws://localhost:8080/api/v1/live/ws/watch/roomId');

// 2. 接收格式更新信息
ws.onmessage = (event) => {
    const message = JSON.parse(event.data);
    
    if (message.type === 'stream_format_updated') {
        const format = message.payload;
        console.log('推流格式更新:', format);
        
        // 根据格式信息配置播放器
        configurePlayer(format);
    }
};

function configurePlayer(format) {
    // 根据格式信息配置播放器参数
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

## API接口

### 1. **获取特定流格式信息**

```go
func (h *WebSocketV2Handler) GetStreamFormat(streamKey string) *StreamFormat
```

**参数：**
- `streamKey`: 流密钥

**返回值：**
- `*StreamFormat`: 推流格式信息，如果不存在则返回nil

### 2. **获取所有流格式信息**

```go
func (h *WebSocketV2Handler) GetAllStreamFormats() map[string]*StreamFormat
```

**返回值：**
- `map[string]*StreamFormat`: 所有流的格式信息映射

### 3. **获取统计信息**

```go
func (h *WebSocketV2Handler) GetStats() map[string]interface{}
```

**返回值：**
```json
{
    "websocket_clients": 5,
    "rtmp_streams": 2,
    "webrtc_streams": 1,
    "viewer_rooms": 3,
    "total_viewers": 15,
    "stream_formats": 3,
    "timestamp": 1640995200
}
```

## 测试示例

### 使用测试脚本

```bash
# 安装依赖
npm install ws

# 运行测试
node test-stream-format.js
```

### 测试脚本内容

```javascript
const WebSocket = require('ws');

const ws = new WebSocket('ws://localhost:8080/api/v1/live/ws/publish/streamKey');

ws.on('open', () => {
    const formatMessage = {
        type: 'stream_format',
        stream_key: 'streamKey',
        video_codec: 'H.264',
        audio_codec: 'AAC',
        video_bitrate: 2500,
        audio_bitrate: 128,
        video_width: 1920,
        video_height: 1080,
        frame_rate: 30,
        sample_rate: 44100,
        channels: 2,
        container: 'MP4'
    };
    
    ws.send(JSON.stringify(formatMessage));
});

ws.on('message', (data) => {
    const message = JSON.parse(data.toString());
    console.log('收到消息:', message);
});
```

## 应用场景

### 1. **自适应播放器配置**
- 根据上报的格式信息自动配置播放器
- 支持不同编码格式的自动切换
- 优化播放性能和兼容性

### 2. **流媒体质量监控**
- 实时监控推流质量参数
- 支持码率、分辨率等参数的动态调整
- 提供流媒体质量统计和分析

### 3. **多格式流处理**
- 支持多种编码格式的混合推流
- 根据格式信息选择最佳处理策略
- 优化转码和分发流程

### 4. **前端播放器优化**
- 根据格式信息预加载合适的解码器
- 优化播放器初始化参数
- 提供更好的用户体验

## 注意事项

### 1. **字段验证**
- `stream_key` 是必填字段
- 数值字段应该为正数
- 编码格式字段应该使用标准名称

### 2. **性能考虑**
- 格式信息会占用内存，建议定期清理
- 大量并发推流时注意内存使用
- 考虑添加格式信息的过期机制

### 3. **错误处理**
- 前端应该处理格式上报失败的情况
- 服务端会记录详细的错误日志
- 建议实现重试机制

## 总结

推流格式上报功能为WebSocket v2处理器提供了强大的流媒体格式管理能力，使前端和服务端能够更好地协作处理不同类型的音视频流。通过这个功能，系统可以：

1. **提高兼容性** - 支持多种编码格式和容器格式
2. **优化性能** - 根据格式信息优化处理流程
3. **增强监控** - 实时监控推流质量和参数
4. **改善体验** - 为观看者提供更好的播放体验

这个功能特别适合需要处理多种格式流媒体的直播平台和视频应用。
