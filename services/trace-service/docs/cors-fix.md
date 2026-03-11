# CORS 配置修复文档

## 问题描述

前端调用后端 API 时遇到 CORS 错误：
```
已拦截跨源请求：同源策略禁止读取位于 http://localhost:8097/query/analytics/statistics 的远程资源。
（原因：CORS 预检响应的 'Access-Control-Allow-Headers'，不允许使用头 'x-request-id'）
```

## 问题分析

1. **缺少请求头支持**: CORS 配置中没有包含 `x-request-id` 等自定义请求头
2. **预检请求失败**: 浏览器发送 OPTIONS 预检请求时，后端没有正确响应
3. **头名称不匹配**: 前端发送的是小写的 `x-request-id`，但后端可能期望大写

## 解决方案

### 1. 更新 CORS 中间件配置

修改 `internal/middleware/cors.go` 文件：

```go
func CORSMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 设置允许的Origin
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
        c.Writer.Header().Set("Access-Control-Allow-Headers", 
            "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, "+
            "Authorization, accept, origin, Cache-Control, X-Requested-With, "+
            "x-request-id, X-Request-ID, X-Trace-ID, X-Span-ID")
        c.Writer.Header().Set("Access-Control-Allow-Methods", 
            "POST, OPTIONS, GET, PUT, DELETE, PATCH")
        c.Writer.Header().Set("Access-Control-Expose-Headers", 
            "Content-Length, Access-Control-Allow-Origin, "+
            "Access-Control-Allow-Headers, Content-Type, "+
            "X-Trace-ID, X-Span-ID, x-request-id, X-Request-ID")
        c.Writer.Header().Set("Access-Control-Max-Age", "86400")

        // 处理预检请求
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(http.StatusNoContent)
            return
        }

        c.Next()
    }
}
```

### 2. 支持的请求头

现在支持以下自定义请求头：

- `x-request-id` / `X-Request-ID` - 请求标识符
- `X-Trace-ID` - 链路追踪标识符
- `X-Span-ID` - 跨度标识符
- `Authorization` - 认证头
- 其他标准 HTTP 头

### 3. 支持的 HTTP 方法

- `GET` - 获取数据
- `POST` - 创建数据
- `PUT` - 更新数据
- `DELETE` - 删除数据
- `PATCH` - 部分更新
- `OPTIONS` - 预检请求

## 测试验证

### 运行 CORS 测试脚本

```bash
./scripts/test-cors.sh
```

### 手动测试

1. **测试预检请求**:
```bash
curl -X OPTIONS "http://localhost:8097/query/analytics/statistics" \
  -H "Origin: http://localhost:3000" \
  -H "Access-Control-Request-Method: GET" \
  -H "Access-Control-Request-Headers: x-request-id"
```

2. **测试实际 API 调用**:
```bash
curl "http://localhost:8097/query/analytics/statistics" \
  -H "Origin: http://localhost:3000" \
  -H "x-request-id: test-123"
```

## 配置说明

### Access-Control-Allow-Headers

包含所有前端可能使用的请求头，确保预检请求通过。

### Access-Control-Expose-Headers

允许前端访问的响应头，包括自定义的追踪标识符。

### Access-Control-Max-Age

预检请求的缓存时间（24小时），减少重复的预检请求。

## 注意事项

1. **安全性**: 生产环境中应该限制 `Access-Control-Allow-Origin` 为特定域名
2. **性能**: 预检请求会增加首次请求的延迟
3. **兼容性**: 确保所有前端框架都支持这些 CORS 配置

## 修复结果

✅ CORS 预检请求正常响应 (204 No Content)  
✅ 支持 `x-request-id` 等自定义请求头  
✅ 支持所有必要的 HTTP 方法  
✅ 前端可以正常调用后端 API  
✅ 预检请求缓存 24 小时  

现在你的前端项目应该可以完全正常调用 Trace Service 的 API 了！
