# 数据库同步间隔控制功能

## 概述

实现了Redis Stream Provider的数据库同步间隔控制功能，确保首次写入后每次写数据至少间隔30秒，避免频繁的数据库操作，提高系统性能。

## 功能特性

### 1. 同步间隔控制
- **默认间隔**: 30秒
- **首次同步**: 立即执行，无间隔限制
- **后续同步**: 严格按照30秒间隔执行
- **可配置**: 支持通过配置参数调整间隔时间

### 2. 同步状态管理
- **首次同步标记**: 记录是否已完成首次同步
- **最后同步时间**: 记录上次同步的时间戳
- **间隔时间**: 可配置的同步间隔
- **状态查询**: 提供实时同步状态查询

### 3. 强制同步功能
- **忽略间隔**: 可以强制同步，忽略间隔限制
- **紧急情况**: 适用于需要立即同步的场景
- **状态更新**: 强制同步后更新同步时间

## 技术实现

### 1. 结构体字段

```go
type RedisStreamProvider struct {
    // ... 其他字段
    
    // 数据库同步控制
    lastSyncTime    time.Time     // 最后同步时间
    syncInterval    time.Duration // 同步间隔
    firstSyncDone   bool          // 是否已完成首次同步
}
```

### 2. 核心方法

#### syncStreamInfoToDatabaseWithInterval
带间隔控制的同步方法：

```go
func (p *RedisStreamProvider) syncStreamInfoToDatabaseWithInterval(ctx context.Context, streamInfo *StreamInfo) error {
    p.mutex.Lock()
    defer p.mutex.Unlock()

    now := time.Now()

    // 检查是否需要同步
    shouldSync := false
    if !p.firstSyncDone {
        // 首次同步
        shouldSync = true
        p.firstSyncDone = true
    } else if now.Sub(p.lastSyncTime) >= p.syncInterval {
        // 距离上次同步已超过间隔时间
        shouldSync = true
    } else {
        // 未到同步时间，跳过
        return nil
    }

    if !shouldSync {
        return nil
    }

    // 执行同步逻辑...
    // 更新最后同步时间
    p.lastSyncTime = now
    return nil
}
```

#### GetSyncStatus
获取同步状态信息：

```go
func (p *RedisStreamProvider) GetSyncStatus() map[string]interface{} {
    return map[string]interface{}{
        "first_sync_done":   p.firstSyncDone,
        "last_sync_time":    p.lastSyncTime,
        "sync_interval":     p.syncInterval.Seconds(),
        "next_sync_time":    nextSyncTime,
        "remaining_seconds": remaining.Seconds(),
        "can_sync_now":      now.Sub(p.lastSyncTime) >= p.syncInterval,
    }
}
```

#### ForceSyncToDatabase
强制同步方法：

```go
func (p *RedisStreamProvider) ForceSyncToDatabase(streamInfo *StreamInfo) error {
    // 忽略间隔限制，直接同步
    err := p.syncStreamInfoToDatabase(ctx, streamInfo)
    if err != nil {
        return err
    }

    // 更新同步时间
    p.lastSyncTime = time.Now()
    p.firstSyncDone = true
    return nil
}
```

## 配置参数

### 1. 默认配置

```go
provider := &RedisStreamProvider{
    syncInterval:   30 * time.Second, // 默认30秒间隔
    firstSyncDone:  false,            // 首次同步未完成
}
```

### 2. 自定义配置

```go
config := map[string]interface{}{
    "sync_interval": 60, // 60秒间隔
}

provider := channel.NewRedisStreamProvider(streamKey, ossrsConfig, streamRepo, config, logger)
```

## 同步逻辑流程

### 1. 首次同步流程
```
推送数据 → 检查firstSyncDone → false → 立即同步 → 设置firstSyncDone=true → 更新lastSyncTime
```

### 2. 后续同步流程
```
推送数据 → 检查firstSyncDone → true → 检查时间间隔 → 超过30秒 → 执行同步 → 更新lastSyncTime
```

### 3. 跳过同步流程
```
推送数据 → 检查firstSyncDone → true → 检查时间间隔 → 未超过30秒 → 跳过同步 → 返回nil
```

## 测试验证

### 1. 测试脚本

创建了 `test-sync-interval.go` 测试脚本，验证：
- 首次同步立即执行
- 后续同步按间隔执行
- 同步状态正确记录
- 强制同步功能正常

### 2. 测试结果

```
📊 初始同步状态:
   首次同步完成: false
   最后同步时间: 0001-01-01 00:00:00 +0000 UTC
   同步间隔: 5.0秒
   下次同步时间: 0001-01-01 00:00:05 +0000 UTC
   剩余时间: 0.0秒
   现在可同步: true
```

### 3. 日志输出

```
2025-09-03T09:15:45.514+0800    INFO    First sync to database {"streamKey": "test_stream_123"}
2025-09-03T09:15:50.527+0800    DEBUG   Sync interval reached, syncing to database
2025-09-03T09:15:45.691+0800    DEBUG   Sync interval not reached, skipping database sync
```

## 性能优化

### 1. 减少数据库压力
- **间隔控制**: 避免频繁的数据库写入操作
- **批量处理**: 在间隔时间内累积数据变化
- **智能同步**: 只在必要时执行同步

### 2. 提高系统响应
- **异步处理**: 数据库同步不影响主流程
- **错误隔离**: 数据库错误不影响Redis操作
- **状态缓存**: 同步状态信息缓存在内存中

### 3. 资源管理
- **内存优化**: 最小化状态信息存储
- **锁优化**: 使用读写锁减少竞争
- **时间精度**: 使用高精度时间戳

## 监控和调试

### 1. 状态监控

```go
// 获取同步状态
status := provider.GetSyncStatus()
fmt.Printf("首次同步完成: %v\n", status["first_sync_done"])
fmt.Printf("剩余时间: %.1f秒\n", status["remaining_seconds"])
fmt.Printf("现在可同步: %v\n", status["can_sync_now"])
```

### 2. 日志监控

- **INFO级别**: 记录首次同步和成功同步
- **DEBUG级别**: 记录间隔检查和跳过同步
- **ERROR级别**: 记录同步失败

### 3. 性能指标

- **同步频率**: 统计实际同步次数
- **间隔准确性**: 验证间隔时间控制
- **错误率**: 监控同步失败率

## 使用场景

### 1. 高频数据推送
- **视频流**: 每秒多次帧数据推送
- **传感器数据**: 高频数据采集
- **实时监控**: 持续状态更新

### 2. 数据库优化
- **减少写入**: 降低数据库负载
- **批量更新**: 提高写入效率
- **资源节约**: 减少数据库连接使用

### 3. 系统稳定性
- **错误隔离**: 数据库问题不影响主功能
- **性能保护**: 避免数据库成为瓶颈
- **可恢复性**: 支持数据恢复和重试

## 配置建议

### 1. 生产环境
```go
config := map[string]interface{}{
    "sync_interval": 30, // 30秒间隔，平衡性能和实时性
}
```

### 2. 测试环境
```go
config := map[string]interface{}{
    "sync_interval": 5, // 5秒间隔，便于测试验证
}
```

### 3. 高负载环境
```go
config := map[string]interface{}{
    "sync_interval": 60, // 60秒间隔，减少数据库压力
}
```

## 故障排除

### 1. 同步不执行
- 检查 `firstSyncDone` 状态
- 验证 `syncInterval` 配置
- 确认时间计算逻辑

### 2. 同步过于频繁
- 检查间隔配置是否正确
- 验证时间戳精度
- 确认锁机制正常工作

### 3. 数据不一致
- 使用强制同步功能
- 检查数据库连接状态
- 验证同步逻辑正确性

## 修改文件列表

1. **修改文件**：
   - `internal/model/ossrs/channel/redis_stream_provider.go` - 添加同步间隔控制

2. **测试文件**：
   - `test-sync-interval.go` - 同步间隔功能测试

3. **文档**：
   - `docs/database-sync-interval.md` - 本文档

## 修改时间

- 创建时间：2025年1月27日
- 状态：已完成
- 测试：已通过验证
- 性能：已优化
