# FFmpeg提供者Broken Pipe错误修复记录

## 问题描述

在 `internal/model/ossrs/channel/ffmpeg_provider.go` 文件中发现了"broken pipe"错误，这是一个常见的管道通信问题：

### 错误日志
```
{"level":"error","timestamp":"2025-08-29T15:18:30.530+0800","caller":"channel/ffmpeg_provider.go:715","msg":"写入管道失败","error":"写入管道失败: write tmp_streams/10_1e76d60919da9f2b41421ff38c9d1511.fifo: broken pipe","streamKey":"10_1e76d60919da9f2b41421ff38c9d1511","dataSize":32534}
```

### 问题原因分析

1. **FFmpeg进程异常退出**：FFmpeg进程可能因为配置错误、编码问题或其他原因提前退出
2. **管道连接断开**：当FFmpeg进程退出后，命名管道连接断开，但数据写入协程仍在尝试写入数据
3. **错误处理不够健壮**：原代码在遇到管道错误时只是记录日志，没有停止数据写入或进行错误恢复

## 修复方案

### 1. 添加管道状态管理
```go
type FFmpegProvider struct {
    // ... 其他字段 ...
    
    // 管道状态管理
    pipeBroken     bool
    pipeMutex      sync.RWMutex
}
```

### 2. 增强错误检测和处理
```go
// isBrokenPipeError 检查是否是broken pipe错误
func isBrokenPipeError(err error) bool {
    if err == nil {
        return false
    }
    
    // 检查错误字符串中是否包含broken pipe相关关键词
    errStr := err.Error()
    return strings.Contains(errStr, "broken pipe") || 
           strings.Contains(errStr, "Broken pipe") ||
           strings.Contains(errStr, "EPIPE")
}
```

### 3. 改进数据写入逻辑
```go
func (p *FFmpegProvider) writeDataToPipe(pipePath string) {
    consecutiveErrors := 0
    maxConsecutiveErrors := 3

    for {
        // 检查管道是否已损坏
        p.pipeMutex.RLock()
        if p.pipeBroken {
            p.pipeMutex.RUnlock()
            p.logger.Warn("管道已损坏，停止数据写入", zap.String("streamKey", p.streamKey))
            return
        }
        p.pipeMutex.RUnlock()

        select {
        case data := <-p.dataChan:
            if err := p.writeToPipe(pipePath, data); err != nil {
                consecutiveErrors++
                
                // 检查是否是broken pipe错误
                if isBrokenPipeError(err) {
                    p.pipeMutex.Lock()
                    p.pipeBroken = true
                    p.pipeMutex.Unlock()
                    
                    p.logger.Error("检测到broken pipe错误，标记管道为损坏状态",
                        zap.String("streamKey", p.streamKey))
                    
                    // 发送停止信号
                    select {
                    case p.realTimeStop <- true:
                    default:
                    }
                    return
                }

                // 如果连续错误过多，停止推流
                if consecutiveErrors >= maxConsecutiveErrors {
                    p.logger.Error("连续错误过多，停止推流",
                        zap.String("streamKey", p.streamKey),
                        zap.Int("consecutiveErrors", consecutiveErrors))
                    
                    // 发送停止信号
                    select {
                    case p.realTimeStop <- true:
                    default:
                    }
                    return
                }

                // 短暂延迟后重试
                time.Sleep(100 * time.Millisecond)
            } else {
                // 写入成功，重置错误计数
                consecutiveErrors = 0
            }
        case <-p.realTimeStop:
            return
        }
    }
}
```

### 4. 管道状态重置
```go
func (p *FFmpegProvider) Stop() error {
    // ... 其他停止逻辑 ...
    
    // 重置管道状态
    p.pipeMutex.Lock()
    p.pipeBroken = false
    p.pipeMutex.Unlock()
    
    // ... 其他逻辑 ...
}
```

## 修复后的优势

1. **快速错误检测**：能够快速识别broken pipe错误，避免无效的数据写入尝试
2. **优雅降级**：当管道损坏时，自动停止数据写入并发送停止信号
3. **错误计数保护**：连续错误过多时自动停止，防止无限重试
4. **状态管理**：管道状态能够正确重置，支持重新启动推流
5. **资源保护**：避免在损坏的管道上继续消耗系统资源

## 错误处理策略

### 1. Broken Pipe错误
- 立即标记管道为损坏状态
- 停止数据写入协程
- 发送停止信号给主推流协程

### 2. 连续错误保护
- 设置最大连续错误阈值（默认3次）
- 超过阈值时自动停止推流
- 避免在持续错误情况下无限重试

### 3. 重试机制
- 非致命错误时短暂延迟后重试
- 成功写入后重置错误计数
- 提供错误恢复的机会

## 测试建议

1. **Broken Pipe测试**：模拟FFmpeg进程异常退出场景
2. **错误恢复测试**：测试管道损坏后的状态重置
3. **连续错误测试**：验证错误计数和自动停止机制
4. **重启测试**：测试停止后重新启动的稳定性

## 监控指标

1. **管道错误次数**：监控broken pipe错误的发生频率
2. **连续错误计数**：跟踪连续错误的累积情况
3. **管道状态变化**：监控管道损坏和恢复的状态变化
4. **推流重启次数**：统计因管道问题导致的推流重启

## 注意事项

1. 确保FFmpeg进程的稳定性，减少异常退出的概率
2. 监控系统资源使用情况，避免管道泄漏
3. 定期检查日志，及时发现管道相关问题
4. 在生产环境中部署前进行充分的错误场景测试

## 修复时间

- 修复日期：2024年12月
- 修复文件：`internal/model/ossrs/channel/ffmpeg_provider.go`
- 修复人员：AI助手
- 修复状态：已完成
- 问题类型：Broken Pipe错误处理
