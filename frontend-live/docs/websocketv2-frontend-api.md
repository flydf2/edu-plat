# WebSocket v2 前端对接文档

## 概述

本文档详细介绍了WebSocket v2的前端对接方法，包括连接方式、消息格式、推流流程和观看流程。

## 基本信息

- **服务地址**: `ws://localhost:8098/api/v2/live/ws`
- **推流端点**: `ws://localhost:8098/api/v2/live/ws/publish/{streamKey}`
- **观看端点**: `ws://localhost:8098/api/v2/live/ws/watch/{roomId}`
- **协议版本**: WebSocket v2
- **数据格式**: JSON

## 连接方式

### 1. 通用连接
```javascript
const ws = new WebSocket('ws://localhost:8098/api/v2/live/ws');
```

### 2. 推流连接
```javascript
const streamKey = 'live_stream_001';
const ws = new WebSocket(`ws://localhost:8098/api/v2/live/ws/publish/${streamKey}`);
```

### 3. 观看连接
```javascript
const roomId = 'room_001';
const ws = new WebSocket(`ws://localhost:8098/api/v2/live/ws/watch/${roomId}`);
```

## 消息体格式

### 基础消息结构

所有消息都遵循以下基础结构：
```json
{
    "type": "消息类型",
    "payload": "消息内容",
    "timestamp": 1640995200
}
```

### 1. 连接成功消息

**接收消息**：
```json
{
    "type": "connected",
    "payload": "WebSocket v2 streaming connection established",
    "timestamp": 1640995200
}
```

**字段说明**：
- `type`: 消息类型，固定为 "connected"
- `payload`: 连接成功提示信息
- `timestamp`: 时间戳（Unix时间戳）

### 2. 房间信息消息

**接收消息**（观看连接时）：
```json
{
    "type": "room_info",
    "payload": {
        "room_id": "room_001",
        "title": "直播房间标题",
        "description": "房间描述",
        "stream_key": "live_stream_001",
        "status": "live",
        "viewer_count": 10
    },
    "timestamp": 1640995200
}
```

**字段说明**：
- `type`: 消息类型，固定为 "room_info"
- `payload`: 房间详细信息对象
- `timestamp`: 时间戳

### 3. 心跳消息

**接收消息**：
```json
{
    "type": "heartbeat",
    "payload": 1640995200,
    "timestamp": 1640995200
}
```

**字段说明**：
- `type`: 消息类型，固定为 "heartbeat"
- `payload`: 心跳时间戳
- `timestamp`: 消息时间戳

## 推流消息格式

### 1. RTMP推流消息

#### 开始RTMP推流
**发送消息**：
```json
{
    "type": "rtmp_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "start"
    }
}
```

**成功响应**：
```json
{
    "type": "rtmp_push_started",
    "payload": {
        "stream_key": "live_stream_001",
        "rtmp_url": "rtmp://localhost:1935/live/live_stream_001"
    },
    "timestamp": 1640995200
}
```

#### 停止RTMP推流
**发送消息**：
```json
{
    "type": "rtmp_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "stop"
    }
}
```

### 2. WebRTC推流消息

#### 开始WebRTC推流
**发送消息**：
```json
{
    "type": "webrtc_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "start"
    }
}
```

**成功响应**：
```json
{
    "type": "webrtc_push_started",
    "payload": {
        "stream_key": "live_stream_001",
        "webrtc_port": "8000"
    },
    "timestamp": 1640995200
}
```

#### 发送WebRTC Offer
**发送消息**：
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

**成功响应**：
```json
{
    "type": "webrtc_answer",
    "payload": {
        "stream_key": "live_stream_001",
        "sdp": "v=0\\r\\no=- 0 2 IN IP4 127.0.0.1\\r\\n..."
    },
    "timestamp": 1640995200
}
```

#### 停止WebRTC推流
**发送消息**：
```json
{
    "type": "webrtc_push",
    "data": {
        "stream_key": "live_stream_001",
        "action": "stop"
    }
}
```

### 3. 通用推流消息

#### 初始化推流
**发送消息**：
```json
{
    "type": "init"
}
```

**成功响应**：
```json
{
    "type": "stream-ready",
    "payload": "Streaming service is ready",
    "timestamp": 1640995200
}
```

#### 开始推流
**发送消息**：
```json
{
    "type": "start"
}
```

**成功响应**：
```json
{
    "type": "stream-started",
    "payload": "Streaming started",
    "timestamp": 1640995200
}
```

#### 停止推流
**发送消息**：
```json
{
    "type": "stop"
}
```

**成功响应**：
```json
{
    "type": "stream-stopped",
    "payload": "Streaming stopped",
    "timestamp": 1640995200
}
```

### 4. 心跳检测

**发送消息**：
```json
{
    "type": "ping"
}
```

**响应消息**：
```json
{
    "type": "pong",
    "timestamp": 1640995200
}
```

## 错误消息格式

### 通用错误消息
```json
{
    "type": "error",
    "payload": "错误描述信息",
    "timestamp": 1640995200
}
```

### 具体错误示例

#### RTMP连接失败
```json
{
    "type": "error",
    "payload": "RTMP连接失败",
    "timestamp": 1640995200
}
```

#### 推流已在进行中
```json
{
    "type": "error",
    "payload": "推流已在进行中",
    "timestamp": 1640995200
}
```

#### 无效的推流操作
```json
{
    "type": "error",
    "payload": "无效的RTMP推流操作",
    "timestamp": 1640995200
}
```

## 状态变化消息

### 1. 直播开始通知
```json
{
    "type": "stream_started",
    "payload": "Live streaming started",
    "timestamp": 1640995200
}
```

### 2. 直播结束通知
```json
{
    "type": "stream_stopped",
    "payload": "Live streaming ended",
    "timestamp": 1640995200
}
```

### 3. WebRTC连接状态变化
```json
{
    "type": "webrtc_connected",
    "payload": {
        "stream_key": "live_stream_001"
    },
    "timestamp": 1640995200
}
```

## 完整示例代码

### 1. RTMP推流示例

```javascript
class RTMPStreamer {
    constructor(streamKey) {
        this.streamKey = streamKey;
        this.ws = null;
        this.isStreaming = false;
    }

    connect() {
        this.ws = new WebSocket(`ws://localhost:8098/api/v2/live/ws/publish/${this.streamKey}`);
        
        this.ws.onopen = () => {
            console.log('WebSocket连接已建立');
        };

        this.ws.onmessage = (event) => {
            const message = JSON.parse(event.data);
            this.handleMessage(message);
        };

        this.ws.onerror = (error) => {
            console.error('WebSocket错误:', error);
        };

        this.ws.onclose = () => {
            console.log('WebSocket连接已关闭');
        };
    }

    handleMessage(message) {
        switch (message.type) {
            case 'connected':
                console.log('连接成功:', message.payload);
                break;
            case 'rtmp_push_started':
                console.log('RTMP推流开始:', message.payload);
                this.isStreaming = true;
                break;
            case 'error':
                console.error('错误:', message.payload);
                break;
        }
    }

    startStream() {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            const message = {
                type: 'rtmp_push',
                data: {
                    stream_key: this.streamKey,
                    action: 'start'
                }
            };
            this.ws.send(JSON.stringify(message));
        }
    }

    stopStream() {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            const message = {
                type: 'rtmp_push',
                data: {
                    stream_key: this.streamKey,
                    action: 'stop'
                }
            };
            this.ws.send(JSON.stringify(message));
        }
    }

    disconnect() {
        if (this.ws) {
            this.ws.close();
        }
    }
}

// 使用示例
const streamer = new RTMPStreamer('live_stream_001');
streamer.connect();

// 开始推流
setTimeout(() => {
    streamer.startStream();
}, 1000);

// 停止推流
setTimeout(() => {
    streamer.stopStream();
}, 10000);
```

### 2. WebRTC推流示例

```javascript
class WebRTCStreamer {
    constructor(streamKey) {
        this.streamKey = streamKey;
        this.ws = null;
        this.peerConnection = null;
        this.localStream = null;
    }

    async connect() {
        this.ws = new WebSocket(`ws://localhost:8098/api/v2/live/ws/publish/${this.streamKey}`);
        
        this.ws.onopen = () => {
            console.log('WebSocket连接已建立');
        };

        this.ws.onmessage = (event) => {
            const message = JSON.parse(event.data);
            this.handleMessage(message);
        };
    }

    handleMessage(message) {
        switch (message.type) {
            case 'connected':
                console.log('连接成功:', message.payload);
                break;
            case 'webrtc_push_started':
                console.log('WebRTC推流准备就绪:', message.payload);
                this.startWebRTCStream();
                break;
            case 'webrtc_answer':
                console.log('收到WebRTC应答:', message.payload);
                this.handleAnswer(message.payload.sdp);
                break;
            case 'error':
                console.error('错误:', message.payload);
                break;
        }
    }

    async startWebRTCStream() {
        try {
            // 获取用户媒体流
            this.localStream = await navigator.mediaDevices.getUserMedia({
                video: true,
                audio: true
            });

            // 创建PeerConnection
            this.peerConnection = new RTCPeerConnection({
                iceServers: [
                    { urls: 'stun:stun.l.google.com:19302' }
                ]
            });

            // 添加本地流
            this.localStream.getTracks().forEach(track => {
                this.peerConnection.addTrack(track, this.localStream);
            });

            // 创建Offer
            const offer = await this.peerConnection.createOffer();
            await this.peerConnection.setLocalDescription(offer);

            // 发送Offer
            const message = {
                type: 'webrtc_push',
                data: {
                    stream_key: this.streamKey,
                    action: 'offer',
                    sdp: offer.sdp
                }
            };
            this.ws.send(JSON.stringify(message));

        } catch (error) {
            console.error('启动WebRTC流失败:', error);
        }
    }

    handleAnswer(sdp) {
        if (this.peerConnection) {
            const answer = new RTCSessionDescription({
                type: 'answer',
                sdp: sdp
            });
            this.peerConnection.setRemoteDescription(answer);
        }
    }

    stopStream() {
        if (this.localStream) {
            this.localStream.getTracks().forEach(track => track.stop());
        }
        if (this.peerConnection) {
            this.peerConnection.close();
        }
    }

    disconnect() {
        this.stopStream();
        if (this.ws) {
            this.ws.close();
        }
    }
}

// 使用示例
const webrtcStreamer = new WebRTCStreamer('live_stream_001');
webrtcStreamer.connect();
```

### 3. 观看直播示例

```javascript
class LiveViewer {
    constructor(roomId) {
        this.roomId = roomId;
        this.ws = null;
    }

    connect() {
        this.ws = new WebSocket(`ws://localhost:8098/api/v2/live/ws/watch/${this.roomId}`);
        
        this.ws.onopen = () => {
            console.log('观看连接已建立');
        };

        this.ws.onmessage = (event) => {
            const message = JSON.parse(event.data);
            this.handleMessage(message);
        };
    }

    handleMessage(message) {
        switch (message.type) {
            case 'connected':
                console.log('观看连接成功:', message.payload);
                break;
            case 'room_info':
                console.log('房间信息:', message.payload);
                break;
            case 'stream_started':
                console.log('直播开始:', message.payload);
                break;
            case 'stream_stopped':
                console.log('直播结束:', message.payload);
                break;
            case 'heartbeat':
                console.log('心跳:', message.payload);
                break;
        }
    }

    disconnect() {
        if (this.ws) {
            this.ws.close();
        }
    }
}

// 使用示例
const viewer = new LiveViewer('room_001');
viewer.connect();
```

## 注意事项

### 1. 连接管理
- 确保在页面卸载时关闭WebSocket连接
- 实现自动重连机制
- 处理网络异常情况

### 2. 错误处理
- 监听所有错误消息
- 实现用户友好的错误提示
- 记录错误日志用于调试

### 3. 性能优化
- 避免频繁发送消息
- 合理使用心跳机制
- 及时清理不需要的资源

### 4. 安全性
- 在生产环境中使用WSS（WebSocket Secure）
- 验证streamKey和roomId的合法性
- 实现适当的认证机制

## 测试工具

### 1. 浏览器开发者工具
- 使用Network面板监控WebSocket连接
- 使用Console查看消息日志
- 使用Sources面板调试代码

### 2. WebSocket测试客户端
- 使用在线WebSocket测试工具
- 使用Postman等API测试工具
- 编写简单的测试脚本

## 常见问题

### 1. 连接失败
- 检查服务地址是否正确
- 确认服务是否正在运行
- 检查网络连接和防火墙设置

### 2. 消息发送失败
- 确认WebSocket连接状态为OPEN
- 检查消息格式是否正确
- 查看服务端错误日志

### 3. 推流不成功
- 确认streamKey是否有效
- 检查SRS服务是否正常运行
- 验证推流参数是否正确

## 总结

本文档详细介绍了WebSocket v2的前端对接方法，包括：

1. **连接方式**：通用连接、推流连接、观看连接
2. **消息格式**：完整的JSON消息结构
3. **推流流程**：RTMP和WebRTC推流的详细步骤
4. **示例代码**：可直接使用的JavaScript实现
5. **注意事项**：连接管理、错误处理、性能优化等

通过本文档，前端开发者可以快速集成WebSocket v2推流功能，实现完整的直播推流和观看体验。
