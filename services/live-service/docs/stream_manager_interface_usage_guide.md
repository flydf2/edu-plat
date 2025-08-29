# StreamManager 接口调用顺序指南

## 概述

本文档详细说明了 `StreamManager` 接口的正确调用顺序和使用规范。`StreamManager` 是流媒体管理的核心接口，管理多个流媒体提供者并提供统一的流媒体操作接口。

## 接口定义

```go
type StreamManager interface {
    // Provider 管理
    AddProvider(provider ProviderInterface) error
    RemoveProvider(streamKey string) error
    GetProvider(streamKey string) (ProviderInterface, bool)
    GetAllProviders() map[string]ProviderInterface

    // 流媒体操作
    StartStream(streamKey string) error
    StopStream(streamKey string) error
    PushData(streamKey string, data []byte) error

    // 状态查询
    GetStreamStatus(streamKey string) (StreamingStatus, bool)
    GetAllStreamStatus() map[string]StreamingStatus

    // 统计信息
    GetStats() map[string]interface{}

    // 资源清理
    Close() error

    // 兼容性方法
    StartStreamSimple(roomID string, userID uint64) error
    StopStreamSimple(roomID string, userID uint64) error
    GeneratePlayURL(roomID string, format string) (map[string]string, error)
    OnStreamPublish(roomID string, streamKey string) error
    OnStreamUnpublish(roomID string, streamKey string) error
}
```

## 调用顺序要求

### 1. 初始化阶段（必需）

```go
// 第一步：创建 StreamManager 实例
logger := zap.NewNop() // 或其他 logger 实例
manager := NewStreamManager(logger)
```

### 2. Provider 管理阶段（必需）

```go
// 第二步：创建并添加 Provider 到管理器
provider := NewYourProvider(streamKey, config) // 创建具体的 Provider 实现
err := manager.AddProvider(provider)
if err != nil {
    // 处理错误：Provider 已存在
    log.Error("Failed to add provider", zap.Error(err))
    return
}
```

**重要说明**：
- 在调用任何流媒体操作方法之前，必须先添加 Provider
- 每个 `streamKey` 只能对应一个 Provider
- 重复添加相同 `streamKey` 的 Provider 会返回错误

### 3. 流媒体操作阶段（需要 Provider 已存在）

```go
// 第三步：启动流媒体
err = manager.StartStream(streamKey)
if err != nil {
    // 处理错误：Provider 不存在或启动失败
    log.Error("Failed to start stream", zap.Error(err))
    return
}

// 第四步：推送数据（需要流媒体已启动）
err = manager.PushData(streamKey, data)
if err != nil {
    // 处理错误：Provider 不存在或推送失败
    log.Error("Failed to push data", zap.Error(err))
    return
}
```

**重要说明**：
- `StartStream` 必须在 `PushData` 之前调用
- 如果 Provider 不存在，这些方法会返回 "streaming provider not found" 错误

### 4. 状态查询阶段（可选，但需要 Provider 已存在）

```go
// 查询流媒体状态
status, exists := manager.GetStreamStatus(streamKey)
if !exists {
    // Provider 不存在
    log.Warn("Provider not found", zap.String("streamKey", streamKey))
    return
}

// 获取统计信息
stats := manager.GetStats()
```

### 5. 资源清理阶段（必需）

```go
// 停止流媒体
err = manager.StopStream(streamKey)
if err != nil {
    log.Error("Failed to stop stream", zap.Error(err))
}

// 移除 Provider
err = manager.RemoveProvider(streamKey)
if err != nil {
    log.Error("Failed to remove provider", zap.Error(err))
}

// 关闭管理器（清理所有资源）
err = manager.Close()
if err != nil {
    log.Error("Failed to close manager", zap.Error(err))
}
```

## 完整使用流程示例

```go
func completeStreamingWorkflow() error {
    // 1. 初始化
    logger := zap.NewNop()
    manager := NewStreamManager(logger)
    
    // 2. 添加 Provider
    provider := NewRTMPProvider("test_stream", rtmpConfig)
    if err := manager.AddProvider(provider); err != nil {
        return fmt.Errorf("failed to add provider: %w", err)
    }
    
    // 3. 启动流媒体
    if err := manager.StartStream("test_stream"); err != nil {
        return fmt.Errorf("failed to start stream: %w", err)
    }
    
    // 4. 推送数据
    data := []byte("test data")
    if err := manager.PushData("test_stream", data); err != nil {
        return fmt.Errorf("failed to push data: %w", err)
    }
    
    // 5. 查询状态
    status, exists := manager.GetStreamStatus("test_stream")
    if !exists {
        return fmt.Errorf("provider not found")
    }
    log.Info("Stream status", zap.Any("status", status))
    
    // 6. 停止流媒体
    if err := manager.StopStream("test_stream"); err != nil {
        return fmt.Errorf("failed to stop stream: %w", err)
    }
    
    // 7. 移除 Provider
    if err := manager.RemoveProvider("test_stream"); err != nil {
        return fmt.Errorf("failed to remove provider: %w", err)
    }
    
    // 8. 关闭管理器
    if err := manager.Close(); err != nil {
        return fmt.Errorf("failed to close manager: %w", err)
    }
    
    return nil
}
```

## 错误处理

### 常见错误类型

1. **"streaming provider not found"**
   - 原因：在添加 Provider 之前调用了流媒体操作方法
   - 解决：确保先调用 `AddProvider`

2. **"streaming provider already exists"**
   - 原因：重复添加相同 `streamKey` 的 Provider
   - 解决：检查是否已存在，或先移除再添加

3. **Provider 启动/停止失败**
   - 原因：Provider 内部错误或配置问题
   - 解决：检查 Provider 配置和日志

### 错误处理最佳实践

```go
// 检查 Provider 是否存在
if provider, exists := manager.GetProvider(streamKey); !exists {
    return fmt.Errorf("provider not found: %s", streamKey)
} else {
    // 使用 provider
    status := provider.GetStatus()
    // ...
}

// 优雅降级
if err := manager.StartStream(streamKey); err != nil {
    log.Error("Failed to start stream, attempting cleanup", zap.Error(err))
    
    // 尝试清理资源
    if cleanupErr := manager.RemoveProvider(streamKey); cleanupErr != nil {
        log.Error("Failed to cleanup provider", zap.Error(cleanupErr))
    }
    
    return err
}
```

## 在 WebSocketV2Handler 中的使用

### 当前使用模式

在 `websocketv2_handler.go` 中，`StreamManager` 的使用遵循以下模式：

```go
// 1. 推流连接建立时启动流媒体
if err := h.streamService.StartStream(room.RoomID); err != nil {
    // 发送错误消息给客户端
    errorMsg := WebSocketV2Message{
        Type:      "error",
        Payload:   fmt.Sprintf("Failed to start streaming: %v", err),
        Timestamp: time.Now().Unix(),
    }
    conn.WriteJSON(errorMsg)
    return
}

// 2. 连接断开时停止流媒体
if err := h.streamService.StopStream(room.RoomID); err != nil {
    h.logger.Error("Failed to stop streaming", zap.Error(err))
}
```

### 潜在问题

1. **缺少 Provider 管理**：当前代码直接调用 `StartStream`，但没有确保 Provider 已添加
2. **错误处理不完整**：某些错误情况下没有进行资源清理
3. **生命周期管理**：没有明确的 Provider 添加和移除逻辑

### 建议改进

```go
// 在 WebSocketV2Handler 初始化时添加 Provider
func (h *WebSocketV2Handler) initializeStreamProvider(roomID, streamKey string) error {
    // 检查 Provider 是否已存在
    if _, exists := h.streamService.GetProvider(streamKey); exists {
        return nil // 已存在，无需重复添加
    }
    
    // 创建新的 Provider
    provider := NewWebSocketProvider(streamKey, h.config)
    return h.streamService.AddProvider(provider)
}

// 在推流开始时确保 Provider 存在
func (h *WebSocketV2Handler) ensureStreamProvider(room *model.LiveRoom) error {
    if err := h.initializeStreamProvider(room.RoomID, room.StreamKey); err != nil {
        return fmt.Errorf("failed to initialize stream provider: %w", err)
    }
    
    return h.streamService.StartStream(room.StreamKey)
}
```

## 总结

`StreamManager` 接口的正确使用必须遵循以下顺序：

1. **初始化** → **添加 Provider** → **启动流媒体** → **推送数据** → **停止流媒体** → **移除 Provider** → **关闭管理器**

2. **违反顺序会导致运行时错误**，如 "streaming provider not found"

3. **建议的使用模式**：
   - 使用前确保 Provider 已添加
   - 推送数据前确保流媒体已启动
   - 资源清理时按相反顺序进行
   - 实现完整的错误处理和资源清理

4. **在 WebSocketV2Handler 中**，建议添加 Provider 管理逻辑，确保流媒体操作的正确性。

## 相关文件

- `internal/model/ossrs/stream_manager.go` - StreamManager 接口定义和实现
- `internal/handler/websocketv2_handler.go` - WebSocket 处理器中的使用示例
- `internal/handler/websocket_handler.go` - 其他处理器中的使用示例
- `internal/handler/publish_handler.go` - 发布处理器中的使用示例
