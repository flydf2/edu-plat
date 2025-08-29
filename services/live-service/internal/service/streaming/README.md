# 统一推流服务 (Unified Streaming Service)

## 概述

统一推流服务是一个简化的推流管理服务，它整合了原有的FFmpeg、RTMP、WebRTC三个独立服务，通过OSSRS channel包提供统一的推流接口。

## 架构设计

### 原有架构问题
- **代码重复**：三个服务文件有大量重复代码
- **维护困难**：需要维护多个相似的服务实现
- **接口不一致**：不同服务的API设计不统一
- **资源浪费**：每个服务都有独立的连接管理

### 新架构优势
- **统一接口**：所有推流类型使用相同的API
- **代码复用**：基于OSSRS channel包的Provider实现
- **配置灵活**：通过配置参数选择推流类型
- **资源统一**：统一的Provider管理和状态监控

## 核心组件

### 1. StreamService 接口
```go
type StreamService interface {
    // 推流管理
    StartStream(streamKey string, providerType string, config map[string]interface{}) error
    StopStream(streamKey string) error
    RestartStream(streamKey string) error
    
    // 数据推送
    PushData(streamKey string, data []byte) error
    PushFrame(streamKey string, frame *ossrs.StreamFrame) error
    
    // 状态查询
    GetStreamStatus(streamKey string) (ossrs.StreamingStatus, bool)
    GetAllStreamStatus() map[string]ossrs.StreamingStatus
    GetProviderInfo(streamKey string) (map[string]interface{}, bool)
    
    // 统计信息
    GetStats() map[string]interface{}
    GetProviderStats(streamKey string) (map[string]interface{}, bool)
    
    // 资源管理
    Close() error
    RemoveProvider(streamKey string) error
}
```

### 2. 支持的推流类型
- **ffmpeg**: FFmpeg命令行推流
- **ffmpeg_goav**: FFmpeg+goav库推流
- **rtmp**: RTMP协议推流
- **webrtc**: WebRTC协议推流

## 使用方法

### 基本使用
```go
// 创建服务
logger, _ := zap.NewDevelopment()
StreamService := NewStreamService(logger)

// 启动FFmpeg推流
ffmpegConfig := map[string]interface{}{
    "input_source": "testsrc",
    "video_codec":  "libx264",
    "resolution":   "1280x720",
    "bitrate":      "2000k",
    "frame_rate":   "30",
}

err := StreamService.StartStream("test_stream", "ffmpeg", ffmpegConfig)

// 推送数据
err = StreamService.PushData("test_stream", data)

// 停止推流
err = StreamService.StopStream("test_stream")

// 关闭服务
err = StreamService.Close()
```

### 配置参数

#### FFmpeg配置
```go
ffmpegConfig := map[string]interface{}{
    "input_source":      "testsrc",        // 输入源: testsrc, file, rtmp
    "input_file":        "/path/to/file",  // 文件路径 (file模式)
    "input_url":         "rtmp://...",     // RTMP URL (rtmp模式)
    "video_codec":       "libx264",        // 视频编码器
    "audio_codec":       "aac",            // 音频编码器
    "resolution":        "1280x720",       // 分辨率
    "bitrate":           "2000k",          // 视频码率
    "frame_rate":        "30",             // 帧率
    "duration":          0,                // 推流时长 (0=无限)
    "preset":            "ultrafast",      // 编码预设
    "tune":              "zerolatency",    // 编码调优
    "audio_bitrate":     "128k",           // 音频码率
    "keyframe_interval": "60",             // 关键帧间隔
}
```

#### WebRTC配置
```go
webrtcConfig := map[string]interface{}{
    "ice_servers":      []string{"stun:stun.l.google.com:19302"},
    "data_channel_id":  1,
    "max_data_size":    65536,
    "enable_reliable":  true,
    "enable_ordered":   true,
    "max_retransmits": 3,
    "priority":         "normal",
}
```

#### RTMP配置
```go
rtmpConfig := map[string]interface{}{
    "rtmp_url": "rtmp://localhost:1935/live/stream",
}
```

## 状态管理

### 推流状态
- **stopped**: 已停止
- **starting**: 启动中
- **running**: 运行中
- **stopping**: 停止中
- **error**: 错误状态
- **connecting**: 连接中

### 状态查询
```go
// 获取单个流状态
status, exists := StreamService.GetStreamStatus("stream_key")

// 获取所有流状态
allStatus := StreamService.GetAllStreamStatus()

// 获取Provider信息
providerInfo, exists := StreamService.GetProviderInfo("stream_key")
```

## 统计信息

### 基础统计
- **total_providers**: 总Provider数量
- **timestamp**: 统计时间戳
- **providers**: 各Provider详细信息

### 状态统计
- **running**: 运行中的Provider数量
- **stopped**: 已停止的Provider数量
- **error**: 错误状态的Provider数量
- **connecting**: 连接中的Provider数量

### 获取统计
```go
// 获取总体统计
stats := StreamService.GetStats()

// 获取特定Provider统计
providerStats, exists := StreamService.GetProviderStats("stream_key")
```

## 错误处理

### 常见错误
- **推流已在进行中**: 重复启动同一streamKey
- **推流不存在**: 操作不存在的推流
- **不支持的推流类型**: 传入无效的providerType
- **初始化失败**: Provider初始化错误
- **启动失败**: Provider启动错误

### 错误处理示例
```go
err := StreamService.StartStream("test", "invalid_type", config)
if err != nil {
    switch {
    case strings.Contains(err.Error(), "不支持的推流类型"):
        // 处理类型错误
    case strings.Contains(err.Error(), "推流已在进行中"):
        // 处理重复启动
    default:
        // 处理其他错误
    }
}
```

## 资源管理

### 生命周期
1. **创建服务**: `NewStreamService()`
2. **启动推流**: `StartStream()`
3. **推送数据**: `PushData()` / `PushFrame()`
4. **停止推流**: `StopStream()`
5. **移除Provider**: `RemoveProvider()`
6. **关闭服务**: `Close()`

### 资源清理
```go
// 停止所有推流
for streamKey := range allStatus {
    StreamService.StopStream(streamKey)
}

// 移除所有Provider
for streamKey := range allStatus {
    StreamService.RemoveProvider(streamKey)
}

// 关闭服务
StreamService.Close()
```

## 性能优化

### 批量操作
```go
// 批量启动
streamKeys := []string{"stream_1", "stream_2", "stream_3"}
for _, streamKey := range streamKeys {
    StreamService.StartStream(streamKey, "ffmpeg", config)
}

// 批量推送
for _, streamKey := range streamKeys {
    StreamService.PushData(streamKey, data)
}
```

### 配置优化
```go
// 低延迟配置
lowLatencyConfig := map[string]interface{}{
    "preset": "ultrafast",
    "tune":   "zerolatency",
    "frame_rate": "60",
}

// 高质量配置
highQualityConfig := map[string]interface{}{
    "preset": "slow",
    "tune":   "film",
    "bitrate": "5000k",
}
```

## 监控和调试

### 日志记录
- 推流启动/停止日志
- 数据推送日志
- 错误和警告日志
- 性能指标日志

### 健康检查
```go
// 检查Provider状态
status, exists := StreamService.GetStreamStatus("stream_key")
if exists && status.Status == "error" {
    // 处理错误状态
    err := StreamService.RestartStream("stream_key")
}
```

## 迁移指南

### 从旧服务迁移
1. **替换服务创建**:
   ```go
   // 旧方式
   ffmpegService := NewFFmpegStreamService(logger)
   rtmpService := NewRTMPStreamService(logger)
   webrtcService := NewWebRTCStreamService(logger)
   
   // 新方式
   StreamService := NewStreamService(logger)
   ```

2. **替换方法调用**:
   ```go
   // 旧方式
   ffmpegService.StartFFmpegStream(streamKey, config)
   rtmpService.StartRTMPStream(streamKey)
   
   // 新方式
   StreamService.StartStream(streamKey, "ffmpeg", config)
   StreamService.StartStream(streamKey, "rtmp", rtmpConfig)
   ```

3. **更新配置格式**:
   ```go
   // 旧方式: 直接传递FFmpegConfig结构体
   // 新方式: 传递map[string]interface{}配置
   ```

## 注意事项

1. **线程安全**: 所有方法都是线程安全的
2. **资源管理**: 必须调用Close()方法清理资源
3. **错误处理**: 所有操作都应该检查错误返回值
4. **配置验证**: 配置参数会在Provider初始化时验证
5. **状态同步**: 状态查询可能有一定延迟

## 扩展性

### 添加新的推流类型
1. 在OSSRS channel包中实现新的Provider
2. 在StartStream方法中添加新的case分支
3. 添加相应的配置解析函数

### 自定义配置
1. 扩展配置结构体
2. 添加配置验证逻辑
3. 实现配置转换函数
