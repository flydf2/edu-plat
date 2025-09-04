# Redis2LiveOssrs 项目总结

## 项目概述

Redis2LiveOssrs 是一个基于Golang开发的Redis视频流消费服务，专门用于从Redis Stream中消费二进制视频流数据，并使用FFmpeg将视频流推送到OSSRS服务器。

## 核心功能

### ✅ 已完成功能

1. **Redis Stream消费**
   - 从Redis Stream中消费视频帧数据
   - 支持消费者组和批量处理
   - 自动重连和错误处理
   - 统计信息收集

2. **FFmpeg推流**
   - 使用系统调用FFmpeg进行视频推流
   - 支持H.264编码格式
   - 自动重连机制
   - 缓冲区管理

3. **房间管理**
   - 支持多房间推流管理
   - 动态房间创建和销毁
   - 房间状态监控

4. **HTTP API服务**
   - RESTful API接口
   - 服务管理接口
   - 房间管理接口
   - 健康检查接口

5. **配置管理**
   - YAML配置文件支持
   - 灵活的配置选项
   - 默认配置值

6. **日志系统**
   - 结构化日志记录
   - 多级别日志支持
   - 文件和控制台输出

7. **监控和统计**
   - 实时服务状态监控
   - 帧处理统计
   - 错误统计
   - 性能指标

## 技术架构

### 系统架构图

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Redis Stream  │───▶│  Redis Consumer │───▶│  Stream Service │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                                       │
                                                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   OSSRS Server  │◀───│ FFmpeg Streamer │◀───│  Video Frames   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                                       ▲
                                                       │
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   HTTP Client   │───▶│  HTTP API Server│───▶│  Service Monitor│
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 数据流程

1. **数据输入**: Redis Stream中的视频帧数据
2. **数据消费**: Redis消费者从Stream中读取数据
3. **数据处理**: 解析视频帧数据，提取房间信息
4. **推流处理**: 使用FFmpeg将视频帧推送到OSSRS
5. **状态监控**: 通过HTTP API提供监控接口

## 项目结构

```
redis2liveOssrs/
├── cmd/                    # 主程序入口
│   └── main.go            # 主程序
├── internal/              # 内部包
│   ├── api/              # HTTP API服务器
│   ├── config/           # 配置管理
│   ├── logger/           # 日志管理
│   ├── models/           # 数据模型
│   ├── redis/            # Redis客户端
│   ├── service/          # 业务逻辑
│   └── streamer/         # FFmpeg推流
├── configs/              # 配置文件
├── scripts/              # 启动脚本
├── examples/             # 使用示例
├── docs/                 # 文档
├── logs/                 # 日志文件目录
├── go.mod                # Go模块文件
├── go.sum                # Go依赖锁定文件
├── Dockerfile            # Docker构建文件
├── docker-compose.yml    # Docker Compose配置
├── srs.conf              # SRS配置文件
└── README.md             # 项目说明文档
```

## 技术栈

- **语言**: Go 1.21+
- **Redis客户端**: go-redis/v9
- **HTTP路由**: gorilla/mux
- **日志**: zap
- **配置**: viper
- **FFmpeg**: 系统调用
- **容器化**: Docker

## 部署方式

### 1. 直接运行
```bash
./scripts/start.sh
```

### 2. Docker部署
```bash
docker-compose up -d
```

## API接口

### 服务管理
- `GET /health` - 健康检查
- `GET /api/v1/service/status` - 获取服务状态
- `POST /api/v1/service/start` - 启动服务
- `POST /api/v1/service/stop` - 停止服务
- `GET /api/v1/service/stats` - 获取服务统计

### 房间管理
- `GET /api/v1/rooms` - 获取所有房间
- `GET /api/v1/rooms/{room_id}` - 获取房间状态
- `POST /api/v1/rooms/{room_id}/start` - 启动房间推流
- `POST /api/v1/rooms/{room_id}/stop` - 停止房间推流

## 配置说明

### 主要配置项

```yaml
# 服务器配置
server:
  name: "redis2liveOssrs"
  port: 8080
  host: "0.0.0.0"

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

## 推流地址格式

```
rtmp://localhost:1935/live/{room_id}
```

## 监控和日志

- **日志文件**: `logs/redis2liveOssrs.log`
- **日志格式**: JSON格式
- **监控接口**: HTTP API
- **健康检查**: `/health` 端点

## 测试和验证

### 测试脚本
```bash
./scripts/test.sh
```

### 手动测试
1. 启动服务
2. 检查健康状态
3. 启动房间推流
4. 向Redis推送测试数据
5. 验证推流状态

## 性能特性

- **异步处理**: 使用goroutine进行并发处理
- **缓冲区管理**: 防止内存溢出
- **连接池**: Redis连接复用
- **自动重连**: 网络异常自动恢复
- **优雅关闭**: 支持信号处理和资源清理

## 安全考虑

- **输入验证**: 验证Redis数据格式
- **错误处理**: 完善的错误处理机制
- **资源限制**: 缓冲区大小限制
- **日志记录**: 详细的操作日志

## 扩展性

- **模块化设计**: 清晰的模块分离
- **配置驱动**: 灵活的配置选项
- **API接口**: 标准化的RESTful接口
- **容器化**: 支持Docker部署

## 未来改进方向

1. **功能增强**
   - 支持更多视频编码格式
   - 添加音频流处理
   - 支持视频转码
   - 添加WebSocket实时监控

2. **性能优化**
   - 支持集群部署
   - 添加负载均衡
   - 优化内存使用
   - 提高并发处理能力

3. **监控增强**
   - 添加Prometheus指标
   - 集成Grafana仪表板
   - 添加告警机制
   - 性能分析工具

4. **安全加固**
   - 添加认证授权
   - 数据加密传输
   - 访问控制
   - 审计日志

## 总结

Redis2LiveOssrs 项目成功实现了一个完整的Redis视频流消费和推流服务，具备以下特点：

- ✅ **功能完整**: 涵盖了从数据消费到推流的完整流程
- ✅ **架构清晰**: 模块化设计，职责分离明确
- ✅ **易于部署**: 支持多种部署方式
- ✅ **监控完善**: 提供完整的监控和日志功能
- ✅ **扩展性强**: 支持未来功能扩展
- ✅ **文档齐全**: 提供详细的使用文档和示例

该项目可以作为视频流处理服务的基础框架，为后续的功能扩展和性能优化提供了良好的基础。
