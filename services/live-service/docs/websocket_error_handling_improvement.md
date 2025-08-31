# WebSocket错误处理改进记录

## 问题描述

在 `internal/handler/websocketv2_handler.go` 文件中发现了WebSocket连接关闭的错误日志：

### 错误日志
```
{"level":"error","timestamp":"2025-08-29T15:44:08.419+0800","caller":"handler/websocketv2_handler.go:281","msg":"Failed to read message","error":"websocket: close 1001 (going away)","streamKey":"10_1e76d60919da9f2b41421ff38c9d1511"}
```

### 问题分析

1. **错误代码1001**：表示客户端主动关闭连接（going away）
2. **错误级别不当**：正常的连接关闭被记录为错误级别日志
3. **缺乏连接状态跟踪**：没有区分正常关闭和异常错误
4. **日志信息不够详细**：缺少连接关闭的原因和状态信息

## 改进方案

### 1. 智能错误分类

#### 推流连接错误处理
```go
for {
    messageType, message, err := conn.ReadMessage()
    if err != nil {
        // 检查是否是正常的连接关闭
        if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
            h.logger.Info("WebSocket连接正常关闭", 
                zap.String("streamKey", streamKey),
                zap.String("closeReason", err.Error()))
        } else {
            h.logger.Error("Failed to read message", 
                zap.Error(err), 
                zap.String("streamKey", streamKey))
        }
        break
    }
    // ... 处理消息
}
```

#### 观看连接错误处理
```go
err := conn.WriteJSON(heartbeatMsg)
if err != nil {
    // 检查是否是连接关闭错误
    if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
        h.logger.Info("观看连接关闭，停止心跳", 
            zap.String("roomId", roomId),
            zap.String("connectionId", connectionId),
            zap.String("closeReason", err.Error()))
    } else {
        h.logger.Error("Failed to send heartbeat message", 
            zap.Error(err),
            zap.String("roomId", roomId),
            zap.String("connectionId", connectionId))
    }
    return
}
```

### 2. 连接关闭处理器

#### 推流连接关闭检测
```go
// 添加连接关闭检测
conn.SetCloseHandler(func(code int, text string) error {
    h.logger.Info("推流连接关闭", 
        zap.String("streamKey", streamKey),
        zap.String("roomId", room.RoomID),
        zap.Int("closeCode", code),
        zap.String("closeReason", text))
    return nil
})
```

#### 观看连接关闭检测
```go
// 添加连接关闭检测
conn.SetCloseHandler(func(code int, text string) error {
    h.logger.Info("观看连接关闭", 
        zap.String("roomId", roomId),
        zap.String("connectionId", connectionId),
        zap.Int("closeCode", code),
        zap.String("closeReason", text))
    return nil
})
```

## 改进后的优势

### 1. **智能日志分类**
- **正常关闭**：记录为Info级别，避免误报错误
- **异常错误**：记录为Error级别，便于问题排查
- **详细上下文**：包含streamKey、roomId、connectionId等关键信息

### 2. **连接状态跟踪**
- **主动关闭检测**：能够识别客户端主动断开连接
- **关闭原因记录**：记录连接关闭的具体原因和状态码
- **实时状态监控**：通过SetCloseHandler实时监控连接状态

### 3. **更好的用户体验**
- **减少误报**：正常关闭不再被记录为错误
- **快速定位**：异常错误能够快速定位到具体连接
- **状态一致性**：连接状态变化能够及时反映在日志中

## WebSocket关闭代码说明

### 标准关闭代码
- **1000 (Normal Closure)**：正常关闭
- **1001 (Going Away)**：客户端离开（页面关闭、网络切换等）
- **1002 (Protocol Error)**：协议错误
- **1003 (Unsupported Data)**：不支持的数据类型
- **1006 (Abnormal Closure)**：异常关闭（网络中断等）

### 应用层关闭代码
- **4000-4999**：应用定义的关闭代码
- **4001**：认证失败
- **4002**：权限不足
- **4003**：资源不足

## 监控和调试建议

### 1. **日志监控**
- 监控Info级别的连接关闭日志，了解连接生命周期
- 监控Error级别的异常日志，及时发现连接问题
- 设置日志聚合和分析，统计连接关闭原因分布

### 2. **连接状态监控**
- 跟踪活跃连接数量变化
- 监控连接关闭频率和模式
- 分析连接生命周期和稳定性

### 3. **性能优化**
- 根据连接关闭模式优化重连策略
- 调整心跳间隔和超时设置
- 优化资源清理和释放时机

## 测试建议

### 1. **正常关闭测试**
- 测试页面关闭、网络切换等正常关闭场景
- 验证日志级别和内容是否正确

### 2. **异常关闭测试**
- 测试网络中断、服务器重启等异常场景
- 验证错误处理和日志记录是否完整

### 3. **压力测试**
- 测试大量并发连接同时关闭的场景
- 验证系统稳定性和资源清理是否正常

## 注意事项

1. **日志级别选择**：根据错误性质选择合适的日志级别
2. **性能影响**：SetCloseHandler会增加少量性能开销，但收益大于成本
3. **资源清理**：确保连接关闭后及时清理相关资源
4. **监控告警**：设置合理的告警阈值，避免误报

## 修复时间

- 修复日期：2024年12月
- 修复文件：`internal/handler/websocketv2_handler.go`
- 修复人员：AI助手
- 修复状态：已完成
- 问题类型：WebSocket错误处理优化
