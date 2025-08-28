# WebSocket v2 观看测试页面二进制流支持更新文档

## 概述

本文档记录了 `WebSocketV2ViewerTest.vue` 页面的更新，使其能够兼容二进制视频流数据，并直接播放视频流。

## 主要更新内容

### 1. 二进制流数据检测和处理

#### 新增功能
- **二进制流检测**: 自动检测WebSocket消息是否为二进制数据
- **视频流处理**: 支持ArrayBuffer和Blob格式的视频流数据
- **直接播放**: 将二进制流数据转换为可播放的视频格式

#### 检测逻辑
```typescript
ws.onmessage = (event) => {
  try {
    // 检查是否为二进制数据（视频流）
    if (event.data instanceof ArrayBuffer || event.data instanceof Blob) {
      handleBinaryStream(event.data)
      return
    }
    
    // 处理文本消息
    const message = JSON.parse(event.data)
    textMessageCount.value++
    addMessage(`收到消息: ${JSON.stringify(message)}`, 'info')
    handleMessage(message)
  } catch (error) {
    addMessage(`解析消息失败: ${event.data}`, 'error')
  }
}
```

### 2. 二进制流处理函数

#### handleBinaryStream 函数
```typescript
const handleBinaryStream = (data: ArrayBuffer | Blob) => {
  try {
    const dataSize = data instanceof ArrayBuffer ? data.byteLength : data.size
    binaryStreamCount.value++ // 增加二进制流计数
    addMessage(`收到二进制视频流数据: ${formatBytes(dataSize)}`, 'info')
    
    // 如果是Blob数据，转换为ArrayBuffer
    if (data instanceof Blob) {
      data.arrayBuffer().then(buffer => {
        processVideoStream(buffer)
      }).catch(error => {
        addMessage(`Blob转换失败: ${error.message}`, 'error')
      })
    } else {
      // 直接处理ArrayBuffer
      processVideoStream(data)
    }
  } catch (error: any) {
    addMessage(`处理二进制流失败: ${error.message}`, 'error')
  }
}
```

#### processVideoStream 函数
```typescript
const processVideoStream = (buffer: ArrayBuffer) => {
  try {
    // 检查是否有视频播放器引用
    if (!videoPlayerRef.value) {
      addMessage('视频播放器未初始化', 'error')
      return
    }
    
    // 创建Blob URL用于视频播放
    const blob = new Blob([buffer], { type: 'video/mp4' })
    const videoUrl = URL.createObjectURL(blob)
    
    // 设置视频源并播放
    videoPlayerRef.value.src = videoUrl
    videoPlayerRef.value.load()
    
    // 自动播放（如果启用）
    if (viewerConfig.autoplay) {
      videoPlayerRef.value.play().catch(error => {
        addMessage(`自动播放失败: ${error.message}`, 'warn')
      })
    }
    
    // 更新播放状态
    isPlaying.value = true
    playbackStatus.value = '播放中'
    
    addMessage('视频流开始播放', 'success')
    
    // 清理之前的URL
    if (currentVideoUrl.value) {
      URL.revokeObjectURL(currentVideoUrl.value)
    }
    currentVideoUrl.value = videoUrl
    
  } catch (error: any) {
    addMessage(`处理视频流失败: ${error.message}`, 'error')
  }
}
```

### 3. 数据统计和监控

#### 新增计数器
```typescript
const binaryStreamCount = ref(0) // 二进制流数据包计数
const textMessageCount = ref(0) // 文本消息计数
```

#### 状态面板显示
- **二进制流数据**: 显示接收到的二进制流数据包数量
- **文本消息**: 显示接收到的文本消息数量
- **实时更新**: 每次接收数据时自动更新计数

### 4. 内存管理和资源清理

#### 视频URL管理
```typescript
const currentVideoUrl = ref('') // 当前视频URL，用于清理
```

#### 资源清理
- 在停止播放时清理当前视频URL
- 在断开连接时清理所有资源
- 使用 `URL.revokeObjectURL()` 防止内存泄漏

#### 清理逻辑
```typescript
// 清理当前视频URL
if (currentVideoUrl.value) {
  URL.revokeObjectURL(currentVideoUrl.value)
  currentVideoUrl.value = ''
}
```

### 5. 页面标题和描述更新

#### 标题变更
- 从"WebSocket v2 观看测试"更新为"WebSocket v2 观看测试 (支持二进制视频流)"
- 描述更新为"用于测试和验证WebSocket v2观看API，支持文本消息和二进制视频流数据"

### 6. 工具函数

#### formatBytes 函数
```typescript
const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes'
  if (bytes === undefined || bytes === null) return '0 Bytes'
  
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}
```

## 兼容性特性

### 1. 数据类型支持
- **ArrayBuffer**: 直接处理二进制数据
- **Blob**: 自动转换为ArrayBuffer后处理
- **文本消息**: 保持原有的JSON消息处理逻辑

### 2. 视频格式支持
- **MP4格式**: 默认支持MP4视频格式
- **自动播放**: 支持自动播放配置
- **错误处理**: 完善的错误处理和用户提示

### 3. 状态管理
- **播放状态**: 自动更新播放状态
- **连接状态**: 保持原有的连接状态管理
- **资源管理**: 自动管理视频资源

## 使用说明

### 1. 连接WebSocket
- 输入房间ID并连接WebSocket
- 系统会自动检测消息类型

### 2. 接收视频流
- 当收到二进制数据时，自动识别为视频流
- 自动创建Blob URL并开始播放
- 显示二进制流数据统计信息

### 3. 监控状态
- 查看二进制流数据包数量
- 监控文本消息数量
- 观察播放状态变化

### 4. 资源清理
- 停止播放时自动清理视频资源
- 断开连接时清理所有资源
- 防止内存泄漏

## 测试建议

### 1. 功能测试
- 测试二进制视频流数据的接收和处理
- 验证视频自动播放功能
- 测试不同大小的视频流数据

### 2. 兼容性测试
- 测试ArrayBuffer和Blob两种数据格式
- 验证与现有文本消息处理的兼容性
- 测试错误处理和异常情况

### 3. 性能测试
- 监控内存使用情况
- 测试大量二进制数据的处理性能
- 验证资源清理的及时性

### 4. 用户体验测试
- 测试视频播放的流畅性
- 验证状态显示的准确性
- 测试错误提示的友好性

## 总结

通过这次更新，`WebSocketV2ViewerTest.vue` 页面现在完全支持：

1. **二进制流兼容**: 自动检测和处理二进制视频流数据
2. **直接播放**: 将二进制流转换为可播放的视频格式
3. **数据统计**: 实时统计二进制流和文本消息数量
4. **资源管理**: 完善的视频资源管理和内存清理
5. **错误处理**: 健壮的错误处理和用户提示

这些更新确保了观看测试页面能够处理各种类型的WebSocket数据，包括文本消息和二进制视频流，为开发和调试提供了更全面的支持。
