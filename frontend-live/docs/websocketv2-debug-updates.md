# WebSocket v2 测试页面更新文档

## 概述

本文档记录了前端debug目录下WebSocket测试页面的更新，使其符合新的WebSocket v2数据结构和接口地址。

## 更新内容

### 1. SimpleWebSocketBinaryTest.vue 更新

#### 主要修改
- **页面标题**: 从"简化WebSocket二进制数据传输测试"更新为"WebSocket v2二进制数据传输测试"
- **接口地址**: 从 `/api/v1/live/ws/watch/{roomId}` 更新为 `/api/v2/live/ws`
- **消息结构**: 使用新的扁平化消息结构，字段从 `roomId` 更新为 `stream_key`
- **标签更新**: 配置面板标签从"房间ID"更新为"流密钥"
- **状态显示**: 添加流密钥显示到状态面板

#### 具体变更
```typescript
// 旧的URL构建逻辑
return `${baseUrlWithoutWs}/api/v1/live/ws/watch/${connectionConfig.roomId}`

// 新的URL构建逻辑
return `${baseUrlWithoutWs}/api/v2/live/ws`

// 旧的消息结构
const joinMessage = {
  type: 'watcher_join',
  roomId: connectionConfig.roomId,
  timestamp: Date.now()
}

// 新的消息结构
const joinMessage = {
  type: 'watcher_join',
  stream_key: connectionConfig.roomId,
  timestamp: Date.now()
}
```

### 2. 新增 WebSocketV2Test.vue

#### 功能特性
- **完整功能测试**: 支持RTMP和WebRTC推流，以及观看功能
- **多种连接类型**: 支持通用连接、推流连接、观看连接
- **推流控制**: 提供RTMP和WebRTC推流的开始/停止控制
- **消息发送**: 支持心跳消息和自定义消息发送
- **状态监控**: 实时显示推流状态和连接信息

#### 接口地址
- **通用连接**: `/api/v2/live/ws`
- **推流连接**: `/api/v2/live/ws/publish/{streamKey}`
- **观看连接**: `/api/v2/live/ws/watch/{streamKey}`

#### 消息结构示例
```typescript
// RTMP推流开始
{
  type: 'rtmp_push',
  action: 'start',
  stream_key: '10_1e76d60919da9f2b41421ff38c9d1511',
  timestamp: Date.now()
}

// WebRTC推流开始
{
  type: 'webrtc_push',
  action: 'start',
  stream_key: '10_1e76d60919da9f2b41421ff38c9d1511',
  timestamp: Date.now()
}

// 连接消息
{
  type: 'connection',
  action: 'connect',
  stream_key: '10_1e76d60919da9f2b41421ff38c9d1511',
  timestamp: Date.now()
}
```

### 3. 路由配置更新

#### 新增路由
```typescript
// WebSocket v2完整功能测试页面
{
  path: '/websocket-v2-test',
  name: 'WebSocketV2Test',
  component: () => import('@/views/debug/WebSocketV2Test.vue'),
  meta: {
    title: 'WebSocket v2完整功能测试',
    requiresAuth: false,
    hidden: import.meta.env.PROD
  }
}
```

#### 更新路由标题
```typescript
// 从"简化WebSocket二进制数据传输测试"更新为"WebSocket v2二进制数据传输测试"
{
  path: '/simple-websocket-binary-test',
  name: 'SimpleWebSocketBinaryTest',
  component: () => import('@/views/debug/SimpleWebSocketBinaryTest.vue'),
  meta: {
    title: 'WebSocket v2二进制数据传输测试',
    requiresAuth: false,
    hidden: import.meta.env.PROD
  }
}
```

## 新的数据结构优势

### 1. 扁平化结构
- 移除了嵌套的 `data` 字段
- 所有字段都在顶层，便于访问
- 减少了JSON解析的复杂性

### 2. 字段统一
- `stream_key` 字段在所有推流消息中通用
- `action` 字段用于指定操作类型
- `payload` 字段用于通用载荷数据

### 3. 类型安全
- 直接使用统一的消息类型
- 避免了类型转换和中间结构
- 提高了代码的可读性和维护性

## 测试建议

### 1. 功能测试
- 测试不同类型的连接（通用、推流、观看）
- 验证RTMP和WebRTC推流功能
- 测试消息发送和接收
- 验证心跳机制

### 2. 兼容性测试
- 确保与新的v2接口兼容
- 验证消息格式的正确性
- 测试错误处理机制

### 3. 性能测试
- 测试连接稳定性
- 验证数据传输效率
- 监控内存使用情况

## 总结

通过这次更新，debug目录下的WebSocket测试页面已经完全适配了新的WebSocket v2数据结构：

1. **接口地址更新**: 使用新的v2接口地址
2. **消息结构优化**: 采用扁平化的消息结构
3. **功能增强**: 新增完整的v2功能测试页面
4. **用户体验提升**: 更清晰的标签和状态显示

这些更新确保了前端测试页面与后端WebSocket v2处理器的完全兼容，为开发和调试提供了更好的支持。
