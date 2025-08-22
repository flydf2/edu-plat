# 课程服务学习进度更新接口日期时间格式修复

## 问题描述

学习进度更新接口 `PUT /api/v1/courses/:id/progress` 在处理 `last_study_time` 字段时出现日期时间格式错误：

```
Error 1292 (22007): Incorrect datetime value: '2025-08-22T15:39:50.055Z' for column 'last_study_time' at row 1
```

## 问题原因

1. 前端发送的 `last_study_time` 是 ISO 8601 格式的字符串（如 `'2025-08-22T15:39:50.055Z'`）
2. 数据库模型中 `LastStudyTime` 字段定义为 `time.Time` 类型
3. 原代码直接将字符串传递给数据库更新，导致类型不匹配

## 修复方案

### 1. 修改接口定义

将 `lastStudyTime` 参数类型从 `string` 改为 `*time.Time`：

- `services/course-service/internal/service/course_service.go`
- `services/course-service/internal/repository/course_repository.go`

### 2. 修改实现逻辑

在 Handler 层添加时间字符串解析逻辑，支持多种 ISO 8601 格式：

```go
// 解析时间字符串
var parsedTime *time.Time
if req.LastStudyTime != "" {
    // 尝试解析ISO 8601格式的时间字符串
    parsed, err := time.Parse(time.RFC3339, req.LastStudyTime)
    if err != nil {
        // 如果RFC3339解析失败，尝试其他常见格式
        parsed, err = time.Parse("2006-01-02T15:04:05.000Z", req.LastStudyTime)
        if err != nil {
            // 如果还是失败，尝试不带毫秒的格式
            parsed, err = time.Parse("2006-01-02T15:04:05Z", req.LastStudyTime)
            if err != nil {
                log.Error("Failed to parse last study time", zap.String("lastStudyTime", req.LastStudyTime), zap.Error(err))
                c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
                    http.StatusBadRequest,
                    "Invalid time format",
                    map[string]interface{}{"error": fmt.Sprintf("invalid time format: %s", req.LastStudyTime)},
                ))
                return
            }
        }
    }
    parsedTime = &parsed
}
```

### 3. 支持的日期时间格式

- RFC3339 标准格式：`2006-01-02T15:04:05Z07:00`
- 带毫秒的 ISO 8601：`2006-01-02T15:04:05.000Z`
- 不带毫秒的 ISO 8601：`2006-01-02T15:04:05Z`

## 修改的文件

1. `services/course-service/internal/handler/course_handler.go` - 添加时间解析逻辑
2. `services/course-service/internal/service/course_service.go` - 修改接口定义
3. `services/course-service/internal/service/course_service_impl.go` - 修改实现签名
4. `services/course-service/internal/repository/course_repository.go` - 修改接口定义
5. `services/course-service/internal/repository/course_repository_impl.go` - 修改实现签名和逻辑

## 测试建议

1. 测试不同格式的日期时间字符串
2. 验证数据库更新是否成功
3. 检查错误处理是否正确

## 注意事项

- 遵循项目规则：不使用嵌套查询
- 所有修改记录都保存在项目的 docs 目录下
- 保持代码的简洁性和可维护性
