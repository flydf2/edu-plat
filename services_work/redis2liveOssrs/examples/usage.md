# Redis2LiveOssrs 使用示例

## 快速开始

### 1. 启动服务

```bash
# 使用启动脚本
./scripts/start.sh

# 或直接运行
./bin/redis2liveOssrs
```

### 2. 检查服务状态

```bash
# 健康检查
curl http://localhost:8080/health

# 服务状态
curl http://localhost:8080/api/v1/service/status
```

### 3. 启动房间推流

```bash
# 启动房间推流
goredis:stream:10_1e76d60919da9f2b41421ff38c9d1511
goredis:stream:room_123
curl -X POST http://localhost:8080/api/v1/rooms/10_1e76d60919da9f2b41421ff38c9d1511/start

# 检查房间状态
curl http://localhost:8080/api/v1/rooms/10_1e76d60919da9f2b41421ff38c9d1511
```

### 4. 向Redis推送测试数据

```bash
# 连接到Redis
redis-cli

# 向Redis Stream推送测试数据
XADD goredis:stream:room_123 * frame_id "test_frame_1" timestamp "2023-12-31T16:00:00Z" data "base64_encoded_video_data" type "video" codec "h264" width 1920 height 1080 bitrate 2000000
```

## API使用示例

### 服务管理

```bash
# 获取服务统计信息
curl http://localhost:8080/api/v1/service/stats

# 启动服务
curl -X POST http://localhost:8080/api/v1/service/start

# 停止服务
curl -X POST http://localhost:8080/api/v1/service/stop
```

### 房间管理

```bash
# 获取所有房间
curl http://localhost:8080/api/v1/rooms

# 获取特定房间状态
curl http://localhost:8080/api/v1/rooms/room_123

# 启动房间推流
curl -X POST http://localhost:8080/api/v1/rooms/room_123/start

# 停止房间推流
curl -X POST http://localhost:8080/api/v1/rooms/room_123/stop
```

## 数据格式示例

### Redis Stream消息格式

```json
{
  "frame_id": "room_123_1640995200000",
  "timestamp": "2021-12-31T16:00:00Z",
  "data": "base64_encoded_h264_video_data",
  "type": "video",
  "codec": "h264",
  "width": 1920,
  "height": 1080,
  "bitrate": 2000000
}
```

### 推流地址

```
rtmp://localhost:1935/live/room_123
```

## 监控和调试

### 查看日志

```bash
# 查看服务日志
tail -f logs/redis2liveOssrs.log

# 查看实时日志
./bin/redis2liveOssrs
```

### 测试脚本

```bash
# 运行测试脚本
./scripts/test.sh
```

## Docker部署

```bash
# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f redis2liveOssrs
```

## 故障排除

### 常见问题

1. **服务启动失败**
   - 检查配置文件 `configs/config.yaml`
   - 确保Redis服务运行
   - 检查端口是否被占用

2. **推流失败**
   - 确保FFmpeg已安装
   - 检查OSSRS服务器地址
   - 验证网络连接

3. **Redis连接失败**
   - 检查Redis服务状态
   - 验证连接配置
   - 检查防火墙设置

### 调试模式

设置日志级别为debug：

```yaml
log:
  level: "debug"
```

## 性能优化

### 配置优化

```yaml
# 增加缓冲区大小
video:
  buffer_size: 2097152  # 2MB

# 调整批处理大小
stream:
  batch_size: 20

# 优化Redis连接
redis:
  pool_size: 20
  min_idle_conns: 10
```

### 监控指标

- 服务状态和运行时间
- 房间数量和活跃状态
- 帧处理统计
- 错误统计和重连次数
- 内存和CPU使用情况
