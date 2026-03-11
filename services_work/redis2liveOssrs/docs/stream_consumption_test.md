# Redis Stream 消费测试指南

## 概述

本文档介绍如何测试Redis Stream `goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511` 的数据消费功能。

## 测试脚本

### 1. 快速消费测试脚本

**文件**: `scripts/quick_consume_test.sh`

这是最简单的测试脚本，专门用于测试您指定的Redis Stream。

```bash
./scripts/quick_consume_test.sh
```

**功能**:
- 检查Redis Stream是否存在和消息数量
- 查看最新消息内容
- 检查服务状态
- 启动房间推流
- 实时监控消费进度
- 显示最终结果

### 2. 完整消费测试脚本

**文件**: `scripts/test_consume_stream.sh`

这是功能更全面的测试脚本，包含服务启动和完整监控。

```bash
./scripts/test_consume_stream.sh
```

**功能**:
- 自动启动服务（如果未运行）
- 完整的消费监控
- 详细的日志记录
- 服务统计信息

### 3. 测试数据推送脚本

**文件**: `scripts/push_test_data.sh`

用于向Redis Stream推送测试数据。

```bash
./scripts/push_test_data.sh
```

**功能**:
- 推送单条或批量测试消息
- 自定义消息数量
- 查看Stream状态
- 清空Stream数据

## 测试步骤

### 步骤1: 检查Redis Stream

```bash
# 检查Stream是否存在
redis-cli EXISTS goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511

# 查看消息数量
redis-cli XLEN goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511

# 查看最新消息
redis-cli XREVRANGE goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511 + - COUNT 5
```

### 步骤2: 启动服务

```bash
# 启动服务
./scripts/start.sh

# 或者直接运行
./bin/redis2liveOssrs
```

### 步骤3: 运行消费测试

```bash
# 快速测试
./scripts/quick_consume_test.sh

# 或者完整测试
./scripts/test_consume_stream.sh
```

### 步骤4: 手动测试（可选）

如果需要推送更多测试数据：

```bash
# 推送测试数据
./scripts/push_test_data.sh
```

## 预期结果

### 成功情况

1. **服务启动**: 服务正常启动，API接口可访问
2. **房间启动**: 房间推流成功启动
3. **消息消费**: Stream中的消息被逐步消费
4. **推流正常**: FFmpeg推流器正常工作
5. **监控显示**: 实时显示消费进度和统计信息

### 输出示例

```
快速消费测试脚本
======================

Stream Key: goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511
Room ID: 10_1e76d60919da9f2b41421ff38c9d1511

1. 检查Redis Stream...
✓ Stream中有 100 条消息

2. 查看最新消息...
最新3条消息:
1) 1) "1640995200000-0"
   2) 1) "frame_data"
      2) "{\"frame_id\":\"frame_1\",\"data\":\"...\",\"type\":\"video\"}"

3. 检查服务状态...
✓ 服务正在运行

4. 启动房间推流...
响应: {"message":"Room started successfully","room_id":"10_1e76d60919da9f2b41421ff38c9d1511","timestamp":1640995200}
✓ 房间推流启动成功

5. 等待消费消息...
监控消费进度 (按Ctrl+C停止)...
[00:05] 已消费: 50/100 (50%) 速度: 10 msg/s 剩余: 50
[00:10] 已消费: 100/100 (100%) 速度: 10 msg/s 剩余: 0
✓ 所有消息已消费完成！

6. 最终检查...
最终剩余消息数: 0
房间状态: {"room_id":"10_1e76d60919da9f2b41421ff38c9d1511","status":"active",...}
🎉 测试成功！所有消息已消费完成
```

## 故障排除

### 常见问题

1. **Redis连接失败**
   ```
   错误: Redis服务未运行
   解决: 启动Redis服务 redis-server
   ```

2. **服务未运行**
   ```
   错误: 服务未运行
   解决: 运行 ./scripts/start.sh
   ```

3. **Stream中没有消息**
   ```
   错误: Stream中没有消息
   解决: 使用 ./scripts/push_test_data.sh 推送测试数据
   ```

4. **消费停止**
   ```
   警告: 消费似乎停止了
   解决: 检查服务日志，重启服务
   ```

### 调试命令

```bash
# 查看服务日志
tail -f logs/redis2liveOssrs.log

# 检查服务健康状态
curl http://localhost:8080/health

# 查看房间状态
curl http://localhost:8080/api/v1/rooms/10_1e76d60919da9f2b41421ff38c9d1511

# 查看服务统计
curl http://localhost:8080/api/v1/service/stats

# 手动消费一条消息
redis-cli XREADGROUP GROUP video_consumers consumer_1 COUNT 1 STREAMS goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511 >
```

## 性能监控

### 关键指标

- **消费速度**: 每秒消费的消息数量
- **剩余消息**: Stream中未消费的消息数量
- **错误率**: 消费失败的消息比例
- **推流状态**: FFmpeg推流器的连接状态

### 监控命令

```bash
# 实时监控消费
watch -n 1 'redis-cli XLEN goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511'

# 查看服务统计
curl -s http://localhost:8080/api/v1/service/stats | jq

# 查看房间统计
curl -s http://localhost:8080/api/v1/rooms/10_1e76d60919da9f2b41421ff38c9d1511 | jq
```

## 注意事项

1. **数据格式**: 确保Stream中的消息格式符合预期
2. **网络连接**: 确保OSSRS服务器可访问
3. **FFmpeg**: 确保系统已安装FFmpeg
4. **资源限制**: 监控内存和CPU使用情况
5. **日志级别**: 可以调整日志级别进行详细调试

## 相关文件

- `scripts/quick_consume_test.sh` - 快速消费测试
- `scripts/test_consume_stream.sh` - 完整消费测试
- `scripts/push_test_data.sh` - 测试数据推送
- `docs/stream_consumption_test.md` - 本测试指南
