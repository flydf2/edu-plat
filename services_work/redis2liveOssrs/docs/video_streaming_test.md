# 视频推流单元测试文档

## 概述

本测试套件用于测试视频推流功能，包括数据解析、FFmpeg推流、格式验证和FLV转换等功能。

## 测试目标

1. **解析video.json数据** - 验证视频流数据的解析功能
2. **FFmpeg推流到OSSRS服务** - 测试推流器与OSSRS服务的集成
3. **验证视频流格式** - 检查视频流是否符合指定的格式要求
4. **转换视频流为FLV格式** - 使用FFmpeg将视频流转换为FLV格式并保存到本地

## 测试文件结构

```
internal/streamer/
├── ffmpeg.go                           # FFmpeg推流器实现
├── ffmpeg_video_streaming_test.go      # 视频推流单元测试
└── ffmpeg_test.go                      # 原有的FFmpeg测试

scripts/
└── run_video_streaming_test.sh         # 测试运行脚本

docs/
└── video_streaming_test.md             # 本文档

test_output/                            # 测试输出目录（运行时创建）
├── test_video.h264                     # 临时H.264文件
└── test_video.flv                      # 转换后的FLV文件
```

## 测试数据

### video.json
包含视频帧数据的JSON数组，每个元素包含：
- `frame_data.data`: Base64编码的视频帧数据
- `frame_data.frame_id`: 帧ID
- `frame_data.timestamp`: 时间戳
- `frame_data.type`: 帧类型（通常是"raw"）

### video.format.json
视频格式要求配置，包含：
- `video_codec`: 视频编解码器（H.264）
- `audio_codec`: 音频编解码器（AAC）
- `video_width/height`: 视频分辨率（1280x720）
- `frame_rate`: 帧率（30fps）
- `container`: 容器格式（MP4）

## 运行测试

### 方法1: 使用测试脚本（推荐）

```bash
# 在项目根目录下运行
./scripts/run_video_streaming_test.sh
```

### 方法2: 直接使用go test

```bash
# 运行所有视频推流测试
go test -v ./internal/streamer -run TestVideoStreaming

# 运行性能测试
go test -bench=BenchmarkVideoStreaming -benchmem ./internal/streamer

# 运行特定子测试
go test -v ./internal/streamer -run TestVideoStreaming/ParseVideoData
go test -v ./internal/streamer -run TestVideoStreaming/FFmpegStreamingToOSSRS
go test -v ./internal/streamer -run TestVideoStreaming/ValidateVideoFormat
go test -v ./internal/streamer -run TestVideoStreaming/ConvertToFLV
```

## 测试详情

### 1. ParseVideoData 测试
- 读取并解析video.json文件
- 验证JSON数据结构的完整性
- 解码Base64编码的视频帧数据
- 检查数据是否为有效的H.264格式

### 2. FFmpegStreamingToOSSRS 测试
- 创建FFmpeg推流器实例
- 启动推流器（需要OSSRS服务运行）
- 推送视频帧到推流器
- 验证推流状态和统计信息
- 注意：如果OSSRS服务未运行，测试会跳过推流部分

### 3. ValidateVideoFormat 测试
- 读取video.format.json格式要求
- 验证视频流数据是否符合格式要求
- 检查编解码器、分辨率、帧率等参数
- 统计有效帧和无效帧数量

### 4. ConvertToFLV 测试
- 将视频帧数据写入临时H.264文件
- 使用FFmpeg将H.264转换为FLV格式
- 验证生成的FLV文件格式
- 清理临时文件

## 前置条件

### 必需工具
- **FFmpeg**: 用于视频处理和转换
- **FFprobe**: 用于视频文件分析（通常与FFmpeg一起安装）

### 安装命令

#### macOS
```bash
brew install ffmpeg
```

#### Ubuntu/Debian
```bash
sudo apt-get update
sudo apt-get install ffmpeg
```

#### CentOS/RHEL
```bash
sudo yum install epel-release
sudo yum install ffmpeg
```

### 可选服务
- **OSSRS服务**: 用于测试推流功能（可选，未运行时会跳过推流测试）

## 测试输出

### 控制台输出
测试运行时会显示详细的进度信息和结果：
- 数据解析结果
- 推流状态和统计
- 格式验证结果
- 文件转换信息

### 文件输出
- `test_output/test_video.h264`: 临时H.264文件
- `test_output/test_video.flv`: 转换后的FLV文件

### 日志输出
使用zap日志库输出结构化日志，包含：
- 测试进度信息
- 错误和警告信息
- 性能统计数据

## 性能测试

基准测试会测试：
- 视频帧处理性能
- 内存使用情况
- 并发处理能力

运行基准测试：
```bash
go test -bench=BenchmarkVideoStreaming -benchmem ./internal/streamer
```

## 故障排除

### 常见问题

1. **FFmpeg未安装**
   ```
   错误: FFmpeg未安装，请先安装FFmpeg
   ```
   解决：按照前置条件部分安装FFmpeg

2. **测试数据文件不存在**
   ```
   错误: video.json文件不存在
   ```
   解决：确保video.json和video.format.json文件在项目根目录

3. **OSSRS服务未运行**
   ```
   启动推流器失败（可能是OSSRS服务未运行）
   ```
   解决：这是正常的，测试会跳过推流部分继续其他测试

4. **权限问题**
   ```
   创建输出目录失败
   ```
   解决：确保有写入权限，或手动创建test_output目录

### 调试模式

启用详细日志：
```bash
go test -v -args -log-level=debug ./internal/streamer
```

## 扩展测试

### 添加新的测试用例

1. 在`ffmpeg_video_streaming_test.go`中添加新的测试函数
2. 遵循Go测试命名约定（TestXxx）
3. 使用t.Run()创建子测试
4. 添加适当的错误处理和日志记录

### 自定义测试数据

1. 准备新的video.json文件
2. 更新video.format.json格式要求
3. 运行测试验证结果

## 贡献指南

1. 确保所有测试通过
2. 添加适当的错误处理
3. 更新文档
4. 遵循Go代码规范
5. 添加必要的注释

## 相关文档

- [FFmpeg推流器实现文档](../internal/streamer/ffmpeg.go)
- [项目配置文档](../configs/config.yaml)
- [模型定义文档](../internal/models/stream.go)
