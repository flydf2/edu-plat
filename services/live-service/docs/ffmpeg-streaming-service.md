# FFmpeg推流服务使用文档

## 概述

FFmpeg推流服务是一个基于Go语言实现的视频推流管理服务，支持多种输入源和编码格式，能够将视频流推送到RTMP服务器。

## 功能特性

- 支持多种输入源：测试源(testsrc)、文件(file)、RTMP流(rtmp)
- 支持多种视频编码器：libx264、h264_nvenc、libx265、vp8、vp9
- 支持多种音频编码器：aac、mp3、opus
- 实时进程监控和健康检查
- 推流统计信息收集
- 优雅的进程管理和资源清理

## 配置参数

### FFmpegConfig 结构体

```go
type FFmpegConfig struct {
    InputSource      string `json:"input_source"`       // 输入源 (testsrc, file, rtmp)
    InputFile        string `json:"input_file"`         // 文件输入路径
    InputURL         string `json:"input_url"`          // 输入URL (RTMP)
    VideoCodec       string `json:"video_codec"`        // 视频编码器
    AudioCodec       string `json:"audio_codec"`        // 音频编码器
    Resolution       string `json:"resolution"`         // 视频分辨率 (如 1280x720)
    Bitrate          string `json:"bitrate"`            // 视频码率 (如 2000k)
    FrameRate        string `json:"frame_rate"`         // 帧率 (如 30)
    Duration         int    `json:"duration"`           // 推流时长 (秒)，0表示无限
    Preset           string `json:"preset"`             // 视频编码预设
    Tune             string `json:"tune"`               // 视频编码调优
    AudioBitrate     string `json:"audio_bitrate"`      // 音频码率 (如 128k)
    KeyframeInterval string `json:"keyframe_interval"`  // 关键帧间隔 (如 60)
}
```

### 支持的编码器

#### 视频编码器
- `libx264`: H.264编码器（推荐）
- `h264_nvenc`: NVIDIA GPU加速H.264编码器
- `libx265`: H.265/HEVC编码器
- `vp8`: VP8编码器
- `vp9`: VP9编码器

#### 音频编码器
- `aac`: AAC编码器（推荐）
- `mp3`: MP3编码器
- `opus`: Opus编码器

#### 编码预设
- `ultrafast`: 最快编码（质量较低）
- `superfast`: 超快编码
- `veryfast`: 很快编码
- `faster`: 较快编码
- `fast`: 快速编码
- `medium`: 中等编码（默认）
- `slow`: 慢速编码
- `slower`: 更慢编码
- `veryslow`: 很慢编码
- `placebo`: 最慢编码（质量最高）

#### 编码调优
- `zerolatency`: 零延迟（推荐用于直播）
- `film`: 电影内容优化
- `animation`: 动画内容优化
- `grain`: 保留颗粒感
- `stillimage`: 静态图像优化
- `fastdecode`: 快速解码优化
- `fastencode`: 快速编码优化

## 使用示例

### 1. 创建服务实例

```go
import (
    "go.uber.org/zap"
    "github.com/edt-platform/service-edt-plat/services/live-service/internal/service/streaming"
)

// 创建logger
logger, err := zap.NewDevelopment()
if err != nil {
    log.Fatal(err)
}

// 创建FFmpeg推流服务
ffmpegService := streaming.NewFFmpegStreamingService(logger)
```

### 2. 测试源推流

```go
// 配置测试源推流
config := &streaming.FFmpegConfig{
    InputSource: "testsrc",
    VideoCodec:  "libx264",
    AudioCodec:  "aac",
    Resolution:  "1280x720",
    Bitrate:     "2000k",
    FrameRate:   "30",
    Duration:    60, // 60秒
    Preset:      "ultrafast",
    Tune:        "zerolatency",
}

// 启动推流
streamKey := "test_stream"
process, err := ffmpegService.StartFFmpegStream(streamKey, config)
if err != nil {
    log.Fatal("启动推流失败:", err)
}

log.Printf("推流已启动，PID: %d, RTMP URL: %s", process.Pid, process.RtmpURL)
```

### 3. 文件推流

```go
// 配置文件推流
config := &streaming.FFmpegConfig{
    InputSource: "file",
    InputFile:   "/path/to/video.mp4",
    VideoCodec:  "libx264",
    AudioCodec:  "aac",
    Resolution:  "1920x1080",
    Bitrate:     "4000k",
    FrameRate:   "25",
    Preset:      "fast",
    Tune:        "zerolatency",
}

// 启动推流
streamKey := "file_stream"
process, err := ffmpegService.StartFFmpegStream(streamKey, config)
if err != nil {
    log.Fatal("启动推流失败:", err)
}
```

### 4. RTMP流推流

```go
// 配置RTMP流推流
config := &streaming.FFmpegConfig{
    InputSource: "rtmp",
    InputURL:    "rtmp://source-server/live/stream",
    VideoCodec:  "libx264",
    AudioCodec:  "aac",
    Resolution:  "1280x720",
    Bitrate:     "2000k",
    FrameRate:   "30",
    Preset:      "ultrafast",
    Tune:        "zerolatency",
}

// 启动推流
streamKey := "rtmp_stream"
process, err := ffmpegService.StartFFmpegStream(streamKey, config)
if err != nil {
    log.Fatal("启动推流失败:", err)
}
```

### 5. 监控推流状态

```go
// 获取特定推流状态
status, exists := ffmpegService.GetFFmpegStreamStatus(streamKey)
if exists {
    log.Printf("推流状态: %+v", status)
}

// 获取所有推流状态
allStatus := ffmpegService.GetAllFFmpegStreamStatus()
log.Printf("当前推流数量: %d", len(allStatus))
```

### 6. 停止推流

```go
// 停止特定推流
err := ffmpegService.StopFFmpegStream(streamKey)
if err != nil {
    log.Printf("停止推流失败: %v", err)
}

// 停止所有推流
ffmpegService.CloseAllStreams()
```

### 7. 配置验证

```go
// 验证配置
config := &streaming.FFmpegConfig{
    InputSource: "testsrc",
    VideoCodec:  "libx264",
    Resolution:  "1280x720",
    FrameRate:   "30",
}

if err := streaming.ValidateFFmpegConfig(config); err != nil {
    log.Fatal("配置验证失败:", err)
}
```

### 8. 获取FFmpeg版本

```go
version, err := streaming.GetFFmpegVersion()
if err != nil {
    log.Printf("获取FFmpeg版本失败: %v", err)
} else {
    log.Printf("FFmpeg版本: %s", version)
}
```

## 推流统计信息

推流过程中会自动收集以下统计信息：

- `total_data_size`: 总数据大小（字节）
- `packet_count`: 数据包数量
- `last_data_time`: 最后数据时间（Unix时间戳）
- `runtime_seconds`: 运行时间（秒）

## 进程监控

服务会自动监控FFmpeg进程的健康状态：

- 进程运行时间监控
- 进程存活状态检查
- 异常退出检测和日志记录
- 自动资源清理

## 注意事项

1. **FFmpeg依赖**: 确保系统已安装FFmpeg，且版本支持所需的编码器
2. **权限要求**: 确保有足够的权限启动和管理FFmpeg进程
3. **资源管理**: 长时间推流会消耗大量CPU和内存资源
4. **网络配置**: 确保RTMP服务器地址可访问
5. **文件路径**: 文件推流时确保文件路径正确且可读

## 错误处理

常见错误及解决方案：

1. **FFmpeg未安装**: 安装FFmpeg并确保在PATH中
2. **编码器不支持**: 检查FFmpeg是否支持指定的编码器
3. **文件不存在**: 检查文件路径是否正确
4. **权限不足**: 确保有足够的权限访问文件和启动进程
5. **端口被占用**: 检查RTMP服务器端口是否可用

## 性能优化建议

1. **编码预设**: 根据实时性要求选择合适的编码预设
2. **分辨率**: 根据网络带宽调整视频分辨率
3. **码率**: 根据网络条件调整视频码率
4. **关键帧间隔**: 调整关键帧间隔以平衡质量和延迟
5. **进程监控**: 定期检查进程健康状态，及时处理异常

## 扩展功能

该服务支持以下扩展：

1. **自定义输入源**: 可以扩展支持更多输入源类型
2. **动态配置调整**: 支持运行时调整编码参数
3. **多路推流**: 支持同时向多个目标推流
4. **录制功能**: 可以添加录制功能
5. **转码功能**: 可以添加实时转码功能
