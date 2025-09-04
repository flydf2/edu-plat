# Redis2LiveOssrs

一个基于Golang的Redis视频流消费服务，使用FFmpeg goav将二进制视频流推送到OSSRS服务器。

## 功能特性

- 🔄 **Redis Stream消费**: 从Redis Stream中消费视频帧数据
- 📹 **FFmpeg推流**: 使用FFmpeg goav将视频流推送到OSSRS
- 🏠 **房间管理**: 支持多房间推流管理
- 📊 **实时监控**: 提供HTTP API进行服务监控和管理
- 🔧 **配置灵活**: 支持YAML配置文件
- 📝 **日志记录**: 完整的日志记录和错误处理
- 🚀 **高性能**: 异步处理和缓冲区管理

## 系统架构

```
Redis Stream → Redis Consumer → Video Frame Processing → FFmpeg Streamer → OSSRS Server
                    ↓
              HTTP API Server (监控和管理)
```

## 环境要求

- Go 1.21+
- Redis 6.0+
- FFmpeg 4.0+
- OSSRS服务器

## 安装和运行

### 1. 克隆项目

```bash
git clone <repository-url>
cd redis2liveOssrs
```

### 2. 安装依赖

```bash
# 安装Go依赖
go mod tidy

# 安装FFmpeg (macOS)
brew install ffmpeg

# 安装FFmpeg (Ubuntu)
sudo apt-get install ffmpeg

# 安装Redis (macOS)
brew install redis

# 安装Redis (Ubuntu)
sudo apt-get install redis-server
```

### 3. 配置服务

编辑 `configs/config.yaml` 文件：

```yaml
# Redis配置
redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0

# OSSRS推流配置
ossrs:
  rtmp_url: "rtmp://localhost:1935/live"
  timeout: "30s"
  retry_count: 3

# 视频处理配置
video:
  codec: "h264"
  width: 1920
  height: 1080
  fps: 30
  bitrate: 2000000
```

### 4. 启动服务

```bash
# 使用启动脚本
./scripts/start.sh

# 或直接运行
go run cmd/main.go
```

## API接口

### 健康检查

```bash
GET /health
```

### 服务管理

```bash
# 获取服务状态
GET /api/v1/service/status

# 启动服务
POST /api/v1/service/start

# 停止服务
POST /api/v1/service/stop

# 获取服务统计
GET /api/v1/service/stats
```

### 房间管理

```bash
# 获取所有房间
GET /api/v1/rooms

# 获取房间状态
GET /api/v1/rooms/{room_id}

# 启动房间推流
POST /api/v1/rooms/{room_id}/start

# 停止房间推流
POST /api/v1/rooms/{room_id}/stop
```

## 数据格式

### Redis Stream消息格式

```json
{
  "frame_id": "room_123_1640995200000",
  "timestamp": "2021-12-31T16:00:00Z",
  "data": "base64_encoded_video_data",
  "type": "video",
  "codec": "h264",
  "width": 1920,
  "height": 1080,
  "bitrate": 2000000
}
```

### 推流地址格式

```
rtmp://localhost:1935/live/{room_id}
```

## 配置说明

### Redis配置

- `host`: Redis服务器地址
- `port`: Redis服务器端口
- `password`: Redis密码（可选）
- `db`: Redis数据库编号
- `pool_size`: 连接池大小
- `max_retries`: 最大重试次数

### OSSRS配置

- `rtmp_url`: OSSRS服务器RTMP地址
- `timeout`: 连接超时时间
- `retry_count`: 重连次数
- `retry_interval`: 重连间隔

### 视频配置

- `codec`: 视频编码格式（h264）
- `width`: 视频宽度
- `height`: 视频高度
- `fps`: 帧率
- `bitrate`: 比特率
- `buffer_size`: 缓冲区大小

## 监控和日志

### 日志文件

- 位置: `logs/redis2liveOssrs.log`
- 格式: JSON格式
- 级别: info, warn, error, debug

### 监控指标

- 服务状态
- 房间数量
- 推流状态
- 帧处理统计
- 错误统计

## 故障排除

### 常见问题

1. **Redis连接失败**
   - 检查Redis服务是否运行
   - 验证连接配置
   - 检查网络连接

2. **FFmpeg推流失败**
   - 检查FFmpeg是否正确安装
   - 验证OSSRS服务器地址
   - 检查网络连接

3. **视频帧处理错误**
   - 检查数据格式是否正确
   - 验证视频编码参数
   - 查看详细错误日志

### 调试模式

设置日志级别为debug：

```yaml
log:
  level: "debug"
```

## 开发指南

### 项目结构

```
redis2liveOssrs/
├── cmd/                    # 主程序入口
├── internal/              # 内部包
│   ├── api/              # HTTP API
│   ├── config/           # 配置管理
│   ├── logger/           # 日志管理
│   ├── models/           # 数据模型
│   ├── redis/            # Redis客户端
│   ├── service/          # 业务逻辑
│   └── streamer/         # FFmpeg推流
├── configs/              # 配置文件
├── scripts/              # 启动脚本
├── docs/                 # 文档
└── logs/                 # 日志文件
```

### 添加新功能

1. 在相应的包中添加新功能
2. 更新API接口
3. 添加配置选项
4. 更新文档

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request来改进这个项目。

## 联系方式

如有问题，请通过以下方式联系：

- 提交Issue
- 发送邮件
- 项目讨论区
