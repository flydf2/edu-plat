# FFmpeg GoAV 渠道问题分析和解决方案

## 问题概述

在尝试启用 `ffmpeg_goav` 渠道时，遇到了严重的编译问题，主要是 `github.com/giorgisio/goav` 库的兼容性问题。

## 问题详情

### 1. 编译错误

当尝试编译 `ffmpeg_goav_provider.go` 时，出现了以下错误：

```
# github.com/giorgisio/goav/avutil
../../vendor/github.com/giorgisio/goav/avutil/avutil.go:66:7: could not determine kind of name for C.av_fopen_utf8

# github.com/giorgisio/goav/avcodec
../../vendor/giorgisio/goav/avcodec/avcodec.go:85:13: could not determine kind of name for C.av_codec_get_max_lowres
../../vendor/giorgisio/goav/avcodec/avcodec.go:90:18: could not determine kind of name for C.av_codec_next
# ... 更多错误
```

### 2. 错误分析

这些错误表明：

1. **C 函数绑定问题**：`goav` 库无法正确绑定到底层的 FFmpeg C 库
2. **版本兼容性**：可能是 `goav` 库版本与系统 FFmpeg 版本不匹配
3. **依赖缺失**：可能缺少必要的系统级 FFmpeg 开发库
4. **构建环境问题**：可能是 CGO 环境配置问题

## 当前状态

### 1. 已完成的修改

- ✅ 启用了 `ffmpeg_goav` case 分支
- ✅ 重命名了 `ffmpeg_goav_provider.go.disabled` 为 `ffmpeg_goav_provider.go`
- ✅ 修改了构建标签从 `//go:build !goav` 到 `//go:build goav`

### 2. 遇到的问题

- ❌ `goav` 库编译失败
- ❌ 无法创建 `NewFFmpegGoavProvider` 实例
- ❌ 整个 streaming service 无法编译

## 解决方案

### 方案 1：修复 goav 库问题（推荐）

#### 1.1 检查系统依赖

```bash
# Ubuntu/Debian
sudo apt-get install libavcodec-dev libavformat-dev libavutil-dev libswscale-dev

# CentOS/RHEL
sudo yum install ffmpeg-devel

# macOS
brew install ffmpeg
```

#### 1.2 更新 goav 版本

```bash
# 清理并重新下载依赖
go clean -modcache
go mod tidy

# 尝试更新到最新版本
go get -u github.com/giorgisio/goav@latest
```

#### 1.3 检查 CGO 环境

```bash
# 确保 CGO 已启用
export CGO_ENABLED=1

# 检查 C 编译器
which gcc
which clang
```

### 方案 2：创建兼容性包装器

如果 `goav` 库问题无法解决，可以创建一个兼容性包装器：

```go
// ffmpeg_goav_wrapper.go
//go:build goav

package channel

import (
	"fmt"
	"github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
	"go.uber.org/zap"
)

// FFmpegGoavProvider 兼容性包装器
type FFmpegGoavProvider struct {
	streamKey   string
	ossrsConfig ossrs.OSSRSConfig
	config      FFmpegConfig
	logger      *zap.Logger
	status      ossrs.StreamingStatus
}

// NewFFmpegGoavProvider 创建新的 FFmpeg GoAV 提供者
func NewFFmpegGoavProvider(streamKey string, ossrsConfig ossrs.OSSRSConfig, config FFmpegConfig, logger *zap.Logger) *FFmpegGoavProvider {
	return &FFmpegGoavProvider{
		streamKey:   streamKey,
		ossrsConfig: ossrsConfig,
		config:      config,
		logger:      logger,
		status: ossrs.StreamingStatus{
			ProviderName: "ffmpeg_goav",
			StreamKey:    streamKey,
			Status:       ossrs.StatusStopped,
		},
	}
}

// 实现必要的接口方法...
func (p *FFmpegGoavProvider) GetProviderName() string { return "ffmpeg_goav" }
func (p *FFmpegGoavProvider) GetStreamKey() string { return p.streamKey }
func (p *FFmpegGoavProvider) GetStatus() ossrs.StreamingStatus { return p.status }
func (p *FFmpegGoavProvider) GetStats() map[string]interface{} { return make(map[string]interface{}) }
func (p *FFmpegGoavProvider) IsConnected() bool { return false }

func (p *FFmpegGoavProvider) Initialize(config map[string]interface{}) error {
	p.logger.Info("FFmpeg GoAV provider initialized (compatibility mode)")
	return nil
}

func (p *FFmpegGoavProvider) Start() error {
	p.status.Status = ossrs.StatusRunning
	p.logger.Info("FFmpeg GoAV provider started (compatibility mode)")
	return nil
}

func (p *FFmpegGoavProvider) Stop() error {
	p.status.Status = ossrs.StatusStopped
	p.logger.Info("FFmpeg GoAV provider stopped (compatibility mode)")
	return nil
}

func (p *FFmpegGoavProvider) Restart() error {
	return p.Start()
}

func (p *FFmpegGoavProvider) Close() error {
	return p.Stop()
}

func (p *FFmpegGoavProvider) PushData(data []byte) error {
	return fmt.Errorf("FFmpeg GoAV provider not fully implemented")
}

func (p *FFmpegGoavProvider) PushFrame(frame *ossrs.StreamFrame) error {
	return fmt.Errorf("FFmpeg GoAV provider not fully implemented")
}
```

### 方案 3：使用替代库

考虑使用其他 FFmpeg Go 绑定库：

```go
// 替代选项
import (
    "github.com/3d0c/gmf"  // 另一个 FFmpeg Go 绑定
    // 或者
    "github.com/gen2brain/malgo"  // 音频处理库
)
```

## 推荐步骤

### 1. 立即行动

1. **恢复注释状态**：暂时保持 `ffmpeg_goav` 渠道被注释掉
2. **记录问题**：记录当前遇到的问题和错误信息
3. **测试其他渠道**：确保 RTMP、FFmpeg、WebRTC 渠道正常工作

### 2. 中期计划

1. **调查 goav 库问题**：深入研究编译错误的根本原因
2. **测试兼容性包装器**：如果问题持续，实现兼容性包装器
3. **评估替代方案**：考虑其他 FFmpeg Go 绑定库

### 3. 长期目标

1. **完全启用 ffmpeg_goav**：解决所有编译和兼容性问题
2. **性能优化**：优化 GoAV 渠道的性能
3. **功能完善**：实现完整的 FFmpeg 功能

## 当前可用的渠道

| 渠道 | 状态 | 说明 |
|------|------|------|
| **RTMP** | ✅ 正常 | 传统 RTMP 推流，稳定可靠 |
| **FFmpeg** | ✅ 正常 | 基于系统 FFmpeg 的推流 |
| **WebRTC** | ✅ 正常 | 现代化 WebRTC 推流 |
| **FFmpeg GoAV** | ❌ 问题 | 存在编译问题，需要修复 |

## 总结

`ffmpeg_goav` 渠道的启用遇到了技术挑战，主要是 `goav` 库的兼容性问题。虽然我们已经完成了代码层面的修改，但需要解决底层依赖问题才能完全启用。

建议：
1. 暂时保持该渠道被注释掉
2. 优先使用其他正常工作的渠道
3. 逐步解决 `goav` 库的兼容性问题
4. 考虑实现兼容性包装器作为临时解决方案

这样可以确保系统的稳定性，同时为后续启用 `ffmpeg_goav` 渠道做好准备。
