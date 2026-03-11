# Redis Stream Provider 优化记录

## 优化概述

对 `internal/model/ossrs/channel/redis_stream_provider.go` 进行了优化，将视频二进制流和相关信息分离存储，提高存储效率和查询性能。

## 优化内容

### 1. 数据结构分离

**优化前：**
- `RedisStreamFrame` 包含所有信息（视频数据 + 元数据）
- 所有数据都存储在 Redis Stream 中

**优化后：**
- `RedisStreamFrame`：只存储视频二进制流数据
- `StreamInfo`：存储视频流的相关信息（编解码器、分辨率、码率等）

### 2. 存储策略

- **Redis Stream** (`p.redisStreamKey`)：存储视频二进制流数据
- **Redis String** (`p.redisStreamKey + ":info"`)：存储视频流信息

### 3. 新增方法

#### 流信息管理
- `updateStreamInfo(frame *ossrs.StreamFrame)`：更新视频流信息
- `getStreamInfo()`：获取视频流信息（私有方法）
- `GetStreamInfo()`：获取视频流信息（公开方法）
- `SetStreamInfo(info *StreamInfo)`：设置视频流信息

#### 视频帧处理
- `handleVideoFrame(frame *RedisStreamFrame, streamInfo *StreamInfo)`：处理视频帧数据

### 4. 优化的数据结构

#### RedisStreamFrame（简化版）
```go
type RedisStreamFrame struct {
    FrameID   string    `json:"frame_id"`
    Timestamp time.Time `json:"timestamp"`
    Data      []byte    `json:"data"`
    Type      string    `json:"type"` // video, audio, metadata
}
```

#### StreamInfo（新增）
```go
type StreamInfo struct {
    StreamKey  string    `json:"stream_key"`
    Codec      string    `json:"codec"`     // h264, aac, etc.
    Width      int       `json:"width,omitempty"`
    Height     int       `json:"height,omitempty"`
    FPS        float64   `json:"fps,omitempty"`
    Bitrate    int       `json:"bitrate,omitempty"`
    StartTime  time.Time `json:"start_time"`
    LastUpdate time.Time `json:"last_update"`
    FrameCount int64     `json:"frame_count"`
}
```

## 优化效果

### 1. 存储效率提升
- Redis Stream 中只存储必要的视频二进制数据
- 元数据单独存储，减少重复数据

### 2. 查询性能提升
- 可以快速获取视频流信息，无需遍历 Stream
- 支持独立更新流信息，不影响视频数据流

### 3. 扩展性增强
- 可以轻松添加新的流信息字段
- 支持更复杂的视频流管理功能

## 使用示例

```go
// 创建 Redis Stream Provider
provider := NewRedisStreamProvider(streamKey, ossrsConfig, config, logger)

// 推送视频帧
frame := &ossrs.StreamFrame{
    Data:      videoData,
    Timestamp: time.Now(),
    Type:      "video",
    Codec:     "h264",
    Width:     1920,
    Height:    1080,
    Bitrate:   2000000,
}
err := provider.PushFrame(frame)

// 获取流信息
streamInfo, err := provider.GetStreamInfo()
if err == nil {
    fmt.Printf("Codec: %s, Resolution: %dx%d, Frame Count: %d\n", 
        streamInfo.Codec, streamInfo.Width, streamInfo.Height, streamInfo.FrameCount)
}
```

## 注意事项

1. **向后兼容性**：此优化不破坏现有的 API 接口
2. **错误处理**：流信息更新失败不会影响视频数据推送
3. **性能考虑**：每次推送都会更新流信息，对于高频推送场景需要考虑性能影响
4. **数据一致性**：确保 Stream 和 String 数据的一致性

## 修改时间

- 优化时间：2025年1月27日
- 修改文件：`internal/model/ossrs/channel/redis_stream_provider.go`
- 文档创建：`docs/redis-stream-provider-optimization.md`
