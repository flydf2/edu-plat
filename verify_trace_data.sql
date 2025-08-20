-- 验证模拟 trace 数据的查询语句

-- 1. 查看所有服务的 span 数量
SELECT 
    service_name, 
    COUNT(*) as span_count,
    MIN(created_at) as first_span,
    MAX(created_at) as last_span
FROM trace_service.trace_service_spans 
GROUP BY service_name 
ORDER BY span_count DESC;

-- 2. 查看最近的 trace 记录
SELECT 
    service_name,
    operation_name,
    status,
    created_at
FROM trace_service.trace_service_spans 
ORDER BY created_at DESC 
LIMIT 30;

-- 3. 查看特定服务的 trace 记录
SELECT 
    service_name,
    operation_name,
    status,
    created_at,
    tags
FROM trace_service.trace_service_spans 
WHERE service_name LIKE '%_service'
ORDER BY created_at DESC;
