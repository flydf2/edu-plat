# Trace Service 时间戳单位转换修复

## 问题描述

在 Trace Service 中，前端传入的时间戳参数使用**秒单位**，但数据库存储的是**毫秒单位**。这导致了时间范围查询不准确的问题。

## 修复内容

已对以下文件中的时间戳处理逻辑进行了修改，确保将传入的秒单位时间戳转换为毫秒单位：

### 1. trace_handler.go

修改了以下两个方法：

- **ListTraces**：添加了 startTimeFrom 和 startTimeTo 的秒转毫秒转换
- **ListSpans**：添加了 startTimeFrom 和 startTimeTo 的秒转毫秒转换

### 2. analytics_handler.go

修改了以下七个方法：

- **GetStatistics**：添加了 startTimeFrom 和 startTimeTo 的秒转毫秒转换
- **GetServiceStatistics**：添加了 startTimeFrom 和 startTimeTo 的秒转毫秒转换
- **GetOperationStatistics**：添加了 startTimeFrom 和 startTimeTo 的秒转毫秒转换
- **GetServiceTopology**：添加了 startTimeFrom 和 startTimeTo 的秒转毫秒转换
- **GetTimeSeries**：添加了 startTimeFrom 和 startTimeTo 的秒转毫秒转换
- **GetComprehensiveStatistics**：添加了 startTimeFrom 和 startTimeTo 的秒转毫秒转换

## 实现细节

在每个需要处理时间戳的方法中，添加了以下转换逻辑：

```go
// 对于 QueryString 绑定的参数
if startTimeFromStr := c.Query("startTimeFrom"); startTimeFromStr != "" {
    if startTimeFrom, err := strconv.ParseInt(startTimeFromStr, 10, 64); err == nil {
        req.StartTimeFrom = startTimeFrom * 1000 // 秒转毫秒
    }
}

// 对于直接解析的参数
startTimeFrom, err := strconv.ParseInt(startTimeFromStr, 10, 64)
if err != nil {
    // 错误处理
    return
}
startTimeFrom *= 1000 // 秒转毫秒
```

## 额外代码修复

在修复时间戳单位转换的过程中，还发现并修复了trace_handler.go文件中的两个未定义类型错误：

1. `response.TraceListResponse` 类型未定义
2. `response.SpanListResponse` 类型未定义

修复方法：将这些不存在的类型替换为使用 `map[string]interface{}` 来构建响应数据。

```go
// 修复前
spanListResponse := &response.SpanListResponse{
    Spans:    pagedResult.Data.([]response.SpanResponse),
    Total:    pagedResult.Total,
    Page:     pagedResult.Page,
    PageSize: pagedResult.PageSize,
    HasNext:  pagedResult.Page < pagedResult.TotalPage,
    HasPrev:  pagedResult.Page > 1,
}

// 修复后
responseData := map[string]interface{}{
    "spans":    pagedResult.Data.([]response.SpanResponse),
    "total":    pagedResult.Total,
    "page":     pagedResult.Page,
    "pageSize": pagedResult.PageSize,
    "hasNext":  pagedResult.Page < pagedResult.TotalPage,
    "hasPrev":  pagedResult.Page > 1,
}
```

## 影响范围

此修复影响所有涉及时间范围查询的API端点，确保这些端点能够正确地处理前端传入的秒单位时间戳，并与数据库中的毫秒单位时间戳兼容。同时，修复了代码中的类型错误，确保服务能够正常编译运行。

## 验证方法

1. 调用包含时间范围参数的API端点（如 `/api/v1/traces?startTimeFrom=1620000000&startTimeTo=1620086400`）
2. 验证返回的结果是否符合预期的时间范围

## 修改时间

2024-10-21 15:30:00