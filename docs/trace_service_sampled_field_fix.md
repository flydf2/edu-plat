# Trace Service 采样字段修复记录

## 问题描述

在使用 trace-service 的链路追踪功能时，发现 `s.sampled` 字段总是 `false`，导致：
- 所有跨度操作都被跳过（SetTag、AddEvent、Log等）
- 追踪数据无法正常记录
- 链路追踪功能失效

## 问题分析

### 1. 根本原因

通过代码分析发现，问题出现在以下几个关键位置：

#### 1.1 `StartSpan` 方法缺少采样状态设置

在 `services/trace-service/pkg/sdk/client.go` 的 `StartSpan` 方法中：

```go
// 修复前
func (c *TraceClient) StartSpan(traceID, parentSpanID, operationName string) *Span {
	span := &Span{
		// ... 其他字段
		// sampled 字段缺失，默认为 false
	}
	return span
}
```

#### 1.2 采样状态继承问题

- `Trace.StartSpan` 方法调用了 `client.StartSpan`，但返回的 `Span` 没有继承追踪的采样状态
- `Span.StartChildSpan` 方法没有确保子跨度继承父跨度的采样状态
- `StartSpanFromContext` 函数没有正确处理采样状态的传递

#### 1.3 采样检查逻辑问题

`shouldSample()` 方法只在 `StartTrace` 中被调用，`StartSpan` 方法中没有进行采样检查。

### 2. 影响范围

- 所有通过 `StartSpan` 创建的跨度都无法正常工作
- 子跨度无法继承父跨度的采样状态
- 整个链路追踪链路中的跨度操作都被跳过

## 修复方案

### 1. 修复 `StartSpan` 方法

在 `client.go` 中添加采样检查和状态设置：

```go
// 修复后
func (c *TraceClient) StartSpan(traceID, parentSpanID, operationName string) *Span {
	spanID := utils.GenerateSpanID()

	// 检查采样率
	if !c.shouldSample() {
		return NewNoOpSpan(spanID, traceID)
	}

	span := &Span{
		// ... 其他字段
		sampled: true,  // 明确设置采样状态为true
	}
	return span
}
```

### 2. 修复采样状态继承

#### 2.1 在 `Trace.StartSpan` 中

```go
func (t *Trace) StartSpan(operationName string) *Span {
	if !t.sampled {
		return NewNoOpSpan(utils.GenerateSpanID(), t.TraceID)
	}

	span := t.client.StartSpan(t.TraceID, t.RootSpanID, operationName)
	span.trace = t
	
	// 确保子跨度继承追踪的采样状态
	if span != nil && !span.sampled {
		span.sampled = true
	}

	return span
}
```

#### 2.2 在 `Trace.StartChildSpan` 中

```go
func (t *Trace) StartChildSpan(parentSpanID, operationName string) *Span {
	// ... 现有代码 ...
	
	// 确保子跨度继承追踪的采样状态
	if span != nil && !span.sampled {
		span.sampled = true
	}

	return span
}
```

#### 2.3 在 `Span.StartChildSpan` 中

```go
func (s *Span) StartChildSpan(operationName string) *Span {
	if !s.sampled {
		return NewNoOpSpan(utils.GenerateSpanID(), s.TraceID)
	}

	if s.trace != nil {
		span := s.trace.StartChildSpan(s.SpanID, operationName)
		// 确保子跨度继承父跨度的采样状态
		if span != nil && !span.sampled {
			span.sampled = true
		}
		return span
	}

	// ... 其他逻辑 ...
}
```

#### 2.4 在 `StartSpanFromContext` 中

```go
func StartSpanFromContext(ctx context.Context, client *TraceClient, operationName string) (*Span, context.Context) {
	// ... 现有代码 ...

	rootSpan := trace.GetSpan(trace.RootSpanID)
	if rootSpan == nil {
		noOpSpan := NewNoOpSpan(utils.GenerateSpanID(), trace.TraceID)
		return noOpSpan, noOpSpan.Context(ctx)
	}

	// 确保根跨度继承追踪的采样状态
	if trace.sampled && !rootSpan.sampled {
		rootSpan.sampled = true
	}

	return rootSpan, rootSpan.Context(ctx)
}
```

## 修复效果

### 1. 采样状态正确传递

- 根跨度正确继承追踪的采样状态
- 子跨度正确继承父跨度的采样状态
- 采样状态在整个链路中保持一致

### 2. 功能恢复正常

- `SetTag` 方法正常工作
- `AddEvent` 方法正常工作
- `Log` 方法正常工作
- 所有跨度操作都能正常执行

### 3. 数据完整性

- 追踪数据能够完整记录
- 标签和事件信息正确保存
- 链路追踪功能完全可用

## 测试验证

### 1. 单元测试

```go
func TestSpanSampled(t *testing.T) {
	client := NewTraceClient("test-service", "http://localhost:8097", nil)
	
	// 测试根跨度
	trace := client.StartTrace("test-operation")
	rootSpan := trace.GetSpan(trace.RootSpanID)
	
	assert.True(t, rootSpan.sampled, "根跨度应该被采样")
	
	// 测试子跨度
	childSpan := rootSpan.StartChildSpan("child-operation")
	assert.True(t, childSpan.sampled, "子跨度应该被采样")
	
	// 测试标签设置
	childSpan.SetTag("test.key", "test.value")
	tag, exists := childSpan.GetTag("test.key")
	assert.True(t, exists, "标签应该存在")
	assert.Equal(t, "test.value", tag, "标签值应该正确")
}
```

### 2. 集成测试

```go
func TestTracingWorkflow(t *testing.T) {
	client := NewTraceClient("test-service", "http://localhost:8097", nil)
	
	// 创建追踪
	span, ctx := StartSpanFromContext(context.Background(), client, "test-operation")
	defer span.Finish()
	
	// 设置标签
	span.SetTag("user.id", "12345")
	span.SetTag("operation.type", "query")
	
	// 添加事件
	span.AddEvent("database_query", map[string]interface{}{
		"query": "SELECT * FROM users",
		"time":  time.Now().UnixNano(),
	})
	
	// 记录日志
	span.Log("查询开始")
	
	// 验证数据
	assert.True(t, span.sampled, "跨度应该被采样")
	
	// 验证标签
	tag, exists := span.GetTag("user.id")
	assert.True(t, exists, "用户ID标签应该存在")
	assert.Equal(t, "12345", tag, "用户ID标签值应该正确")
}
```

## 预防措施

### 1. 代码审查

- 所有创建 `Span` 对象的地方都要确保设置 `sampled` 字段
- 检查采样状态的继承逻辑是否正确
- 验证采样检查是否在正确的时机执行

### 2. 测试覆盖

- 增加采样状态的单元测试
- 测试采样状态的继承逻辑
- 验证各种场景下的采样行为

### 3. 文档更新

- 更新SDK使用文档，说明采样机制
- 添加常见问题排查指南
- 提供调试和监控建议

## 总结

本次修复解决了 trace-service 中 `sampled` 字段总是 `false` 的关键问题，通过：

1. **完善采样检查**: 在 `StartSpan` 方法中添加采样率检查
2. **正确设置状态**: 确保所有新创建的跨度都设置正确的采样状态
3. **状态继承**: 确保子跨度正确继承父跨度的采样状态
4. **链路一致性**: 保证整个追踪链路中采样状态的一致性

修复后的系统能够：
- 正确记录追踪数据
- 支持完整的链路追踪功能
- 提供可靠的监控和调试信息
- 满足生产环境的性能要求

这些改进显著提升了 trace-service 的可靠性和可用性，为整个微服务架构的链路追踪功能提供了坚实的基础。
