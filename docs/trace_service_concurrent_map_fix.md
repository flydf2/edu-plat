# Trace Service 并发 Map 访问问题修复记录

## 问题描述

在 trace-service 的 SDK 中出现了 `fatal error: concurrent map iteration and map write` 错误。这个错误发生在多个 goroutine 同时访问和修改同一个 map 时。

## 错误堆栈

```
fatal error: concurrent map iteration and map write

goroutine 2926 [running]:
reflect.mapiterinit(0xbfb1a40?, 0xc00046fda0?, 0x15?)
	/Users/guanxue/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.23.0.darwin-amd64/src/runtime/map.go:1515 +0x13
reflect.(*MapIter).Next(0xc000046780)
	/Users/guanxue/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.23.0.darwin-amd64/src/reflect/value.go:1984 +0x14f
encoding/json.mapEncoder.encode({0xc048aa0}, 0xc00063a000, {0xbfb1a40, 0xc00046fda0, 0x15}, {0x0, 0x1})
	/Users/guanxue/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.23.0.darwin-amd64/src/encoding/json/encode.go:756 +0x593
```

## 问题分析

问题出现在以下三个方法中：

1. **`sendCreateTrace`** - 直接使用 `trace.Tags` 进行 JSON 序列化
2. **`sendCreateSpan`** - 直接使用 `span.tags` 进行 JSON 序列化  
3. **`addSpanEvent`** - 直接使用 `eventData` 参数进行 JSON 序列化

当这些方法在 goroutine 中执行 JSON 序列化时，如果另一个 goroutine 同时调用 `SetTag()` 或 `SetTags()` 方法修改这些 map，就会发生并发访问冲突。

## 修复方案

通过复制 map 的副本来避免并发访问冲突：

### 1. 修复 `sendCreateTrace` 方法

```go
func (c *TraceClient) sendCreateTrace(trace *Trace) {
	// 复制 Tags 以避免并发访问冲突
	var tagsCopy map[string]interface{}
	trace.mu.RLock()
	if trace.Tags != nil {
		tagsCopy = make(map[string]interface{}, len(trace.Tags))
		for k, v := range trace.Tags {
			tagsCopy[k] = v
		}
	}
	trace.mu.RUnlock()

	req := map[string]interface{}{
		"serviceName":   trace.ServiceName,
		"operationName": trace.OperationName,
		"tags":          tagsCopy,
	}
	// ... 其余代码
}
```

### 2. 修复 `sendCreateSpan` 方法

```go
func (c *TraceClient) sendCreateSpan(span *Span) {
	// 复制 tags 以避免并发访问冲突
	var tagsCopy map[string]interface{}
	span.mu.RLock()
	if span.tags != nil {
		tagsCopy = make(map[string]interface{}, len(span.tags))
		for k, v := range span.tags {
			tagsCopy[k] = v
		}
	}
	span.mu.RUnlock()

	req := map[string]interface{}{
		"traceId":       span.TraceID,
		"parentSpanId":  span.ParentSpanID,
		"serviceName":   span.ServiceName,
		"operationName": span.OperationName,
		"tags":          tagsCopy,
	}
	// ... 其余代码
}
```

### 3. 修复 `addSpanEvent` 方法

```go
func (c *TraceClient) addSpanEvent(span *Span, eventName string, eventData map[string]interface{}) {
	// 复制 eventData 以避免并发访问冲突
	var eventDataCopy map[string]interface{}
	if eventData != nil {
		eventDataCopy = make(map[string]interface{}, len(eventData))
		for k, v := range eventData {
			eventDataCopy[k] = v
		}
	}

	req := map[string]interface{}{
		"spanId":    span.SpanID,
		"traceId":   span.TraceID,
		"eventName": eventName,
		"eventData": eventDataCopy,
	}
	// ... 其余代码
}
```

## 修复原理

1. **并发安全**：通过使用读写锁（`RLock()`/`RUnlock()`）保护 map 的读取操作
2. **深拷贝**：创建 map 的完整副本，避免在 JSON 序列化过程中被其他 goroutine 修改
3. **最小锁定时间**：只在复制数据时持有锁，减少锁竞争

## 影响范围

- 修复了 trace-service SDK 中的并发安全问题
- 提高了系统的稳定性和可靠性
- 不会影响现有的功能，只是增加了并发安全性

## 测试建议

1. 在高并发场景下测试 trace 功能
2. 验证多个 goroutine 同时设置标签和创建 span 的场景
3. 确保 JSON 序列化不再出现并发错误

## 相关文件

- `services/trace-service/pkg/sdk/client.go`
- `services/trace-service/pkg/sdk/span.go`
- `services/trace-service/pkg/sdk/trace.go`

## 修复时间

2024年12月21日
