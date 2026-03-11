# 推流信息数据库集成记录

## 概述

将推流格式信息存储到MySQL数据库中，创建房间推流信息表和扩展表，实现推流数据的一对一关系存储，新数据覆盖老数据。

## 数据库表设计

### 1. 房间推流信息表 (live_service_room_stream_info)

存储推流的基本信息和统计数据：

```sql
CREATE TABLE live_service_room_stream_info (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    room_id VARCHAR(64) NOT NULL,
    stream_key VARCHAR(64) NOT NULL,
    codec VARCHAR(20) DEFAULT NULL COMMENT '视频编解码器',
    width INT DEFAULT NULL COMMENT '视频宽度',
    height INT DEFAULT NULL COMMENT '视频高度',
    fps DECIMAL(5,2) DEFAULT NULL COMMENT '帧率',
    bitrate INT DEFAULT NULL COMMENT '码率',
    start_time DATETIME(3) DEFAULT NULL COMMENT '推流开始时间',
    last_update DATETIME(3) DEFAULT NULL COMMENT '最后更新时间',
    frame_count BIGINT DEFAULT 0 COMMENT '帧数统计',
    status VARCHAR(20) DEFAULT 'active' COMMENT '推流状态',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    deleted_at DATETIME(3) DEFAULT NULL,
    UNIQUE KEY uk_room_stream (room_id, stream_key),
    KEY idx_room_id (room_id),
    KEY idx_stream_key (stream_key),
    KEY idx_status (status),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='房间推流信息表';
```

### 2. 房间推流格式扩展表 (live_service_room_stream_format)

存储详细的推流格式信息：

```sql
CREATE TABLE live_service_room_stream_format (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    room_id VARCHAR(64) NOT NULL,
    stream_key VARCHAR(64) NOT NULL,
    video_codec VARCHAR(20) DEFAULT NULL COMMENT '视频编解码器',
    audio_codec VARCHAR(20) DEFAULT NULL COMMENT '音频编解码器',
    video_bitrate INT DEFAULT NULL COMMENT '视频码率',
    audio_bitrate INT DEFAULT NULL COMMENT '音频码率',
    video_width INT DEFAULT NULL COMMENT '视频宽度',
    video_height INT DEFAULT NULL COMMENT '视频高度',
    frame_rate DECIMAL(5,2) DEFAULT NULL COMMENT '帧率',
    sample_rate INT DEFAULT NULL COMMENT '音频采样率',
    channels INT DEFAULT NULL COMMENT '音频声道数',
    container VARCHAR(20) DEFAULT NULL COMMENT '容器格式',
    reported_at BIGINT DEFAULT NULL COMMENT '报告时间戳',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    deleted_at DATETIME(3) DEFAULT NULL,
    UNIQUE KEY uk_room_stream_format (room_id, stream_key),
    KEY idx_room_id (room_id),
    KEY idx_stream_key (stream_key),
    KEY idx_reported_at (reported_at),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='房间推流格式扩展表';
```

## 数据模型

### 1. LiveRoomStreamInfo 模型

```go
type LiveRoomStreamInfo struct {
    ID          uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
    RoomID      string     `gorm:"type:varchar(64);not null;uniqueIndex:uk_room_stream,priority:1" json:"room_id"`
    StreamKey   string     `gorm:"type:varchar(64);not null;uniqueIndex:uk_room_stream,priority:2" json:"stream_key"`
    Codec       string     `gorm:"type:varchar(20)" json:"codec"`
    Width       int        `gorm:"type:int" json:"width"`
    Height      int        `gorm:"type:int" json:"height"`
    FPS         float64    `gorm:"type:decimal(5,2)" json:"fps"`
    Bitrate     int        `gorm:"type:int" json:"bitrate"`
    StartTime   *time.Time `gorm:"type:datetime(3)" json:"start_time"`
    LastUpdate  *time.Time `gorm:"type:datetime(3)" json:"last_update"`
    FrameCount  int64      `gorm:"type:bigint;default:0" json:"frame_count"`
    Status      string     `gorm:"type:varchar(20);default:'active'" json:"status"`
    CreatedAt   time.Time  `gorm:"type:datetime(3);not null;default:CURRENT_TIMESTAMP(3)" json:"created_at"`
    UpdatedAt   time.Time  `gorm:"type:datetime(3);not null;default:CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)" json:"updated_at"`
    DeletedAt   *time.Time `gorm:"type:datetime(3);index" json:"deleted_at,omitempty"`
}
```

### 2. LiveRoomStreamFormat 模型

```go
type LiveRoomStreamFormat struct {
    ID           uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
    RoomID       string     `gorm:"type:varchar(64);not null;uniqueIndex:uk_room_stream_format,priority:1" json:"room_id"`
    StreamKey    string     `gorm:"type:varchar(64);not null;uniqueIndex:uk_room_stream_format,priority:2" json:"stream_key"`
    VideoCodec   string     `gorm:"type:varchar(20)" json:"video_codec"`
    AudioCodec   string     `gorm:"type:varchar(20)" json:"audio_codec"`
    VideoBitrate int        `gorm:"type:int" json:"video_bitrate"`
    AudioBitrate int        `gorm:"type:int" json:"audio_bitrate"`
    VideoWidth   int        `gorm:"type:int" json:"video_width"`
    VideoHeight  int        `gorm:"type:int" json:"video_height"`
    FrameRate    float64    `gorm:"type:decimal(5,2)" json:"frame_rate"`
    SampleRate   int        `gorm:"type:int" json:"sample_rate"`
    Channels     int        `gorm:"type:int" json:"channels"`
    Container    string     `gorm:"type:varchar(20)" json:"container"`
    ReportedAt   int64      `gorm:"type:bigint" json:"reported_at"`
    CreatedAt    time.Time  `gorm:"type:datetime(3);not null;default:CURRENT_TIMESTAMP(3)" json:"created_at"`
    UpdatedAt    time.Time  `gorm:"type:datetime(3);not null;default:CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)" json:"updated_at"`
    DeletedAt    *time.Time `gorm:"type:datetime(3);index" json:"deleted_at,omitempty"`
}
```

## 数据访问层 (Repository)

### LiveRoomStreamRepository

提供完整的CRUD操作：

- `CreateOrUpdateStreamInfo()` - 创建或更新推流信息
- `CreateOrUpdateStreamFormat()` - 创建或更新推流格式信息
- `GetStreamInfo()` - 获取推流信息
- `GetStreamFormat()` - 获取推流格式信息
- `UpdateFrameCount()` - 更新帧数统计
- `UpdateStreamStatus()` - 更新推流状态
- `GetStreamStats()` - 获取推流统计信息

## 集成点

### 1. WebSocket处理器集成

在 `websocketv2_handler.go` 中：

- 添加 `streamRepo` 字段到 `WebSocketV2Handler` 结构体
- 更新构造函数，添加 `streamRepo` 参数
- 在 `handleStreamFormatReport()` 方法中调用 `saveStreamInfoToDatabase()`
- 新增 `saveStreamInfoToDatabase()` 方法，保存推流信息到数据库

### 2. Redis Stream Provider集成

在 `redis_stream_provider.go` 中：

- 添加 `streamRepo` 字段到 `RedisStreamProvider` 结构体
- 更新构造函数，添加 `streamRepo` 参数
- 在 `updateStreamInfo()` 方法中添加数据库同步逻辑
- 新增 `syncStreamInfoToDatabase()` 方法，同步数据到MySQL

## 数据覆盖策略

### 一对一关系

- 使用 `(room_id, stream_key)` 作为唯一键
- 新数据通过 `ON DUPLICATE KEY UPDATE` 或 GORM 的 `FirstOrCreate` 实现覆盖
- 确保每个房间的每个推流只有一条记录

### 数据同步

- Redis 作为缓存层，MySQL 作为持久化存储
- 推流信息同时写入 Redis 和 MySQL
- 数据库操作失败不影响 Redis 操作
- 支持从数据库恢复 Redis 缓存

## 使用示例

### 保存推流信息

```go
// 创建推流信息
streamInfo := &model.LiveRoomStreamInfo{
    RoomID:     "room_123",
    StreamKey:  "stream_456",
    Codec:      "h264",
    Width:      1920,
    Height:     1080,
    FPS:        30.0,
    Bitrate:    2000000,
    Status:     "active",
}

// 保存到数据库
err := streamRepo.CreateOrUpdateStreamInfo(ctx, streamInfo)
```

### 获取推流统计

```go
// 获取推流统计信息
stats, err := streamRepo.GetStreamStats(ctx, "room_123")
if err == nil {
    fmt.Printf("总推流数: %v, 活跃推流数: %v, 总帧数: %v, 平均码率: %v\n",
        stats["total_streams"], stats["active_streams"], 
        stats["total_frames"], stats["avg_bitrate"])
}
```

## 性能优化

### 索引设计

- 主键索引：`id`
- 唯一索引：`(room_id, stream_key)`
- 普通索引：`room_id`, `stream_key`, `status`, `created_at`

### 查询优化

- 使用批量操作减少数据库连接
- 异步写入数据库，避免阻塞主流程
- 使用连接池管理数据库连接

## 监控和日志

### 日志记录

- 推流信息保存成功/失败日志
- 数据库同步状态日志
- 性能指标日志

### 监控指标

- 推流信息保存成功率
- 数据库同步延迟
- 推流状态变化统计

## 修改文件列表

1. **数据库表创建**：
   - `live_service_room_stream_info`
   - `live_service_room_stream_format`

2. **新增文件**：
   - `internal/model/live_room_stream_info.go` - 数据模型
   - `internal/repository/live_room_stream_repository.go` - 数据访问层

3. **修改文件**：
   - `internal/handler/websocketv2_handler.go` - WebSocket处理器
   - `internal/model/ossrs/channel/redis_stream_provider.go` - Redis Stream Provider

4. **文档**：
   - `docs/stream-info-database-integration.md` - 本文档

## 新增功能：数据库到Redis缓存加载

### 功能描述

在 `NewRedisStreamProvider` 构造函数中添加了从数据库读取房间推流信息并存储到Redis的功能，实现数据预热和缓存同步。

### 实现逻辑

```go
// 从数据库读取房间推流信息并存储到Redis
if streamRepo != nil {
    // 获取推流信息
    streamInfo, err := streamRepo.GetStreamInfo(ctx, streamKey, streamKey)
    if err == nil && streamInfo != nil {
        // 转换为StreamInfo格式并存储到Redis
        infoKey := fmt.Sprintf("%s:info", streamKey)
        // ... 存储逻辑
    }
    
    // 获取推流格式信息
    streamFormat, err := streamRepo.GetStreamFormat(ctx, streamKey, streamKey)
    if err == nil && streamFormat != nil {
        // 存储推流格式信息到Redis
        formatKey := fmt.Sprintf("%s:format", streamKey)
        // ... 存储逻辑
    }
}
```

### Redis Key 命名规则

- **推流信息**：`{streamKey}:info`
- **推流格式**：`{streamKey}:format`
- **视频流数据**：`goredis:stream:{streamKey}`

### 数据流程

1. **初始化时**：从MySQL数据库读取推流信息
2. **数据转换**：将数据库模型转换为Redis存储格式
3. **缓存存储**：存储到Redis，使用streamKey作为前缀
4. **日志记录**：记录加载成功的信息

### 优势

- **数据预热**：启动时自动加载历史数据到缓存
- **性能提升**：减少首次访问时的数据库查询
- **数据一致性**：确保Redis和MySQL数据同步
- **容错处理**：数据库查询失败不影响Redis Stream Provider初始化

## 修复记录

### 编译错误修复

修复了 `NewRedisStreamProvider` 构造函数参数不匹配的编译错误：

1. **StreamingService 更新**：
   - 添加 `streamRepo` 字段到 `streamServiceImpl` 结构体
   - 更新 `NewStreamService` 构造函数，添加 `streamRepo` 参数
   - 修复两处 `NewRedisStreamProvider` 调用，添加 `streamRepo` 参数

2. **依赖注入更新**：
   - 在 `di.go` 中添加 `LiveRoomStreamRepository` 实例
   - 更新 `NewWebSocketV2Handler` 调用，添加 `streamRepo` 参数
   - 更新所有相关服务的构造函数调用

3. **测试文件更新**：
   - 更新 `test-webrtc-streaming.go` 中的 `NewStreamService` 调用
   - 测试时传递 `nil` 作为 `streamRepo` 参数

### 修改文件列表

- `internal/service/streaming_service.go` - 添加streamRepo字段和参数
- `internal/di/di.go` - 添加LiveRoomStreamRepository依赖注入
- `examples/test-webrtc-streaming.go` - 更新测试代码

## 修改时间

- 创建时间：2025年1月27日
- 数据库：live_service
- 状态：已完成
- 更新：2025年1月27日 - 添加数据库到Redis缓存加载功能
- 修复：2025年1月27日 - 修复编译错误，完善依赖注入
