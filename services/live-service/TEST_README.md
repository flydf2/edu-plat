# WebSocket v2 推流测试说明

## 概述

本文档说明如何使用测试脚本来验证WebSocket v2的RTMP和WebRTC推流功能。

## 测试脚本

### 1. RTMP推流测试 (`test-rtmp-push.js`)

测试RTMP推流功能，包括：
- 建立WebSocket连接
- 发送开始推流消息
- 接收推流状态响应
- 发送停止推流消息

**使用方法：**
```bash
node test-rtmp-push.js
```

**测试流程：**
1. 连接到推流端点：`ws://localhost:8098/api/v2/live/ws/publish/{streamKey}`
2. 发送开始推流消息
3. 等待推流成功响应
4. 3秒后自动发送停止推流消息
5. 8秒后自动关闭连接

### 2. WebRTC推流测试 (`test-webrtc-push.js`)

测试WebRTC推流功能，包括：
- 建立WebSocket连接
- 发送开始推流消息
- 接收推流准备就绪响应
- 发送WebRTC Offer消息
- 接收WebRTC Answer响应

**使用方法：**
```bash
node test-webrtc-push.js
```

**测试流程：**
1. 连接到推流端点：`ws://localhost:8098/api/v2/live/ws/publish/{streamKey}`
2. 发送开始推流消息
3. 等待推流准备就绪响应
4. 发送WebRTC Offer消息
5. 等待WebRTC Answer响应
6. 5秒后自动关闭连接

### 3. 推流格式上报测试 (`test-stream-format.js`)

测试推流格式上报功能，包括：
- 建立WebSocket连接
- 上报完整的推流格式信息
- 接收格式上报确认
- 测试格式信息管理功能

**使用方法：**
```bash
node test-stream-format.js
```

**测试流程：**
1. 连接到推流端点：`ws://localhost:8080/api/v1/live/ws/publish/{streamKey}`
2. 发送推流格式上报消息
3. 等待格式上报确认响应
4. 3秒后自动关闭连接

**格式上报消息示例：**
```json
{
    "type": "stream_format",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "video_codec": "H.264",
    "audio_codec": "AAC",
    "video_bitrate": 2500,
    "audio_bitrate": 128,
    "video_width": 1920,
    "video_height": 1080,
    "frame_rate": 30,
    "sample_rate": 44100,
    "channels": 2,
    "container": "MP4"
}
```

### 4. 连接信息自动发送测试 (`test-connection-info.js`)

测试连接成功后自动接收房间信息和推流格式信息的功能，包括：
- 建立WebSocket连接
- 自动接收连接成功消息
- 自动接收房间信息
- 自动接收推流格式信息（如果存在）

**使用方法：**
```bash
node test-connection-info.js
```

**测试流程：**
1. 连接到推流端点：`ws://localhost:8080/api/v1/live/ws/publish/{streamKey}`
2. 自动接收连接成功消息
3. 自动接收房间信息
4. 自动接收推流格式信息（如果之前已上报）
5. 3秒后自动关闭连接

**预期接收消息：**
- `connected` - 连接成功消息
- `room_info` - 房间信息
- `stream_format_info` - 推流格式信息（如果存在）

### 5. Publisher消息兼容性测试 (`test-publisher-message.js`)

测试publisher类型消息的兼容性，包括：
- 建立WebSocket连接
- 发送publisher join消息
- 接收推流者加入确认
- 发送publisher leave消息
- 接收推流者离开确认

**使用方法：**
```bash
node test-publisher-message.js
```

**测试流程：**
1. 连接到推流端点：`ws://localhost:8080/api/v1/live/ws/publish/{streamKey}`
2. 等待连接信息接收完成
3. 发送publisher join消息
4. 等待推流者加入确认
5. 发送publisher leave消息
6. 等待推流者离开确认
7. 自动关闭连接

**测试消息格式：**
```json
{
    "type": "publisher",
    "action": "join",
    "room_id": "1756192783_9bf75d38",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "timestamp": 1756345270957
}
```

**预期响应消息：**
- `publisher_joined` - 推流者加入确认
- `publisher_left` - 推流者离开确认
- `publisher_status` - 推流者状态广播（给观看者）

### 6. 推流到OSSRS测试 (`test-streaming-to-ossrs.js`)

测试实际的音视频数据推流到OSSRS服务器的功能。

**使用方法：**
```bash
node test-streaming-to-ossrs.js
```

**测试内容：**
- 建立WebSocket连接
- 启动RTMP推流
- 发送模拟音视频数据
- 验证推流状态和数据处理
- 停止推流并关闭连接

**测试流程：**
1. 连接到推流端点：`ws://localhost:8080/api/v1/live/ws/publish/{streamKey}`
2. 等待连接信息接收完成
3. 发送RTMP推流开始消息
4. 等待推流启动确认
5. 发送模拟音视频数据包
6. 停止推流并关闭连接

**预期响应消息：**
- `connected` - 连接成功消息
- `room_info` - 房间信息
- `rtmp_push_started` - RTMP推流启动成功
- 二进制数据确认（音视频数据推流）

**注意事项：**
- 当前实现为框架代码，实际推流需要完善音视频格式转换
- 需要OSSRS服务器运行在 `localhost:1935`
- 测试会发送模拟的音视频数据包

### 7. WebRTC数据通道测试 (`test-webrtc-data-channel.js`)

测试WebRTC数据通道的创建、管理和数据传输功能。

**使用方法：**
```bash
node test-webrtc-data-channel.js
```

**测试内容：**
- 建立WebSocket连接
- 启动WebRTC推流
- 等待数据通道就绪
- 通过数据通道发送音视频数据
- 验证数据传输状态
- 停止推流并关闭连接

**测试流程：**
1. 连接到推流端点：`ws://localhost:8080/api/v1/live/ws/publish/{streamKey}`
2. 等待连接信息接收完成
3. 发送WebRTC推流开始消息
4. 等待数据通道就绪消息
5. 通过数据通道发送模拟音视频数据包
6. 停止推流并关闭连接

**预期响应消息：**
- `connected` - 连接成功消息
- `room_info` - 房间信息
- `webrtc_push_started` - WebRTC推流启动成功
- `webrtc_data_channel_ready` - 数据通道就绪
- `webrtc_connected` - WebRTC连接建立
- 二进制数据确认（音视频数据推流）

**技术特点：**
- 数据通道复用，避免重复创建
- 状态管理，确保数据通道就绪
- 错误处理，自动清理异常连接
- 线程安全，支持并发访问

## 前置条件

### 1. 安装依赖
```bash
npm install ws
```

### 2. 启动服务
确保live-service服务正在运行：
```bash
go run cmd/http/main.go
```

### 3. 检查端口
确保服务监听在正确的端口上（默认8098）

## 测试消息格式

### RTMP推流消息
```json
{
    "type": "rtmp_push",
    "data": {
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "action": "start"
    }
}
```

### WebRTC推流消息
```json
{
    "type": "webrtc_push",
    "data": {
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "action": "start"
    }
}
```

## 预期响应

### 成功响应

#### RTMP推流开始
```json
{
    "type": "rtmp_push_started",
    "payload": {
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "rtmp_url": "rtmp://localhost:1935/live/10_1e76d60919da9f2b41421ff38c9d1511"
    },
    "timestamp": 1640995200
}
```

#### WebRTC推流开始
```json
{
    "type": "webrtc_push_started",
    "payload": {
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "webrtc_port": "8000"
    },
    "timestamp": 1640995200
}
```

### 错误响应
```json
{
    "type": "error",
    "payload": "错误描述信息",
    "timestamp": 1640995200
}
```

## 常见问题

### 1. 连接失败
- 检查服务是否正在运行
- 确认端口号是否正确
- 检查防火墙设置

### 2. 推流失败
- 确认streamKey是否有效
- 检查SRS服务是否正常运行
- 查看服务端日志

### 3. 消息解析失败
- 确认消息格式是否正确
- 检查JSON语法
- 验证字段名称

## 调试技巧

### 1. 启用详细日志
在服务端启用详细日志输出，查看消息处理过程

### 2. 使用浏览器开发者工具
在浏览器中测试WebSocket连接，查看网络面板

### 3. 检查服务状态
使用统计接口查看连接状态：
```
GET /api/v2/live/stats
```

## 扩展测试

### 1. 并发测试
可以同时运行多个测试脚本，测试并发推流

### 2. 压力测试
修改脚本增加消息频率，测试服务性能

### 3. 异常测试
测试各种异常情况，如无效消息、连接断开等

## 总结

通过这些测试脚本，可以验证WebSocket v2推流功能的正确性，确保：
- 消息格式正确
- 推流流程完整
- 错误处理得当
- 响应及时准确

建议在开发过程中经常运行这些测试，确保功能稳定。
