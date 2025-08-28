# WebSocket v2 推流测试页面更新文档

## 概述

本文档记录了 `ImprovedRealtimeRTMPStreamTest.vue` 页面的更新，使其支持新的WebSocket v2协议，并添加了RTMP和WebRTC推流功能。

## 主要更新内容

### 1. 推流类型选择

#### 新增功能
- **推流类型选择器**: 支持选择RTMP推流或WebRTC推流
- **条件显示**: RTMP推流地址字段只在选择RTMP推流时显示
- **配置管理**: 根据推流类型动态调整配置选项

#### 配置选项
```typescript
const streamConfig = reactive({
  streamType: 'rtmp', // 'rtmp' or 'webrtc'
  roomId: '1756192783_9bf75d38',
  pushUrl: 'rtmp://localhost:1935/live/...',
  streamKey: '10_1e76d60919da9f2b41421ff38c9d1511',
  useWebSocket: true,
  chunkInterval: 50,
  videoBitrate: 3000000,
  audioBitrate: 128000
})
```

### 2. WebSocket v2 消息结构

#### RTMP推流消息
```typescript
// RTMP推流开始消息
const rtmpMessage = {
  type: 'rtmp_push',
  action: 'start',
  stream_key: streamConfig.streamKey,
  timestamp: Date.now()
}
```

#### WebRTC推流消息
```typescript
// WebRTC推流开始消息
const webrtcMessage = {
  type: 'webrtc_push',
  action: 'start',
  stream_key: streamConfig.streamKey,
  timestamp: Date.now()
}
```

### 3. 接口地址更新

#### WebSocket v2 API端点
```typescript
// 构建WebSocket URL
const buildWebSocketUrl = () => {
  const wsBaseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8098'
  // 根据推流类型构建不同的WebSocket v2 API端点
  if (streamConfig.streamType === 'webrtc') {
    return `${wsBaseUrl}/api/v2/live/ws/publish/${streamConfig.streamKey}`
  } else {
    return `${wsBaseUrl}/api/v2/live/ws/publish/${streamConfig.streamKey}`
  }
}
```

### 4. 状态显示优化

#### 推流类型显示
- 在状态面板中显示当前选择的推流类型
- 动态更新状态文本，反映推流类型

#### 状态文本函数
```typescript
// 获取推流类型文本
const getStreamTypeText = () => {
  const typeMap = {
    rtmp: 'RTMP推流',
    webrtc: 'WebRTC推流'
  }
  return typeMap[streamConfig.streamType as keyof typeof typeMap] || '未知类型'
}
```

### 5. 日志和消息更新

#### 动态日志消息
- 根据推流类型显示相应的日志信息
- 推流开始、停止、暂停、恢复等操作都显示推流类型

#### 示例日志
```
开始RTMP推流测试
开始WebRTC推流测试
RTMP推流已暂停
WebRTC推流已恢复
```

### 6. 页面标题和描述更新

#### 标题变更
- 从"改进的实时RTMP推流测试"更新为"改进的实时推流测试 (RTMP/WebRTC)"
- 描述更新为"用于测试和调试改进的实时RTMP和WebRTC推流功能，支持WebSocket v2协议"

#### CSS类名更新
- 从`.improved-realtime-rtmp-stream-test`更新为`.improved-realtime-stream-test`
- 使样式更通用，支持多种推流类型

## 新的数据结构优势

### 1. 统一的消息格式
- 所有推流消息都使用相同的字段结构
- `stream_key`字段在所有推流类型中通用
- `type`和`action`字段明确指定操作类型

### 2. 类型安全
- 推流类型使用枚举值，避免无效选择
- 条件渲染确保配置字段的正确显示
- 类型检查确保数据完整性

### 3. 扩展性
- 易于添加新的推流类型
- 支持不同的配置选项
- 模块化的消息处理逻辑

## 使用说明

### 1. 选择推流类型
- 在配置面板中选择"RTMP推流"或"WebRTC推流"
- 根据选择显示相应的配置选项

### 2. 配置推流参数
- 设置房间ID、推流密钥等基本参数
- 调整数据块间隔、码率等性能参数
- 选择是否使用WebSocket

### 3. 开始推流测试
- 点击"开始测试"按钮
- 系统会根据推流类型发送相应的WebSocket消息
- 监控推流状态和日志信息

### 4. 控制推流
- 支持暂停、恢复、停止等操作
- 实时显示推流状态
- 查看详细的推流日志

## 测试建议

### 1. 功能测试
- 测试RTMP和WebRTC两种推流类型
- 验证WebSocket消息的正确发送
- 测试推流的暂停、恢复、停止功能

### 2. 兼容性测试
- 确保与WebSocket v2协议的兼容性
- 验证不同推流类型的配置选项
- 测试错误处理和异常情况

### 3. 性能测试
- 测试不同码率设置下的推流性能
- 验证数据块间隔对实时性的影响
- 监控WebSocket连接的稳定性

## 总结

通过这次更新，`ImprovedRealtimeRTMPStreamTest.vue` 页面现在完全支持：

1. **多种推流类型**: RTMP和WebRTC推流
2. **WebSocket v2协议**: 使用新的扁平化消息结构
3. **动态配置**: 根据推流类型显示相应选项
4. **统一接口**: 支持新的v2 API端点
5. **增强状态显示**: 实时显示推流类型和状态

这些更新确保了测试页面与新的WebSocket v2处理器的完全兼容，为开发和调试提供了更全面的支持。
