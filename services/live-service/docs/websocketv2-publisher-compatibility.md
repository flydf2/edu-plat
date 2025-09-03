# WebSocket v2 Publisher消息兼容性文档

## 概述

本文档描述了WebSocket v2处理器中新增的publisher消息兼容性功能，支持处理推流者加入、离开和准备就绪等操作，完全兼容现有的消息格式。

## 功能特性

### 1. **Publisher消息支持**
- 支持 `publisher` 类型的消息
- 支持 `join`、`leave`、`ready` 等操作
- 完全兼容现有的消息格式

### 2. **推流者状态管理**
- 推流者加入房间确认
- 推流者离开房间确认
- 推流者准备就绪状态

### 3. **实时状态广播**
- 自动向观看者广播推流者状态变化
- 支持多种状态类型的状态通知
- 实时同步推流者和观看者状态

## 消息格式

### 1. **Publisher Join消息**

#### 发送消息
```json
{
    "type": "publisher",
    "action": "join",
    "room_id": "1756192783_9bf75d38",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "timestamp": 1756345270957
}
```

#### 成功响应
```json
{
    "type": "publisher_joined",
    "room_id": "1756192783_9bf75d38",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "payload": {
        "room_id": "1756192783_9bf75d38",
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "status": "joined",
        "message": "Publisher successfully joined the room"
    },
    "timestamp": 1756345270957
}
```

#### 状态广播（给观看者）
```json
{
    "type": "publisher_status",
    "room_id": "1756192783_9bf75d38",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "payload": {
        "action": "join",
        "room_id": "1756192783_9bf75d38",
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "status": "publisher_joined"
    },
    "timestamp": 1756345270957
}
```

### 2. **Publisher Leave消息**

#### 发送消息
```json
{
    "type": "publisher",
    "action": "leave",
    "room_id": "1756192783_9bf75d38",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "timestamp": 1756345270957
}
```

#### 成功响应
```json
{
    "type": "publisher_left",
    "room_id": "1756192783_9bf75d38",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "payload": {
        "room_id": "1756192783_9bf75d38",
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "status": "left",
        "message": "Publisher successfully left the room"
    },
    "timestamp": 1756345270957
}
```

#### 状态广播（给观看者）
```json
{
    "type": "publisher_status",
    "room_id": "1756192783_9bf75d38",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "payload": {
        "action": "leave",
        "room_id": "1756192783_9bf75d38",
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "status": "publisher_left"
    },
    "timestamp": 1756345270957
}
```

### 3. **Publisher Ready消息**

#### 发送消息
```json
{
    "type": "publisher",
    "action": "ready",
    "room_id": "1756192783_9bf75d38",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "timestamp": 1756345270957
}
```

#### 成功响应
```json
{
    "type": "publisher_ready",
    "room_id": "1756192783_9bf75d38",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "payload": {
        "room_id": "1756192783_9bf75d38",
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "status": "ready",
        "message": "Publisher is ready to stream"
    },
    "timestamp": 1756345270957
}
```

#### 状态广播（给观看者）
```json
{
    "type": "publisher_status",
    "room_id": "1756192783_9bf75d38",
    "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
    "payload": {
        "action": "ready",
        "room_id": "1756192783_9bf75d38",
        "stream_key": "10_1e76d60919da9f2b41421ff38c9d1511",
        "status": "publisher_ready"
    },
    "timestamp": 1756345270957
}
```

## 使用流程

### 1. **推流者加入房间流程**

```javascript
// 1. 建立WebSocket连接
const ws = new WebSocket('ws://localhost:8080/api/v1/live/ws/publish/streamKey');

// 2. 连接成功后发送publisher join消息
ws.on('open', () => {
    const joinMessage = {
        type: 'publisher',
        action: 'join',
        room_id: '1756192783_9bf75d38',
        stream_key: '10_1e76d60919da9f2b41421ff38c9d1511',
        timestamp: Date.now()
    };
    
    ws.send(JSON.stringify(joinMessage));
});

// 3. 处理加入确认
ws.on('message', (event) => {
    const message = JSON.parse(event.data);
    
    if (message.type === 'publisher_joined') {
        console.log('推流者已成功加入房间');
        console.log('房间ID:', message.room_id);
        console.log('流密钥:', message.stream_key);
        console.log('状态:', message.payload.status);
        
        // 可以开始推流了
        startStreaming();
    }
});
```

### 2. **推流者离开房间流程**

```javascript
// 发送离开消息
function leaveRoom() {
    const leaveMessage = {
        type: 'publisher',
        action: 'leave',
        room_id: '1756192783_9bf75d38',
        stream_key: '10_1e76d60919da9f2b41421ff38c9d1511',
        timestamp: Date.now()
    };
    
    ws.send(JSON.stringify(leaveMessage));
}

// 处理离开确认
ws.on('message', (event) => {
    const message = JSON.parse(event.data);
    
    if (message.type === 'publisher_left') {
        console.log('推流者已成功离开房间');
        // 可以关闭连接或进行其他清理工作
    }
});
```

### 3. **观看者接收状态更新**

```javascript
// 观看者连接
const ws = new WebSocket('ws://localhost:8080/api/v1/live/ws/watch/roomId');

ws.on('message', (event) => {
    const message = JSON.parse(event.data);
    
    if (message.type === 'publisher_status') {
        const status = message.payload;
        
        switch (status.action) {
            case 'join':
                console.log('推流者已加入房间');
                // 显示推流者在线状态
                showPublisherOnline();
                break;
                
            case 'leave':
                console.log('推流者已离开房间');
                // 显示推流者离线状态
                showPublisherOffline();
                break;
                
            case 'ready':
                console.log('推流者已准备就绪');
                // 显示推流者准备状态
                showPublisherReady();
                break;
        }
    }
});
```

## 技术实现

### 1. **消息处理流程**

```go
func (h *WebSocketV2Handler) handlePublisherMessage(conn *websocket.Conn, msg WebSocketV2Message, room *model.LiveRoom) {
    switch msg.Action {
    case "join":
        h.handlePublisherJoin(conn, msg, room)
    case "leave":
        h.handlePublisherLeave(conn, msg, room)
    case "ready":
        h.handlePublisherReady(conn, msg, room)
    default:
        h.sendMessage(conn, WebSocketV2Message{
            Type:      "error",
            Payload:   fmt.Sprintf("Unknown publisher action: %s", msg.Action),
            Timestamp: time.Now().Unix(),
        })
    }
}
```

### 2. **验证逻辑**

```go
// 验证房间ID是否匹配
if msg.RoomID != "" && msg.RoomID != room.RoomID {
    h.sendMessage(conn, WebSocketV2Message{
        Type:      "error",
        Payload:   fmt.Sprintf("Room ID mismatch: expected %s, got %s", room.RoomID, msg.RoomID),
        Timestamp: time.Now().Unix(),
    })
    return
}

// 验证streamKey是否匹配
if msg.StreamKey != "" && msg.StreamKey != room.StreamKey {
    h.sendMessage(conn, WebSocketV2Message{
        Type:      "error",
        Payload:   fmt.Sprintf("Stream key mismatch: expected %s, got %s", room.StreamKey, msg.StreamKey),
        Timestamp: time.Now().Unix(),
    })
    return
}
```

### 3. **状态广播**

```go
// 通知所有观看者推流者状态变化
h.broadcastToViewers(room.RoomID, WebSocketV2Message{
    Type:      "publisher_status",
    RoomID:    room.RoomID,
    StreamKey: room.StreamKey,
    Payload: map[string]interface{}{
        "action":     "join",
        "room_id":    room.RoomID,
        "stream_key": room.StreamKey,
        "status":     "publisher_joined",
    },
    Timestamp: time.Now().Unix(),
})
```

## 测试验证

### 1. **使用测试脚本**

```bash
# 安装依赖
npm install ws

# 测试publisher消息兼容性
node test-publisher-message.js
```

### 2. **测试流程**

1. **连接建立** - 建立WebSocket推流连接
2. **信息接收** - 接收连接成功和房间信息
3. **发送Join** - 发送publisher join消息
4. **接收确认** - 接收推流者加入确认
5. **发送Leave** - 发送publisher leave消息
6. **接收确认** - 接收推流者离开确认
7. **连接关闭** - 自动关闭连接

### 3. **预期结果**

```
✅ WebSocket连接已建立
等待接收连接信息...
📥 收到消息: {"type":"connected",...}
✅ 收到连接成功消息
📥 收到消息: {"type":"room_info",...}
✅ 收到房间信息
📤 发送publisher join消息: {...}
📥 收到消息: {"type":"publisher_joined",...}
✅ 收到推流者加入确认
📤 发送publisher leave消息: {...}
📥 收到消息: {"type":"publisher_left",...}
✅ 收到推流者离开确认

🎉 Publisher消息兼容性测试成功！
✅ 支持publisher类型的消息
✅ 支持join和leave操作
✅ 消息格式完全兼容
```

## 应用场景

### 1. **直播推流应用**
- 推流器连接后自动加入房间
- 推流开始前确认准备状态
- 推流结束时自动离开房间

### 2. **直播观看应用**
- 实时显示推流者在线状态
- 推流者准备就绪时显示提示
- 推流者离开时显示离线状态

### 3. **管理后台**
- 监控推流者连接状态
- 统计房间活跃度
- 实时同步推流者状态

## 优势特点

### 1. **完全兼容**
- 支持现有的消息格式
- 无需修改前端代码
- 向后兼容性良好

### 2. **状态同步**
- 推流者和观看者状态实时同步
- 自动广播状态变化
- 减少状态不一致问题

### 3. **验证严格**
- 房间ID和streamKey双重验证
- 防止跨房间操作
- 提高系统安全性

### 4. **扩展性强**
- 支持多种操作类型
- 易于添加新的状态
- 支持自定义消息内容

## 注意事项

### 1. **消息顺序**
- 建议先发送join消息，再开始推流
- 推流结束后发送leave消息
- 保持状态的一致性

### 2. **错误处理**
- 处理房间ID不匹配的情况
- 处理streamKey不匹配的情况
- 处理未知操作类型的情况

### 3. **性能考虑**
- 状态广播使用异步处理
- 避免阻塞推流操作
- 支持大量并发连接

## 总结

Publisher消息兼容性功能为WebSocket v2处理器提供了强大的推流者状态管理能力，完全兼容现有的消息格式，使系统能够：

1. **提高兼容性** - 支持现有的publisher消息格式
2. **增强状态管理** - 实时同步推流者和观看者状态
3. **改善用户体验** - 提供清晰的状态反馈和提示
4. **提升系统稳定性** - 严格的验证和错误处理

这个功能特别适合需要管理推流者状态的直播平台和视频应用，能够显著提升系统的可靠性和用户体验。
