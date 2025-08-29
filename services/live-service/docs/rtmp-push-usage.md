# RTMP推流测试脚本使用说明

## 📋 脚本概述

我为您创建了一个Go语言的RTMP推流测试脚本 `rtmp-push-test.go`，用于向 `rtmp://localhost:1935/live/` 推流测试视频。

## 🚀 功能特性

- **自动生成测试视频**: 使用FFmpeg的testsrc生成移动的彩色条和计时器
- **多种视频质量**: 支持1080p、720p、480p等不同分辨率
- **实时进度显示**: 显示推流进度和状态
- **自动FFmpeg检测**: 检查FFmpeg是否已安装
- **灵活配置**: 可自定义推流参数

## 📦 前置要求

### 1. 安装FFmpeg

**macOS:**
```bash
brew install ffmpeg
```

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install ffmpeg
```

**Windows:**
- 下载FFmpeg: https://ffmpeg.org/download.html
- 解压并添加到系统PATH

### 2. 启动RTMP服务器

确保您的RTMP服务器正在运行，例如：
- SRS (Simple Realtime Server)
- Nginx-rtmp
- 或其他RTMP服务器

## 🔧 使用方法

### 基本用法

```bash
# 编译脚本
go build -o rtmp-push-test rtmp-push-test.go

# 运行推流测试
./rtmp-push-test
```

### 直接运行

```bash
go run rtmp-push-test.go
```

## ⚙️ 配置说明

### 默认配置

脚本中的默认配置：
```go
config := RTMPConfig{
    ServerURL: "rtmp://localhost:1935",  // RTMP服务器地址
    AppName:   "live",                   // 应用名称
    StreamKey: "test_stream_001",        // 流密钥
    Duration:  30,                       // 推流时长（秒）
    Quality:   "720p",                   // 视频质量
}
```

### 自定义配置

要修改配置，编辑脚本中的 `RTMPConfig` 结构体：

```go
config := RTMPConfig{
    ServerURL: "rtmp://your-server:1935",  // 修改为您的服务器
    AppName:   "live",                      // 修改应用名称
    StreamKey: "my_custom_stream",          // 修改流密钥
    Duration:  60,                          // 修改推流时长
    Quality:   "1080p",                     // 修改视频质量
}
```

## 🎬 视频质量选项

### 支持的质量设置

| 质量 | 分辨率 | 码率 | 帧率 | 说明 |
|------|--------|------|------|------|
| 1080p | 1920x1080 | 4000 kbps | 30 fps | 高清 |
| 720p | 1280x720 | 2000 kbps | 30 fps | 标清（默认） |
| 480p | 854x480 | 1000 kbps | 25 fps | 流畅 |

## 📡 推流地址格式

脚本会生成以下格式的推流地址：
```
rtmp://localhost:1935/live/test_stream_001
```

其中：
- `localhost:1935` - RTMP服务器地址和端口
- `live` - 应用名称
- `test_stream_001` - 流密钥

## 🔍 测试流程

### 1. 连接建立
脚本会连接到指定的RTMP服务器

### 2. 视频生成
使用FFmpeg生成测试视频流：
- 移动的彩色条
- 计时器显示
- 1000Hz测试音频

### 3. 推流过程
- 实时编码为H.264视频
- AAC音频编码
- FLV格式输出
- 推流到RTMP服务器

### 4. 进度监控
显示实时推流进度：
```
📊 推流进度: 50.0% (15/30秒)
```

## 📊 输出示例

运行脚本后的典型输出：
```
🚀 RTMP推流测试脚本
==================
📡 推流地址: rtmp://localhost:1935/live/test_stream_001
🎬 视频质量: 1280x720 (libx264, 30 fps, 2000 kbps)
⏱️  推流时长: 30 秒

🎬 开始推流到: rtmp://localhost:1935/live/test_stream_001
📊 视频参数: 1280x720, 30 fps, 2000 kbps

🔧 FFmpeg命令:
ffmpeg -f lavfi -i testsrc=size=1280x720:rate=30:duration=30 ...

📹 开始推流...
⏳ 请等待推流完成...

📊 推流进度: 100.0% (30/30秒)
✅ 推流测试完成！
```

## 🛠️ 故障排除

### 常见问题

#### 1. FFmpeg未安装
```
❌ FFmpeg未安装，请先安装FFmpeg
   macOS: brew install ffmpeg
   Ubuntu: sudo apt install ffmpeg
   Windows: 下载FFmpeg并添加到PATH
```

**解决方案**: 按照提示安装FFmpeg

#### 2. 连接失败
```
Failed to dial RTMP server: connection refused
```

**解决方案**: 
- 检查RTMP服务器是否启动
- 确认端口1935是否开放
- 检查防火墙设置

#### 3. 推流中断
```
FFmpeg process exited with error
```

**解决方案**:
- 检查网络连接
- 确认服务器资源充足
- 查看FFmpeg错误日志

### 调试技巧

#### 1. 查看详细FFmpeg输出
脚本会将FFmpeg的stdout和stderr输出到控制台，可以查看详细的编码信息。

#### 2. 测试网络连接
```bash
# 测试端口是否开放
telnet localhost 1935

# 或使用nc
nc -zv localhost 1935
```

#### 3. 检查RTMP服务器状态
```bash
# 如果使用SRS，检查状态
curl http://localhost:1985/api/v1/streams
```

## 🔄 扩展功能

### 1. 修改推流源
要使用文件作为推流源，可以修改FFmpeg命令：

```go
// 替换testsrc为文件输入
args := []string{
    "-i", "your_video.mp4",  // 输入文件
    "-c:v", "libx264",       // 视频编码器
    "-c:a", "aac",           // 音频编码器
    "-f", "flv",             // 输出格式
    rtmpURL,                 // RTMP地址
}
```

### 2. 添加更多编码选项
```go
args = append(args,
    "-preset", "ultrafast",     // 编码预设
    "-tune", "zerolatency",     // 零延迟调优
    "-g", "30",                 // GOP大小
    "-keyint_min", "30",        // 最小关键帧间隔
)
```

### 3. 支持多路推流
可以创建多个goroutine同时推流到不同的流密钥。

## 📚 相关资源

- [FFmpeg官方文档](https://ffmpeg.org/documentation.html)
- [RTMP协议规范](https://www.adobe.com/devnet/rtmp.html)
- [SRS流媒体服务器](https://github.com/ossrs/srs)
- [Go语言exec包文档](https://golang.org/pkg/os/exec/)

## 🤝 技术支持

如果在使用过程中遇到问题：

1. 检查前置条件是否满足
2. 查看错误日志和FFmpeg输出
3. 确认网络和服务器配置
4. 参考故障排除部分

---

**脚本版本**: v1.0.0  
**最后更新**: 2025-08-28  
**兼容性**: Go 1.19+, FFmpeg 4.0+
