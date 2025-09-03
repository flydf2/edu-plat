# WebSocket v2 推流处理器使用说明

## 🚀 快速开始

### 1. 启动SRS服务器

首先确保SRS服务器正在运行：

```bash
# 使用提供的脚本启动SRS
./scripts/start-srs-custom.sh
```

### 2. 启动WebSocket v2服务器

```bash
# 编译并运行
go build start-websocketv2-server.go
./start-websocketv2-server

# 或者直接运行
go run start-websocketv2-server.go
```

### 3. 访问Web界面

打开浏览器访问：http://localhost:8080

## 📱 功能特性

### RTMP推流支持
- ✅ 支持推流到SRS服务器的1935端口
- ✅ 自动管理RTMP连接
- ✅ 支持推流开始/停止操作

### WebRTC推流支持
- ✅ 支持推流到SRS服务器的8000端口
- ✅ 支持SDP Offer/Answer协商
- ✅ 自动管理WebRTC连接

### WebSocket通信
- ✅ 实时双向通信
- ✅ JSON消息格式
- ✅ 连接状态监控

## 🔌 API接口

### WebSocket连接
```
ws://localhost:8080/ws/v2
```

### 统计信息
```
http://localhost:8080/stats
```

## 📨 消息格式

### RTMP推流消息

#### 开始推流
```json
{
    "type": "rtmp_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "start"
    }
}
```

#### 停止推流
```json
{
    "type": "rtmp_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "stop"
    }
}
```

### WebRTC推流消息

#### 开始推流
```json
{
    "type": "webrtc_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "start"
    }
}
```

#### 发送Offer
```json
{
    "type": "webrtc_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "offer",
        "sdp": "v=0\\r\\no=- 0 2 IN IP4 127.0.0.1\\r\\n..."
    }
}
```

#### 停止推流
```json
{
    "type": "webrtc_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "stop"
    }
}
```

### 系统消息

#### Ping/Pong
```json
{"type": "ping"}
```

## 🧪 测试

### JavaScript客户端测试

```bash
# 安装依赖
npm install ws

# 运行测试
node test-websocketv2-client.js
```

### Go测试

```bash
# 运行所有测试
go test ./internal/handler -v

# 只运行WebSocket v2测试
go test ./internal/handler/websocketv2_handler_test.go ./internal/handler/websocketv2_handler.go -v
```

## 🎯 推流地址

### RTMP推流
```
rtmp://localhost:1935/live/{stream_key}
```

### WebRTC推流
```
webrtc://localhost:8000/live/{stream_key}
```

### HLS播放
```
http://localhost:7080/live/{stream_key}.m3u8
```

## 📊 监控和统计

### 实时统计
- WebSocket客户端数量
- RTMP推流数量
- WebRTC推流数量
- 连接时间戳

### 日志输出
- 连接建立/断开
- 推流开始/停止
- 错误信息
- 性能统计

## 🔧 配置说明

### 端口配置
- **WebSocket服务器**: 8080
- **SRS RTMP**: 1935
- **SRS WebRTC**: 8000
- **SRS HLS**: 7080
- **SRS API**: 1985

### 环境要求
- Go 1.23+
- SRS 4.x
- 支持WebSocket的客户端

## 🚨 注意事项

### 安全性
- 生产环境应限制WebSocket来源
- 添加身份验证机制
- 限制推流数量和带宽

### 性能
- 使用goroutine处理并发
- 及时清理断开的连接
- 监控内存使用情况

### 错误处理
- 网络异常自动重试
- 详细的错误日志
- 优雅的错误恢复

## 📚 相关文档

- [SRS官方文档](https://github.com/ossrs/srs)
- [WebRTC规范](https://webrtc.org/)
- [RTMP协议](https://en.wikipedia.org/wiki/Real-Time_Messaging_Protocol)

## 🤝 贡献

欢迎提交Issue和Pull Request来改进这个项目！

## �� 许可证

本项目采用MIT许可证。
