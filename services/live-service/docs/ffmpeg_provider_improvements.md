# FFmpegProvider 实时推流改进文档

## 概述

基于示例代码的学习，我们对现有的 `FFmpegProvider` 进行了重大改进，添加了实时数据推流功能。现在支持三种推流模式：

1. **测试源推流** (`testsrc`) - 生成测试视频流
2. **文件推流** (`file`) - 从文件读取视频源
3. **实时推流** (`realtime`) - 通过WebSocket或API实时推送视频数据

## 主要改进

### 1. 新增实时推流支持

- 支持通过 `PushData()` 和 `PushFrame()` 方法实时推送视频数据
- 使用命名管道（FIFO）实现FFmpeg与应用程序的数据传输
- 支持动态流管理和实时数据缓冲

### 2. 增强的配置选项

```go
type FFmpegConfig struct {
    InputSource      string `json:"input_source"`      // 新增: testsrc, file, realtime
    // ... 其他现有配置 ...
    TempDir          string `json:"temp_dir"`          // 新增: 临时文件目录
}
```

### 3. 智能启动模式

- 根据 `InputSource` 自动选择启动方式
- 实时模式：创建命名管道，启动数据写入协程
- 传统模式：直接启动FFmpeg进程

## 使用方法

### 1. 实时推流模式

```go
// 创建配置
config := FFmpegConfig{
    InputSource:  "realtime",
    VideoCodec:   "libx264",
    AudioCodec:   "aac",
    Resolution:   "1280x720",
    Bitrate:      "2000k",
    FrameRate:    "30",
    Preset:       "ultrafast",
    Tune:         "zerolatency",
    TempDir:      "./tmp_streams",
}

// 创建提供者
provider := NewFFmpegProvider(streamKey, ossrsConfig, config, logger)

// 初始化
provider.Initialize(map[string]interface{}{
    "input_source": "realtime",
    "temp_dir": "./tmp_streams",
})

// 启动推流
err := provider.Start()
if err != nil {
    log.Fatal("启动推流失败:", err)
}

// 实时推送数据
for {
    videoData := getVideoFrame() // 获取视频帧数据
    err := provider.PushData(videoData)
    if err != nil {
        log.Printf("推送数据失败: %v", err)
    }
    time.Sleep(33 * time.Millisecond) // 30fps
}

// 停止推流
provider.Stop()
```

### 2. 传统推流模式（保持兼容）

```go
// 测试源推流
config := FFmpegConfig{
    InputSource:  "testsrc",
    VideoCodec:   "libx264",
    AudioCodec:   "aac",
    Resolution:   "1280x720",
    Bitrate:      "2000k",
    FrameRate:    "30",
    Duration:     60, // 推流60秒
}

provider := NewFFmpegProvider(streamKey, ossrsConfig, config, logger)
provider.Start()
// 自动生成测试视频流
```

### 3. 文件推流模式

```go
config := FFmpegConfig{
    InputSource:  "file",
    InputFile:    "/path/to/video.mp4",
    VideoCodec:   "libx264",
    AudioCodec:   "aac",
    // ... 其他配置
}
```

## 技术实现细节

### 1. 命名管道（FIFO）

- 使用 `mkfifo` 命令创建命名管道
- 管道路径：`{TempDir}/{StreamKey}.fifo`
- 支持多进程读写，FFmpeg从管道读取，应用程序向管道写入

### 2. 数据缓冲

- 内置1000个数据包的缓冲区
- 防止数据丢失，支持高并发推流
- 缓冲区满时自动丢弃旧数据包

### 3. 进程管理

- 实时模式：启动FFmpeg进程和数据写入协程
- 传统模式：只启动FFmpeg进程
- 支持优雅停止和资源清理

### 4. 错误处理

- 完善的错误日志记录
- 进程异常退出自动检测
- 管道创建失败自动回退

## 性能优化

### 1. 内存管理

- 使用缓冲通道减少内存分配
- 及时清理临时文件和管道
- 避免数据拷贝，直接传递指针

### 2. 并发控制

- 读写锁分离，提高并发性能
- 协程池管理，避免资源泄露
- 优雅关闭，确保数据完整性

## 注意事项

### 1. 系统要求

- 需要安装 `ffmpeg` 命令行工具
- 支持 `mkfifo` 命令的Unix/Linux系统
- 足够的磁盘空间用于临时文件

### 2. 使用限制

- 实时模式不支持 `PushData()` 以外的启动方式
- 传统模式不支持实时数据推送
- 管道文件在进程退出时自动清理

### 3. 最佳实践

- 设置合适的缓冲区大小
- 监控FFmpeg进程状态
- 定期检查临时目录空间
- 使用适当的视频编码参数

## 故障排除

### 1. 常见问题

**管道创建失败**
- 检查临时目录权限
- 确认系统支持FIFO
- 检查磁盘空间

**FFmpeg启动失败**
- 验证ffmpeg安装
- 检查RTMP服务器配置
- 查看错误日志

**数据推送失败**
- 确认推流已启动
- 检查缓冲区状态
- 验证数据格式

### 2. 调试方法

```go
// 启用详细日志
logger.SetLevel(zap.DebugLevel)

// 检查状态
status := provider.GetStatus()
fmt.Printf("推流状态: %+v\n", status)

// 查看统计信息
stats := provider.GetStats()
fmt.Printf("统计信息: %+v\n", stats)
```

## 总结

通过这次改进，`FFmpegProvider` 现在具备了：

1. **完整的实时推流能力** - 支持WebSocket、API等实时数据源
2. **向后兼容性** - 保持现有功能不变
3. **高性能架构** - 使用命名管道和协程池
4. **完善的错误处理** - 详细的日志和状态监控
5. **灵活的配置选项** - 支持多种推流场景

这些改进使得 `FFmpegProvider` 能够满足更多样化的推流需求，特别是在需要实时处理视频数据的应用场景中。
