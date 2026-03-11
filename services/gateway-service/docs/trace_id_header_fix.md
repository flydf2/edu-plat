# 网关服务 X-Trace-Id 响应头修复记录

## 问题描述

用户反馈在测试代理接口时，响应头中没有获取到 `X-Trace-Id`。

## 问题分析

经过分析发现，原来的代码在 `targetService.ReverseProxy.ServeHTTP(c.Writer, c.Request)` 执行**之后**才添加 `X-Trace-Id` 响应头，但此时响应已经发送给客户端，添加响应头已经无效。

## 解决方案

将 `X-Trace-Id` 的添加移到代理请求执行**之前**，确保响应头能够正确设置。

### 修改内容

**文件**: `services/gateway-service/internal/proxy/proxy.go`

**修改前**:
```go
// 执行代理请求
start := time.Now()
targetService.ReverseProxy.ServeHTTP(c.Writer, c.Request)
duration := time.Since(start)

// 在响应完成后添加traceId到响应头
if span != nil {
    c.Header("X-Trace-Id", span.GetTraceID())
}
```

**修改后**:
```go
// 在代理请求之前添加traceId到请求头和响应头
if span != nil {
    // 1. 添加到请求头，转发给下游服务
    c.Request.Header.Set("X-Trace-Id", span.GetTraceID())
    // 2. 添加到响应头，返回给客户端
    c.Header("X-Trace-Id", span.GetTraceID())
}

// 执行代理请求
start := time.Now()
targetService.ReverseProxy.ServeHTTP(c.Writer, c.Request)
duration := time.Since(start)
```

## 功能说明

现在网关服务会在两个地方添加 `X-Trace-Id`：

1. **转发请求到其他服务时**：在请求头中添加 `X-Trace-Id`，这样下游服务也能获取到追踪ID
2. **返回给客户端时**：在响应头中添加 `X-Trace-Id`，让客户端能看到追踪ID

## 测试结果

**测试命令**:
```bash
curl -v -X GET "http://localhost:8080/api/v1/courses/categories?page=1&pageSize=10" -H "Content-Type: application/json"
```

**测试结果**:
```
< HTTP/1.1 200 OK
< X-Trace-Id: 91f77cf0ae815834dbfed403c60eb7ab
< Content-Type: application/json; charset=utf-8
...
```

**✅ 成功**：`X-Trace-Id` 响应头已正确添加，值为 `91f77cf0ae815834dbfed403c60eb7ab`

## 追踪功能验证

从日志可以看到追踪功能正在正常工作：

- 网关服务生成了trace_id
- 代理请求追踪完成
- 请求追踪完成
- 响应状态码200，响应大小1261字节
- 总耗时约8.7ms

## 修改时间

- **修改日期**: 2025-08-20
- **修改人员**: AI Assistant
- **修改原因**: 修复X-Trace-Id响应头无法获取的问题
- **修改状态**: ✅ 已完成并验证通过

## 注意事项

1. 响应头必须在 `ReverseProxy.ServeHTTP` 执行之前设置
2. 同时设置请求头和响应头，确保上下游都能获取到追踪ID
3. 只有在 `span != nil` 时才添加追踪头，避免空指针错误
