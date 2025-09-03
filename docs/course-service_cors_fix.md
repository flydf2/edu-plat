# 课程服务 - CORS跨域问题修复记录

## 问题描述
在向 `POST http://localhost:8080/api/v1/courses` 发送请求时，前端脚本无法获取响应主体，出现了 `CORS Missing Allow Origin` 错误。这表明服务器没有正确设置跨域资源共享(CORS)头信息，导致浏览器出于安全考虑阻止了前端获取响应数据。

## 问题分析
经过代码检查，发现以下问题：

1. 虽然在 `main.go` 中已经正确应用了 `CorsMiddleware`，但在某些特定情况下（如认证失败），CORS头信息可能没有被正确传递到客户端。

2. 认证中间件 (`auth.go`) 在处理未授权请求时直接返回响应，没有确保CORS头信息被设置，这导致在这些错误情况下出现跨域问题。

3. 原始的 `CorsMiddleware` 实现可以进一步优化，添加 `Vary: Origin` 头部以更好地支持不同的源。

## 修复措施

### 1. 增强 CORS 中间件

修改了 `middleware/cors.go` 文件，添加了以下改进：
- 添加了 `Vary: Origin` 头部，以支持不同的源请求
- 添加了更明确的注释，确保CORS中间件的目的和行为清晰
- 调整了代码结构，使逻辑更加清晰

```go
// 在所有请求中添加CORS头
c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
// 添加Vary头部以支持不同的Origin
c.Writer.Header().Set("Vary", "Origin")
```

### 2. 修复认证中间件中的CORS问题

修改了 `middleware/auth.go` 文件，在所有可能返回错误响应的地方都添加了CORS头设置：
- 在未提供认证token时设置CORS头
- 在token格式错误时设置CORS头
- 在token无效时设置CORS头
- 在token过期时设置CORS头

每个错误情况的处理都添加了以下代码：

```go
// 设置CORS头
c.Header("Access-Control-Allow-Origin", "*")
c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
```

## 修复效果

这些修改确保了无论请求是否通过认证，服务器都能正确地设置CORS头信息。现在，前端应用应该能够正常接收来自 `POST http://localhost:8080/api/v1/courses` 端点的响应，无论是成功还是失败的情况。

## 注意事项

- 为了安全考虑，在生产环境中可能需要将 `Access-Control-Allow-Origin` 的值从 `*` 改为具体的可信域名列表
- 请确保所有API端点都遵循类似的CORS处理模式，以避免类似问题的再次发生

修改日期：2025-08-25