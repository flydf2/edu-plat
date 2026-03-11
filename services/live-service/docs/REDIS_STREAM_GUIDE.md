# Redis Stream 视频推流渠道使用指南

## 概述

Redis Stream 视频推流渠道是一个基于 Redis Stream 的分布式视频推流解决方案，实现了以下数据流：

```
视频帧数据 → Redis Stream → Golang消费者 → SRS RTMP推流 → 终端播放
```

该方案使用 `goredis` 作为管道名称，提供了高可靠性、低延迟的视频推流服务。

## 架构组件

### 1. Redis Stream Provider
- **位置**: `internal/model/ossrs/channel/redis_stream_provider.go`
- **功能**: 将视频帧数据推送到 Redis Stream
- **特点**: 
  - 支持多种视频编码格式 (H.264, AAC等)
  - 自动创建消费者组
  - 可配置的批处理和阻塞时间
  - 完整的生命周期管理

### 2. Redis Stream Consumer Service
- **位置**: `internal/service/redis_stream_consumer_service.go`
- **功能**: 从 Redis Stream 消费视频帧数据并推送到 SRS
- **特点**:
  - 支持多个消费者实例
  - 自动消息确认和错误处理
  - 与 SRS 推流提供者集成
  - 实时统计信息

### 3. 配置支持
- **位置**: `internal/config/config.go`
- **功能**: 提供 Redis Stream 相关配置选项

## 配置说明

### Redis Stream 配置

```yaml
redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0
  pool_size: 10
  stream:
    key_prefix: "goredis:stream"      # Stream key前缀
    max_len: 1000                     # Stream最大长度
    group_name: "goredis_consumers"   # 消费者组名称
    consumer_name: "consumer_1"       # 消费者名称
    batch_size: 10                    # 批处理大小
    block_time: 100                   # 阻塞等待时间(ms)
```

### 推流配置

```yaml
live_stream:
  rtmp_port: 1935
  rtmp_server_url: "rtmp://localhost:1935"
  hls_server_url: "http://localhost:8080"
  flv_server_url: "http://localhost:8080"
```

## 使用方法

### 1. 启动 Redis Stream Provider

```go
import (
    "github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs"
    "github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs/channel"
    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"
)

// 创建 Redis 客户端
redisClient := redis.NewClient(&redis.Options{
    Addr:     "localhost:6379",
    Password: "",
    DB:       0,
})

// 创建 OSSRS 配置
ossrsConfig := ossrs.OSSRSConfig{
    ServerURL: "rtmp://localhost:1935",
    AppName:   "live",
    StreamKey: "test_stream",
    Timeout:   30,
}

// 创建 Redis Stream Provider
provider := channel.NewRedisStreamProvider(
    "test_stream",
    ossrsConfig,
    redisClient,
    map[string]interface{}{
        "group_name":    "goredis_consumers",
        "consumer_name": "consumer_1",
        "max_len":       1000,
        "batch_size":    10,
        "block_time":    100,
    },
    logger,
)

// 初始化和启动
err := provider.Initialize(nil)
if err != nil {
    log.Fatal(err)
}

err = provider.Start()
if err != nil {
    log.Fatal(err)
}

// 推送视频帧
frame := &ossrs.StreamFrame{
    Type:      "video",
    Timestamp: time.Now(),
    Data:      videoFrameData,
    Codec:     "h264",
    Width:     1920,
    Height:    1080,
    Bitrate:   2000000,
}

err = provider.PushFrame(frame)
```

### 2. 启动 Redis Stream Consumer Service

```go
import (
    "github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
    "github.com/edt-platform/service-edt-plat/services/live-service/internal/model/ossrs/channel"
)

// 创建 SRS Provider
srsProvider := channel.NewRTMPProvider("test_stream", ossrsConfig, logger)

// 创建消费者服务
consumerService := service.NewRedisStreamConsumerService(
    redisClient,
    "test_stream",
    srsProvider,
    map[string]interface{}{
        "group_name":    "goredis_consumers",
        "consumer_name": "consumer_2",
        "batch_size":    5,
        "block_time":    50,
    },
    logger,
)

// 启动消费者服务
err := consumerService.Start()
if err != nil {
    log.Fatal(err)
}

// 获取统计信息
stats := consumerService.GetStats()
```

### 3. 使用 Stream Service 统一管理

```go
import (
    "github.com/edt-platform/service-edt-plat/services/live-service/internal/service"
)

// 创建 Stream Service
streamService := service.NewStreamService(logger)

// 启动 Redis Stream 推流
err := streamService.StartRedisStreamWithConfig(
    "test_stream",
    redisClient,
    map[string]interface{}{
        "group_name":    "goredis_consumers",
        "consumer_name": "consumer_1",
        "max_len":       1000,
        "batch_size":    10,
        "block_time":    100,
    },
)

// 推送数据
err = streamService.PushData("test_stream", videoFrameData)

// 获取统计信息
stats, exists := streamService.GetRedisStreamStats("test_stream")
```

## 数据格式

### Redis Stream 帧数据结构

```go
type RedisStreamFrame struct {
    StreamKey string    `json:"stream_key"`  // 流密钥
    FrameID   string    `json:"frame_id"`    // 帧ID
    Timestamp time.Time `json:"timestamp"`   // 时间戳
    Data      []byte    `json:"data"`        // 帧数据
    Type      string    `json:"type"`        // 类型: video, audio, metadata
    Codec     string    `json:"codec"`       // 编码: h264, aac, etc.
    Width     int       `json:"width"`       // 宽度
    Height    int       `json:"height"`      // 高度
    FPS       float64   `json:"fps"`         // 帧率
    Bitrate   int       `json:"bitrate"`     // 比特率
}
```

### Stream Key 命名规则

Redis Stream 的 key 格式为：`goredis:stream:{streamKey}`

例如：
- 流密钥: `test_stream`
- Redis Stream Key: `goredis:stream:test_stream`

## 性能优化

### 1. 批处理配置

```yaml
redis:
  stream:
    batch_size: 10      # 根据网络延迟调整
    block_time: 100     # 根据实时性要求调整
```

### 2. 内存管理

```yaml
redis:
  stream:
    max_len: 1000       # 根据内存限制调整
```

### 3. 消费者组配置

```yaml
redis:
  stream:
    group_name: "goredis_consumers"    # 支持多个消费者组
    consumer_name: "consumer_1"        # 支持多个消费者实例
```

## 监控和调试

### 1. 统计信息

```go
// 获取 Provider 统计信息
stats := provider.GetStats()

// 获取消费者服务统计信息
stats := consumerService.GetStats()

// 获取统一服务统计信息
stats, exists := streamService.GetRedisStreamStats("test_stream")
```

### 2. 日志配置

```yaml
log:
  level: "debug"        # 设置为 debug 级别查看详细日志
  format: "json"
  output: "stdout"
```

### 3. 健康检查

```go
// 检查 Provider 连接状态
if provider.IsConnected() {
    log.Println("Provider is connected")
}

// 检查消费者服务运行状态
if consumerService.IsRunning() {
    log.Println("Consumer service is running")
}
```

## 故障排除

### 1. 常见问题

**Redis 连接失败**
- 检查 Redis 服务是否运行
- 验证连接参数（主机、端口、密码）
- 检查网络连接

**消费者组创建失败**
- 检查 Redis 版本是否支持 Stream 功能
- 验证 Stream 权限
- 检查消费者组名称是否重复

**推流失败**
- 检查 SRS 服务是否运行
- 验证推流配置参数
- 检查网络连接

### 2. 调试步骤

1. 检查 Redis 连接
2. 验证 Stream 创建
3. 检查消费者组状态
4. 查看推流日志
5. 监控统计信息

## 示例程序

完整的示例程序位于 `examples/redis_stream_example.go`，演示了：

1. Redis Stream Provider 的创建和使用
2. 视频帧数据的推送
3. 消费者服务的启动和配置
4. 统计信息的获取
5. 完整的生命周期管理

运行示例：

```bash
cd examples
go run redis_stream_example.go
```

## 总结

Redis Stream 视频推流渠道提供了一个可靠、高效的分布式视频推流解决方案。通过合理配置和监控，可以实现低延迟、高并发的视频推流服务。

该方案特别适用于：
- 需要高可靠性的直播场景
- 分布式部署环境
- 需要消息持久化的应用
- 支持多消费者的推流服务
