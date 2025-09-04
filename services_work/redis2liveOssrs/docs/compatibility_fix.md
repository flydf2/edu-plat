# Redis Stream 兼容性问题修复

## 问题描述

在启动房间推流时，出现以下错误：

```
NOGROUP No such key 'goredis:stream:room_123' or consumer group 'video_consumers' in XREADGROUP with GROUP option
```

这个错误表明Redis Stream和消费者组在尝试消费消息时还不存在。

## 问题原因

1. **时序问题**: 在启动房间推流时，Redis Stream和消费者组还没有被创建
2. **缺少初始化**: 消费者在启动时没有预先创建必要的Redis结构
3. **错误处理不足**: 缺少对NOGROUP错误的特殊处理和重试机制

## 修复方案

### 1. 优化Redis消费者启动流程

**修改文件**: `internal/redis/consumer.go`

- 移除了在`Start()`方法中强制创建消费者组的逻辑
- 在`processMessages()`方法中添加了动态创建消费者组的逻辑
- 添加了`CreateStream()`方法用于显式创建Redis Stream

### 2. 优化房间启动流程

**修改文件**: `internal/service/stream_service.go`

- 在`StartRoom()`方法中，先设置消费者的stream key
- 在创建推流器之前，先创建Redis Stream
- 添加了更详细的日志记录和错误处理

### 3. 添加重试机制

**修改文件**: `internal/redis/consumer.go`

- 在`processMessages()`方法中添加了重试机制
- 对NOGROUP错误进行特殊处理，自动重新创建消费者组
- 添加了指数退避重试策略

### 4. 改进错误处理

**修改文件**: `internal/service/stream_service.go`

- 在`handleVideoFrame()`方法中添加了更详细的错误信息
- 改进了房间状态检查和日志记录
- 添加了streamer可用性检查

## 修复后的工作流程

### 1. 服务启动流程

```
1. 启动Redis消费者 (不创建Stream和消费者组)
2. 启动HTTP API服务器
3. 等待房间推流请求
```

### 2. 房间启动流程

```
1. 接收房间启动请求
2. 设置消费者的stream key
3. 创建Redis Stream (如果不存在)
4. 创建FFmpeg推流器
5. 启动推流器
6. 创建房间信息记录
```

### 3. 消息消费流程

```
1. 尝试创建消费者组 (如果不存在)
2. 从Redis Stream读取消息
3. 如果遇到NOGROUP错误:
   - 重新创建消费者组
   - 重试读取消息
4. 处理消息并推送到FFmpeg
```

## 关键代码变更

### Redis消费者改进

```go
// 在processMessages中添加重试机制
maxRetries := 3
for i := 0; i < maxRetries; i++ {
    streams, err = c.client.XReadGroup(ctx, &redis.XReadGroupArgs{...})
    
    if err == nil {
        break // 成功读取
    }
    
    // 检查是否是NOGROUP错误
    if strings.Contains(err.Error(), "NOGROUP") {
        // 重新创建消费者组并重试
        c.createConsumerGroup()
        continue
    }
    
    // 其他错误处理...
}
```

### 房间启动改进

```go
// 在StartRoom中添加Stream创建
func (s *StreamService) StartRoom(roomID string) error {
    // 设置消费者的stream key
    s.consumer.SetStreamKey(roomID)
    
    // 创建Redis Stream
    if err := s.consumer.CreateStream(); err != nil {
        return fmt.Errorf("failed to create Redis Stream: %w", err)
    }
    
    // 创建推流器...
}
```

## 测试验证

### 1. 运行Redis Stream测试

```bash
./scripts/test_redis_stream.sh
```

### 2. 完整功能测试

```bash
# 1. 启动服务
./scripts/start.sh

# 2. 启动房间推流
curl -X POST http://localhost:8080/api/v1/rooms/test_room/start

# 3. 推送测试数据
redis-cli XADD goredis:stream:test_room * frame_data '{"frame_id":"test_1","data":"dGVzdA==","type":"video"}'

# 4. 检查房间状态
curl http://localhost:8080/api/v1/rooms/test_room
```

## 预期结果

修复后，系统应该能够：

1. ✅ 正常启动服务，不会出现NOGROUP错误
2. ✅ 成功创建房间推流
3. ✅ 自动创建Redis Stream和消费者组
4. ✅ 正常消费和推送视频帧数据
5. ✅ 在遇到错误时自动重试和恢复

## 注意事项

1. **向后兼容**: 修复保持了API接口的向后兼容性
2. **性能影响**: 添加的重试机制对性能影响很小
3. **错误恢复**: 系统现在能够自动从临时错误中恢复
4. **日志改进**: 添加了更详细的日志记录，便于问题排查

## 相关文件

- `internal/redis/consumer.go` - Redis消费者核心逻辑
- `internal/service/stream_service.go` - 流服务管理
- `scripts/test_redis_stream.sh` - Redis Stream测试脚本
- `docs/compatibility_fix.md` - 本修复说明文档
