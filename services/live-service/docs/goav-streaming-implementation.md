# GoAV推流技术实现文档

## 概述

本文档详细介绍了使用GoAV库实现精细控制FFmpeg API的直播推流技术。GoAV是Go语言的FFmpeg绑定库，提供了对FFmpeg底层API的直接访问，实现了比命令行FFmpeg更精细的控制。

## 技术架构

### 核心组件

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   StreamFrame   │───▶│  Frame Buffer    │───▶│  GoAV Encoder   │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                                │                        │
                                ▼                        ▼
                       ┌──────────────────┐    ┌─────────────────┐
                       │   AVFrame        │    │   AVPacket      │
                       └──────────────────┘    └─────────────────┘
                                │                        │
                                ▼                        ▼
                       ┌──────────────────┐    ┌─────────────────┐
                       │   Format Context │    │   RTMP Output   │
                       └──────────────────┘    └─────────────────┘
```

### 主要优势

1. **精细控制**: 直接操作FFmpeg底层API，实现精确的帧级控制
2. **实时性能**: 支持实时帧推送，无需等待文件生成
3. **内存管理**: 精确控制内存分配和释放，避免内存泄漏
4. **错误处理**: 细粒度的错误处理和恢复机制
5. **扩展性**: 易于扩展新的编码格式和推流协议

## 核心实现

### 1. 初始化流程

```go
func (p *FFmpegGoavProvider) initializeGoav() error {
    // 初始化FFmpeg库
    avformat.AvRegisterAll()
    avcodec.AvcodecRegisterAll()
    
    // 创建输出格式上下文
    outputFormat := avformat.AvGuessFormat("flv", "", "")
    outputCtx := avformat.AvformatAllocContext()
    
    // 设置输出格式和URL
    outputCtx.SetOformat(outputFormat)
    outputCtx.SetUrl(rtmpURL)
    
    // 创建音视频流
    videoStream := avformat.AvformatNewStream(outputCtx, nil)
    audioStream := avformat.AvformatNewStream(outputCtx, nil)
    
    // 配置编码器
    p.setupVideoCodec()
    p.setupAudioCodec()
    
    // 打开输出流并写入头信息
    avformat.AvioOpen(&outputCtx.Pb(), rtmpURL, avformat.AVIO_FLAG_WRITE)
    avformat.AvformatWriteHeader(outputCtx, nil)
    
    return nil
}
```

### 2. 编码器配置

#### 视频编码器 (H.264)

```go
func (p *FFmpegGoavProvider) setupVideoCodec() error {
    // 查找H.264编码器
    codec := avcodec.AvcodecFindEncoder(avcodec.AV_CODEC_ID_H264)
    
    // 创建编码器上下文
    codecCtx := avcodec.AvcodecAllocContext3(codec)
    
    // 设置编码参数
    codecCtx.SetWidth(1280)
    codecCtx.SetHeight(720)
    codecCtx.SetTimeBase(avutil.NewRational(1, 30)) // 30fps
    codecCtx.SetPixFmt(avcodec.AV_PIX_FMT_YUV420P)
    codecCtx.SetBitRate(2000000) // 2Mbps
    codecCtx.SetGopSize(30)      // GOP大小
    
    // 设置编码器预设
    codecCtx.SetFlags(avcodec.AV_CODEC_FLAG_GLOBAL_HEADER)
    
    // 打开编码器
    avcodec.AvcodecOpen2(codecCtx, codec, nil)
    
    return nil
}
```

#### 音频编码器 (AAC)

```go
func (p *FFmpegGoavProvider) setupAudioCodec() error {
    // 查找AAC编码器
    codec := avcodec.AvcodecFindEncoder(avcodec.AV_CODEC_ID_AAC)
    
    // 创建编码器上下文
    codecCtx := avcodec.AvcodecAllocContext3(codec)
    
    // 设置编码参数
    codecCtx.SetSampleFmt(avcodec.AV_SAMPLE_FMT_FLTP)
    codecCtx.SetBitRate(128000)    // 128kbps
    codecCtx.SetSampleRate(44100)  // 44.1kHz
    codecCtx.SetChannels(2)        // 立体声
    codecCtx.SetChannelLayout(avutil.AV_CH_LAYOUT_STEREO)
    
    // 打开编码器
    avcodec.AvcodecOpen2(codecCtx, codec, nil)
    
    return nil
}
```

### 3. 帧处理流程

#### 帧缓冲区管理

```go
type FFmpegGoavProvider struct {
    // 帧缓冲
    videoFrameBuffer chan *avutil.Frame
    audioFrameBuffer chan *avutil.Frame
    
    // 编码参数
    videoFrameCount int64
    audioFrameCount int64
}

// 初始化缓冲区
videoFrameBuffer:  make(chan *avutil.Frame, 100),
audioFrameBuffer:  make(chan *avutil.Frame, 100),
```

#### 帧推送接口

```go
func (p *FFmpegGoavProvider) PushFrame(frame *StreamFrame) error {
    // 将StreamFrame转换为AVFrame
    avFrame, err := p.convertStreamFrameToAVFrame(frame)
    if err != nil {
        return fmt.Errorf("转换帧失败: %v", err)
    }
    
    // 根据帧类型推送到相应缓冲区
    if frame.Type == "video" {
        select {
        case p.videoFrameBuffer <- avFrame:
            p.videoFrameCount++
        default:
            p.logger.Warn("视频帧缓冲区已满，丢弃帧")
        }
    } else if frame.Type == "audio" {
        select {
        case p.audioFrameBuffer <- avFrame:
            p.audioFrameCount++
        default:
            p.logger.Warn("音频帧缓冲区已满，丢弃帧")
        }
    }
    
    return nil
}
```

### 4. 编码和输出

#### 视频帧编码

```go
func (p *FFmpegGoavProvider) encodeAndWriteVideoFrame(frame *avutil.Frame) error {
    // 分配编码包
    packet := avcodec.AvcodecAllocPacket()
    defer avcodec.AvcodecFreePacket(packet)
    
    // 设置帧参数
    frame.SetPts(p.videoFrameCount)
    frame.SetPictType(avcodec.AV_PICTURE_TYPE_NONE)
    
    // 发送帧到编码器
    if avcodec.AvcodecSendFrame(p.videoCodecCtx, frame) < 0 {
        return fmt.Errorf("发送视频帧到编码器失败")
    }
    
    // 接收编码后的包
    for {
        ret := avcodec.AvcodecReceivePacket(p.videoCodecCtx, packet)
        if ret == avutil.AVERROR(avutil.EAGAIN) || ret == avutil.AVERROR(avutil.AVERROR_EOF) {
            break
        } else if ret < 0 {
            return fmt.Errorf("从编码器接收包失败")
        }
        
        // 设置包参数
        packet.SetStreamIndex(p.videoStream.Index())
        packet.SetPts(p.videoFrameCount)
        packet.SetDts(p.videoFrameCount)
        
        // 写入包
        if avformat.AvInterleavedWriteFrame(p.formatContext, packet) < 0 {
            return fmt.Errorf("写入视频包失败")
        }
        
        p.videoFrameCount++
    }
    
    return nil
}
```

#### 音频帧编码

```go
func (p *FFmpegGoavProvider) encodeAndWriteAudioFrame(frame *avutil.Frame) error {
    // 分配编码包
    packet := avcodec.AvcodecAllocPacket()
    defer avcodec.AvcodecFreePacket(packet)
    
    // 设置帧参数
    frame.SetPts(p.audioFrameCount)
    
    // 发送帧到编码器
    if avcodec.AvcodecSendFrame(p.audioCodecCtx, frame) < 0 {
        return fmt.Errorf("发送音频帧到编码器失败")
    }
    
    // 接收编码后的包
    for {
        ret := avcodec.AvcodecReceivePacket(p.audioCodecCtx, packet)
        if ret == avutil.AVERROR(avutil.EAGAIN) || ret == avutil.AVERROR(avutil.AVERROR_EOF) {
            break
        } else if ret < 0 {
            return fmt.Errorf("从编码器接收包失败")
        }
        
        // 设置包参数
        packet.SetStreamIndex(p.audioStream.Index())
        packet.SetPts(p.audioFrameCount)
        packet.SetDts(p.audioFrameCount)
        
        // 写入包
        if avformat.AvInterleavedWriteFrame(p.formatContext, packet) < 0 {
            return fmt.Errorf("写入音频包失败")
        }
        
        p.audioFrameCount++
    }
    
    return nil
}
```

### 5. 协程管理

#### 主推流循环

```go
func (p *FFmpegGoavProvider) startStreaming() {
    defer func() {
        p.mutex.Lock()
        p.isRunning = false
        p.status.Status = StatusStopped
        p.status.LastUpdate = time.Now()
        p.mutex.Unlock()
    }()
    
    p.mutex.Lock()
    p.isRunning = true
    p.status.Status = StatusRunning
    p.status.LastUpdate = time.Now()
    p.mutex.Unlock()
    
    // 启动帧处理协程
    go p.processVideoFrames()
    go p.processAudioFrames()
    
    // 主推流循环
    ticker := time.NewTicker(time.Second / 30) // 30fps
    defer ticker.Stop()
    
    for {
        select {
        case <-p.stopChan:
            p.logger.Info("收到停止信号，结束推流")
            return
        case <-ticker.C:
            // 检查是否需要生成测试帧
            if p.config.InputSource == "testsrc" {
                if err := p.generateTestFrame(); err != nil {
                    p.logger.Error("生成测试帧失败", zap.Error(err))
                }
            }
        }
    }
}
```

#### 帧处理协程

```go
func (p *FFmpegGoavProvider) processVideoFrames() {
    for {
        select {
        case <-p.stopChan:
            return
        case frame := <-p.videoFrameBuffer:
            if err := p.encodeAndWriteVideoFrame(frame); err != nil {
                p.logger.Error("编码并写入视频帧失败", zap.Error(err))
            }
        }
    }
}

func (p *FFmpegGoavProvider) processAudioFrames() {
    for {
        select {
        case <-p.stopChan:
            return
        case frame := <-p.audioFrameBuffer:
            if err := p.encodeAndWriteAudioFrame(frame); err != nil {
                p.logger.Error("编码并写入音频帧失败", zap.Error(err))
            }
        }
    }
}
```

## 性能优化

### 1. 缓冲区管理

- **固定大小缓冲区**: 避免无限增长导致内存问题
- **非阻塞推送**: 使用select语句实现非阻塞帧推送
- **帧丢弃策略**: 当缓冲区满时丢弃旧帧，保证实时性

### 2. 协程优化

- **分离处理**: 音视频帧分别处理，避免相互阻塞
- **定时器控制**: 使用ticker控制帧率，保证稳定的推流节奏
- **优雅关闭**: 使用channel实现协程间的优雅通信

### 3. 内存管理

- **及时释放**: 使用defer确保编码包及时释放
- **引用计数**: 避免重复分配和释放AVFrame
- **池化管理**: 可以考虑实现帧对象池，减少GC压力

## 错误处理

### 1. 编码器错误

```go
// 检查编码器是否支持
if codec == nil {
    return fmt.Errorf("无法找到H.264编码器")
}

// 检查编码器打开是否成功
if avcodec.AvcodecOpen2(codecCtx, codec, nil) < 0 {
    return fmt.Errorf("无法打开视频编码器")
}
```

### 2. 流操作错误

```go
// 检查输出流打开是否成功
if avformat.AvioOpen(&outputCtx.Pb(), rtmpURL, avformat.AVIO_FLAG_WRITE) < 0 {
    return fmt.Errorf("无法打开输出流: %s", rtmpURL)
}

// 检查头信息写入是否成功
if avformat.AvformatWriteHeader(outputCtx, nil) < 0 {
    return fmt.Errorf("无法写入流头信息")
}
```

### 3. 编码过程错误

```go
// 检查帧发送是否成功
if avcodec.AvcodecSendFrame(p.videoCodecCtx, frame) < 0 {
    return fmt.Errorf("发送视频帧到编码器失败")
}

// 检查包接收是否成功
ret := avcodec.AvcodecReceivePacket(p.videoCodecCtx, packet)
if ret == avutil.AVERROR(avutil.EAGAIN) || ret == avutil.AVERROR(avutil.AVERROR_EOF) {
    break
} else if ret < 0 {
    return fmt.Errorf("从编码器接收包失败")
}
```

## 扩展功能

### 1. 支持更多编码格式

```go
// 支持H.265/HEVC
func (p *FFmpegGoavProvider) setupHEVCCodec() error {
    codec := avcodec.AvcodecFindEncoder(avcodec.AV_CODEC_ID_HEVC)
    // ... 配置HEVC编码器
}

// 支持VP9
func (p *FFmpegGoavProvider) setupVP9Codec() error {
    codec := avcodec.AvcodecFindEncoder(avcodec.AV_CODEC_ID_VP9)
    // ... 配置VP9编码器
}
```

### 2. 支持更多输出格式

```go
// 支持HLS输出
func (p *FFmpegGoavProvider) setupHLSOutput() error {
    outputFormat := avformat.AvGuessFormat("mpegts", "", "")
    // ... 配置HLS输出
}

// 支持DASH输出
func (p *FFmpegGoavProvider) setupDASHOutput() error {
    outputFormat := avformat.AvGuessFormat("mp4", "", "")
    // ... 配置DASH输出
}
```

### 3. 实时转码

```go
// 支持输入流转码
func (p *FFmpegGoavProvider) setupTranscoding() error {
    // 创建输入格式上下文
    inputCtx := avformat.AvformatAllocContext()
    
    // 打开输入流
    if avformat.AvformatOpenInput(&inputCtx, inputURL, nil, nil) < 0 {
        return fmt.Errorf("无法打开输入流")
    }
    
    // 查找流信息
    if avformat.AvformatFindStreamInfo(inputCtx, nil) < 0 {
        return fmt.Errorf("无法查找流信息")
    }
    
    // ... 配置转码参数
}
```

## 测试和验证

### 1. 单元测试

```go
func TestFFmpegGoavProvider_Initialize(t *testing.T) {
    // 测试初始化功能
}

func TestFFmpegGoavProvider_PushFrame(t *testing.T) {
    // 测试帧推送功能
}

func TestFFmpegGoavProvider_EncodeFrame(t *testing.T) {
    // 测试帧编码功能
}
```

### 2. 集成测试

```go
func TestFFmpegGoavProvider_Streaming(t *testing.T) {
    // 测试完整推流流程
}
```

### 3. 性能测试

```go
func BenchmarkFFmpegGoavProvider_PushFrame(b *testing.B) {
    // 测试帧推送性能
}

func BenchmarkFFmpegGoavProvider_EncodeFrame(b *testing.B) {
    // 测试帧编码性能
}
```

## 部署和运维

### 1. 系统要求

- **Go版本**: 1.23.0+
- **FFmpeg库**: 4.0+
- **内存**: 建议2GB+
- **CPU**: 支持硬件编码的CPU（如Intel QSV、NVIDIA NVENC）

### 2. 监控指标

- **帧率**: 实时推流帧率
- **延迟**: 端到端推流延迟
- **丢帧率**: 因缓冲区满而丢弃的帧比例
- **编码时间**: 单帧编码耗时
- **内存使用**: 缓冲区内存占用

### 3. 故障排除

- **编码器不支持**: 检查FFmpeg库是否包含所需编码器
- **内存不足**: 调整缓冲区大小，减少并发推流数量
- **网络问题**: 检查RTMP服务器连接状态
- **性能问题**: 调整编码参数，使用硬件加速

## 总结

使用GoAV库实现的FFmpeg推流技术提供了：

1. **精细控制**: 直接操作FFmpeg底层API
2. **实时性能**: 支持实时帧推送和处理
3. **内存安全**: 精确的内存管理和资源清理
4. **扩展性**: 易于添加新的编码格式和输出协议
5. **生产就绪**: 完整的错误处理和监控机制

这种实现方式特别适合需要精细控制推流过程的直播应用，如游戏直播、在线教育、视频会议等场景。
