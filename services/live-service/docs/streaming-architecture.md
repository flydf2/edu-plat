# 推流架构重构说明

## 🎯 重构目标

将原有的硬编码推流逻辑重构为可扩展的抽象接口，支持多种推流方式：
- RTMP推流
- FFmpeg推流
- WebRTC推流
- 未来可扩展其他推流方式

## 🏗️ 架构设计

### 1. 接口抽象层

#### StreamingProvider 接口
```go
type StreamingProvider interface {
    // 基础方法
    GetProviderName() string
    GetStreamKey() string
    GetStatus() StreamingStatus
    GetStats() map[string]interface{}
    
    // 生命周期管理
    Initialize(config map[string]interface{}) error
    Start() error
    Stop() error
    Restart() error
    
    // 数据推流
    PushData(data []byte) error
    PushFrame(frame *StreamFrame) error
    
    // 连接管理
    IsConnected() bool
    Reconnect() error
    
    // 清理资源
    Close() error
}
```

#### StreamingManager 接口
```go
type StreamingManager interface {
    // 提供者管理
    AddProvider(provider StreamingProvider) error
    RemoveProvider(streamKey string) error
    GetProvider(streamKey string) (StreamingProvider, bool)
    GetAllProviders() map[string]StreamingProvider
    
    // 推流操作
    StartStream(streamKey string) error
    StopStream(streamKey string) error
    PushData(streamKey string, data []byte) error
    
    // 状态查询
    GetStreamStatus(streamKey string) (StreamingStatus, bool)
    GetAllStreamStatus() map[string]StreamingStatus
    
    // 统计信息
    GetStats() map[string]interface{}
    
    // 清理资源
    Close() error
}
```

### 2. 具体实现层

#### RTMPProvider
- 使用joy4库建立RTMP连接
- 支持自动重连和心跳检测
- 实时状态监控和统计

#### FFmpegProvider
- 通过exec启动FFmpeg进程
- 支持多种输入源（testsrc、文件等）
- 可配置编码参数（分辨率、码率、帧率等）

#### StreamingManagerImpl
- 管理多个推流提供者
- 提供统一的推流接口
- 支持动态添加/移除提供者

## 🔧 使用方法

### 1. 创建推流管理器

```go
// 创建推流管理器
streamingManager := NewStreamingManager(logger)

// 创建RTMP推流提供者
ossrsConfig := OSSRSConfig{
    ServerURL: "rtmp://localhost:1935",
    AppName:   "live",
    StreamKey: "test_stream",
    Timeout:   30,
}

rtmpProvider := NewRTMPProvider("test_stream", ossrsConfig, logger)
rtmpProvider.Initialize(map[string]interface{}{
    "server_url": "rtmp://localhost:1935",
    "app_name":   "live",
})

// 添加提供者到管理器
streamingManager.AddProvider(rtmpProvider)
```

### 2. 创建FFmpeg推流提供者

```go
// 创建FFmpeg配置
ffmpegConfig := FFmpegConfig{
    InputSource: "testsrc",
    VideoCodec:  "libx264",
    AudioCodec:  "aac",
    Resolution:  "1280x720",
    Bitrate:     "2000k",
    FrameRate:   "30",
    Duration:    0, // 无限推流
    Preset:      "ultrafast",
    Tune:        "zerolatency",
}

// 创建FFmpeg推流提供者
ffmpegProvider := NewFFmpegProvider("test_stream", ossrsConfig, ffmpegConfig, logger)
ffmpegProvider.Initialize(map[string]interface{}{
    "input_source": "testsrc",
    "video_codec":  "libx264",
    "resolution":   "1280x720",
})

// 添加提供者到管理器
streamingManager.AddProvider(ffmpegProvider)
```

### 3. 推流操作

```go
// 开始推流
err := streamingManager.StartStream("test_stream")
if err != nil {
    log.Printf("启动推流失败: %v", err)
}

// 推送数据（仅RTMP提供者支持）
err = streamingManager.PushData("test_stream", videoData)
if err != nil {
    log.Printf("推送数据失败: %v", err)
}

// 停止推流
err = streamingManager.StopStream("test_stream")
if err != nil {
    log.Printf("停止推流失败: %v", err)
}
```

### 4. 状态监控

```go
// 获取推流状态
status, exists := streamingManager.GetStreamStatus("test_stream")
if exists {
    log.Printf("推流状态: %s", status.Status)
    log.Printf("运行时间: %v", status.StartTime)
}

// 获取统计信息
stats := streamingManager.GetStats()
log.Printf("总提供者数量: %d", stats["total_providers"])
log.Printf("状态统计: %+v", stats["status_summary"])
```

## 📡 WebSocket集成

### 1. 消息类型

#### RTMP推流
```json
{
    "type": "rtmp_push",
    "action": "start",
    "stream_key": "test_stream",
    "payload": {
        "server_url": "rtmp://localhost:1935",
        "app_name": "live"
    }
}
```

#### FFmpeg推流
```json
{
    "type": "rtmp_ffmpeg_push",
    "action": "start",
    "stream_key": "test_stream",
    "payload": {
        "input_source": "testsrc",
        "video_codec": "libx264",
        "resolution": "1280x720",
        "bitrate": "2000k",
        "frame_rate": "30"
    }
}
```

### 2. 响应消息

#### 推流启动成功
```json
{
    "type": "rtmp_ffmpeg_push_started",
    "stream_key": "test_stream",
    "rtmp_url": "rtmp://localhost:1935/live/test_stream",
    "payload": {
        "rtmp_url": "rtmp://localhost:1935/live/test_stream",
        "config": {
            "input_source": "testsrc",
            "video_codec": "libx264",
            "resolution": "1280x720"
        }
    },
    "timestamp": 1693200000
}
```

#### 推流状态查询
```json
{
    "type": "rtmp_ffmpeg_status",
    "stream_key": "test_stream",
    "payload": {
        "status": "running",
        "start_time": "2025-08-28T14:00:00Z"
    },
    "timestamp": 1693200000
}
```

## 🔄 扩展新推流方式

### 1. 实现StreamingProvider接口

```go
type CustomProvider struct {
    // 实现所有必需的方法
}

func (p *CustomProvider) GetProviderName() string {
    return "custom"
}

func (p *CustomProvider) Start() error {
    // 实现启动逻辑
    return nil
}

// ... 实现其他方法
```

### 2. 注册到管理器

```go
customProvider := NewCustomProvider(streamKey, config, logger)
streamingManager.AddProvider(customProvider)
```

## 📊 监控和调试

### 1. 日志记录
- 每个提供者都有详细的日志记录
- 支持不同级别的日志（Info、Error、Debug）
- 包含关键操作的时间戳和上下文信息

### 2. 状态监控
- 实时推流状态
- 连接状态和重连次数
- 数据推送统计
- 错误信息和异常处理

### 3. 性能指标
- 推流延迟
- 数据吞吐量
- 连接稳定性
- 资源使用情况

## 🚀 优势特性

### 1. 可扩展性
- 插件式架构，易于添加新的推流方式
- 统一的接口规范，降低集成复杂度

### 2. 可维护性
- 清晰的职责分离
- 标准化的错误处理
- 完善的资源管理

### 3. 可观测性
- 详细的状态监控
- 丰富的统计信息
- 完整的操作日志

### 4. 稳定性
- 自动重连机制
- 优雅的错误处理
- 资源清理保护

## 🔮 未来规划

### 1. 更多推流协议
- HLS推流
- DASH推流
- WebSocket推流

### 2. 高级功能
- 推流录制
- 转码服务
- 负载均衡

### 3. 云原生支持
- Kubernetes部署
- 服务发现
- 配置管理

---

**架构版本**: v2.0.0  
**最后更新**: 2025-08-28  
**设计状态**: 已完成
