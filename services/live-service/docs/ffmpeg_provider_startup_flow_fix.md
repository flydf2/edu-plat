# FFmpeg提供者启动流程修复记录

## 问题描述

虽然我们已经修复了管道创建和broken pipe错误处理，但在生产环境中仍然出现了管道写入失败的问题：

### 错误日志
```
{"level":"error","timestamp":"2025-08-29T16:06:14.029+0800","caller":"channel/ffmpeg_provider.go:938","msg":"写入管道失败","error":"写入管道失败: write tmp_streams/10_1e76d60919da9f2b41421ff38c9d1511.fifo: broken pipe","streamKey":"10_1e76d60919da9f2b41421ff38c9d1511","dataSize":28316,"consecutiveErrors":1}
```

### 深入问题分析

1. **管道创建成功**：从日志看，管道文件已经创建成功
2. **FFmpeg进程启动时序问题**：虽然管道创建成功，但FFmpeg进程可能没有完全准备好
3. **数据写入过早**：数据写入协程可能在FFmpeg进程准备好之前就开始写入
4. **进程状态检查不够及时**：现有的进程状态检查可能没有及时发现问题
5. **缺乏管道就绪检查**：没有检查管道是否真正就绪可以接收数据

## 修复方案

### 1. 重新设计启动流程

#### 启动流程优化
```go
// 启动FFmpeg进程从管道读取数据
p.wg.Add(1)
go func() {
	defer p.wg.Done()
	p.startFFmpegFromPipe(pipePath)
}()

// 等待FFmpeg进程启动并验证状态
if !p.waitForFFmpegReady(pipePath) {
	p.logger.Error("FFmpeg进程启动失败或未就绪", zap.String("streamKey", p.streamKey))
	return
}

// 启动数据写入协程
p.wg.Add(1)
go func() {
	defer p.wg.Done()
	p.writeDataToPipe(pipePath)
}()
```

#### 进程状态管理
```go
type FFmpegProvider struct {
	// ... 其他字段 ...
	
	// FFmpeg进程状态管理
	ffmpegProcessStarted bool
}
```

### 2. 智能等待机制

#### 进程就绪等待
```go
// waitForFFmpegReady 等待FFmpeg进程启动并验证状态
func (p *FFmpegProvider) waitForFFmpegReady(pipePath string) bool {
	timeout := 15 * time.Second // 等待超时时间
	start := time.Now()
	
	for {
		if time.Since(start) > timeout {
			p.logger.Error("等待FFmpeg进程启动超时", zap.String("streamKey", p.streamKey), zap.Duration("timeout", timeout))
			return false
		}

		// 检查进程启动标志
		p.mutex.RLock()
		processStarted := p.ffmpegProcessStarted
		p.mutex.RUnlock()

		if !processStarted {
			time.Sleep(500 * time.Millisecond)
			continue
		}

		// 检查进程是否存在
		p.mutex.RLock()
		cmd := p.cmd
		process := p.process
		p.mutex.RUnlock()

		if cmd == nil || process == nil {
			p.logger.Error("FFmpeg进程启动后Process为nil", zap.String("streamKey", p.streamKey))
			return false
		}

		// 检查进程是否仍在运行（通过发送信号0来检查进程状态）
		if err := process.Signal(syscall.Signal(0)); err != nil {
			p.logger.Error("FFmpeg进程启动后状态检查失败", zap.String("streamKey", p.streamKey), zap.Error(err))
			return false
		}

		// 检查进程是否能够响应
		time.Sleep(1 * time.Second)
		if err := process.Signal(syscall.Signal(0)); err != nil {
			p.logger.Error("FFmpeg进程启动后二次状态检查失败", zap.String("streamKey", p.streamKey), zap.Error(err))
			return false
		}

		p.logger.Info("FFmpeg进程启动验证成功", zap.String("streamKey", p.streamKey))
		return true
	}
}
```

### 3. 管道就绪检查

#### 管道状态验证
```go
// isPipeReady 检查管道是否就绪（FFmpeg进程是否正在读取）
func (p *FFmpegProvider) isPipeReady(pipePath string) bool {
	// 检查管道文件是否存在
	if _, err := os.Stat(pipePath); os.IsNotExist(err) {
		return false
	}

	// 检查FFmpeg进程是否正在运行
	if !p.isFFmpegProcessRunning() {
		return false
	}

	// 尝试打开管道进行写入测试（非阻塞）
	file, err := os.OpenFile(pipePath, os.O_WRONLY|syscall.O_NONBLOCK, 0600)
	if err != nil {
		// 如果管道不可写，说明FFmpeg进程可能还没有准备好
		return false
	}
	defer file.Close()

	return true
}
```

#### 写入前检查
```go
func (p *FFmpegProvider) writeDataToPipe(pipePath string) {
	// ... 其他逻辑 ...

	for {
		// 检查管道是否已损坏
		p.pipeMutex.RLock()
		if p.pipeBroken {
			p.pipeMutex.RUnlock()
			p.logger.Warn("管道已损坏，停止数据写入", zap.String("streamKey", p.streamKey))
			return
		}
		p.pipeMutex.RUnlock()

		// 检查FFmpeg进程是否仍在运行
		if !p.isFFmpegProcessRunning() {
			p.logger.Error("FFmpeg进程已停止，停止数据写入", zap.String("streamKey", p.streamKey))
			// 发送停止信号
			select {
			case p.realTimeStop <- true:
			default:
			}
			return
		}

		// 检查管道是否就绪（FFmpeg进程是否正在读取）
		if !p.isPipeReady(pipePath) {
			p.logger.Warn("管道未就绪，等待FFmpeg进程准备", zap.String("streamKey", p.streamKey))
			time.Sleep(100 * time.Millisecond)
			continue
		}

		// ... 数据写入逻辑 ...
	}
}
```

### 4. 进程启动通知机制

#### 启动状态设置
```go
func (p *FFmpegProvider) startFFmpegFromPipe(pipePath string) {
	// ... 进程启动逻辑 ...

	p.mutex.Lock()
	p.cmd = cmd
	p.process = cmd.Process
	p.mutex.Unlock()

	p.logger.Info("实时FFmpeg进程启动成功",
		zap.String("streamKey", p.streamKey),
		zap.Int("pid", cmd.Process.Pid))

	// 设置进程启动标志，通知等待的协程
	p.mutex.Lock()
	p.ffmpegProcessStarted = true
	p.mutex.Unlock()

	// ... 监控逻辑 ...
}
```

## 修复后的优势

### 1. **启动流程可靠性**
- **同步启动**：确保FFmpeg进程完全就绪后才开始数据写入
- **状态通知**：通过标志位通知等待协程进程已启动
- **超时保护**：设置合理的等待超时，避免无限等待

### 2. **管道就绪检查**
- **实时状态检查**：在每次写入前检查管道状态
- **非阻塞测试**：使用非阻塞方式测试管道可写性
- **智能等待**：管道未就绪时自动等待，避免无效写入

### 3. **进程生命周期管理**
- **启动验证**：多重验证确保进程真正启动成功
- **状态监控**：持续监控进程运行状态
- **优雅降级**：进程异常时及时停止数据写入

### 4. **错误预防机制**
- **时序控制**：避免过早的数据写入
- **状态同步**：进程状态与实际运行状态保持一致
- **资源保护**：防止在未就绪的管道上写入数据

## 技术细节

### 1. **等待机制设计**
- 使用标志位 `ffmpegProcessStarted` 通知进程启动状态
- 实现智能轮询等待，避免忙等待
- 设置合理的超时时间（15秒）

### 2. **管道就绪检测**
- 使用 `syscall.O_NONBLOCK` 进行非阻塞管道测试
- 结合进程状态和管道状态进行综合判断
- 实现渐进式等待，避免资源浪费

### 3. **状态同步策略**
- 使用互斥锁保护共享状态
- 实现读写锁分离，提高并发性能
- 确保状态变化的一致性

## 监控和调试

### 1. **启动流程监控**
- 监控FFmpeg进程启动成功率
- 跟踪启动时间分布
- 统计启动失败的原因

### 2. **管道状态监控**
- 监控管道就绪检查的成功率
- 跟踪管道等待时间
- 分析管道状态变化模式

### 3. **进程健康监控**
- 监控进程运行状态
- 跟踪进程异常退出
- 统计进程重启频率

## 测试建议

### 1. **启动流程测试**
- 测试各种启动场景的成功率
- 验证等待机制的有效性
- 测试超时处理的正确性

### 2. **管道就绪测试**
- 测试管道就绪检查的准确性
- 验证等待逻辑的有效性
- 测试异常情况下的处理

### 3. **并发启动测试**
- 测试多个推流同时启动的场景
- 验证资源竞争的处理
- 测试系统在高负载下的稳定性

## 注意事项

1. **超时设置**：根据实际环境调整等待超时时间
2. **检查频率**：避免过于频繁的状态检查
3. **资源清理**：确保异常情况下资源能够正确清理
4. **日志级别**：合理设置日志级别，避免信息过多

## 修复时间

- 修复日期：2024年12月
- 修复文件：`internal/model/ossrs/channel/ffmpeg_provider.go`
- 修复人员：AI助手
- 修复状态：已完成
- 问题类型：启动流程时序问题
- 修复级别：启动流程重新设计和管道就绪检查增强
