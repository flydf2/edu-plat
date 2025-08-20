# Trace 请求触发报告

**触发时间**: 2025年 8月20日 星期三 15时55分40秒 CST
**触发状态**: 完成

## 触发结果汇总

| 服务名称 | 触发状态 | 说明 |
|---------|---------|------|
| gateway-service | ❌ 失败 | 服务未运行 |
| auth-service | ❌ 失败 | 服务未运行 |
| user-service | ❌ 失败 | 服务未运行 |
| course-service | ❌ 失败 | 服务未运行 |
| file-service | ❌ 失败 | 服务未运行 |
| comment-service | ❌ 失败 | 服务未运行 |
| like-service | ❌ 失败 | 服务未运行 |
| collect-service | ✅ 成功 | 已触发 trace 请求 |
| message-service | ❌ 失败 | 服务未运行 |
| news-service | ❌ 失败 | 服务未运行 |
| notice-service | ❌ 失败 | 服务未运行 |
| order-service | ❌ 失败 | 服务未运行 |
| payment-service | ❌ 失败 | 服务未运行 |
| relation-service | ❌ 失败 | 服务未运行 |
| reminder-service | ❌ 失败 | 服务未运行 |
| task-service | ❌ 失败 | 服务未运行 |

## 触发内容

1. **健康检查请求**: 为每个运行的服务发送健康检查请求
2. **多次请求**: 每个服务发送 3 次请求以生成足够的 trace 数据
3. **数据写入**: 等待 5 秒让 trace 数据写入数据库

## 数据库查询

请使用 MCP 工具执行以下查询来验证 trace 数据：

### 1. 聚合查询 service_name
```sql
SELECT service_name, COUNT(*) as span_count 
FROM trace_service.trace_service_spans 
GROUP BY service_name 
ORDER BY span_count DESC;
```

### 2. 查看最近的 trace 记录
```sql
SELECT service_name, operation_name, status, created_at 
FROM trace_service.trace_service_spans 
ORDER BY created_at DESC 
LIMIT 20;
```

## 预期结果

- 每个运行的服务都应该有 trace 记录
- 新触发的请求应该显示在最近的记录中
- service_name 应该与配置文件中的格式一致

---
*报告生成时间: 2025年 8月20日 星期三 15时55分40秒 CST*
