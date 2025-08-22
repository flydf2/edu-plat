# Collect Service - 获取指定内容对象收藏数量接口开发记录

## 接口描述

新增了一个接口用于获取指定内容对象的收藏数量，无需用户登录即可访问。

## 接口信息

- **接口路径**: `GET /api/v1/collects/count/:content_type/:content_id`
- **接口名称**: `GetCollectCountByContentTypeAndContentID`
- **功能描述**: 获取指定内容对象的收藏数量
- **认证要求**: 无需认证（公开接口）

## 请求参数

### 路径参数

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| content_type | string | 是 | 内容类型（如：course、article、video） |
| content_id | uint | 是 | 内容ID |

### 请求示例

```
GET /api/v1/collects/count/course/123
GET /api/v1/collects/count/article/456
GET /api/v1/collects/count/video/789
```

## 响应格式

### 成功响应

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "count": 42
  }
}
```

### 错误响应

#### 参数错误 (400)

```json
{
  "code": 400,
  "message": "请求参数错误",
  "data": {
    "error": "内容ID格式不正确"
  }
}
```

#### 服务器错误 (500)

```json
{
  "code": 500,
  "message": "获取收藏数量失败",
  "data": {
    "error": "数据库连接失败"
  }
}
```

## 实现细节

### 1. Repository 层

在 `CollectRepository` 接口中添加了新方法：

```go
// CountByContentTypeAndContentID 统计指定内容对象的收藏数量
CountByContentTypeAndContentID(ctx context.Context, contentType string, contentID uint) (int64, error)
```

实现方法：

```go
func (r *collectRepository) CountByContentTypeAndContentID(ctx context.Context, contentType string, contentID uint) (int64, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&model.Collect{}).
		Where("content_type = ? AND content_id = ?", contentType, contentID).
		Count(&count).Error

	return count, err
}
```

### 2. Service 层

在 `CollectService` 接口中添加了新方法：

```go
// GetCollectCountByContentTypeAndContentID 获取指定内容对象的收藏数量
GetCollectCountByContentTypeAndContentID(ctx context.Context, contentType string, contentID uint) (int64, error)
```

实现方法：

```go
func (s *collectService) GetCollectCountByContentTypeAndContentID(ctx context.Context, contentType string, contentID uint) (int64, error) {
	return s.collectRepo.CountByContentTypeAndContentID(ctx, contentType, contentID)
}
```

### 3. Handler 层

新增了 `GetCollectCountByContentTypeAndContentID` 方法：

```go
func (h *CollectHandler) GetCollectCountByContentTypeAndContentID(c *gin.Context) {
	contentType := c.Param("content_type")
	contentID, err := strconv.ParseUint(c.Param("content_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"无效的内容ID",
			map[string]interface{}{"error": "内容ID格式不正确"},
		))
		return
	}

	count, err := h.collectService.GetCollectCountByContentTypeAndContentID(c.Request.Context(), contentType, uint(contentID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"获取收藏数量失败",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"count": count,
	}))
}
```

## 路由配置

在 `RegisterRoutes` 方法中已经配置了路由：

```go
collectRoutes.GET("/count/:content_type/:content_id", h.GetCollectCountByContentTypeAndContentID)
```

## 数据库查询

该接口使用以下 SQL 查询：

```sql
SELECT COUNT(*) FROM collects WHERE content_type = ? AND content_id = ?
```

## 使用场景

1. **内容展示页面**: 显示课程、文章、视频等内容的收藏数量
2. **内容列表页面**: 在内容列表中显示每个内容的收藏数
3. **统计分析**: 统计特定内容的受欢迎程度
4. **公开数据**: 无需登录即可获取的公开信息

## 性能考虑

1. **索引优化**: 建议在 `(content_type, content_id)` 字段上创建复合索引
2. **缓存策略**: 对于热门内容，可以考虑添加缓存机制
3. **查询优化**: 使用 COUNT(*) 进行计数，避免获取具体数据

## 测试建议

1. **正常场景测试**: 测试各种内容类型和ID的组合
2. **边界值测试**: 测试不存在的content_id、空字符串等
3. **性能测试**: 测试高并发场景下的响应时间
4. **数据一致性测试**: 验证返回的收藏数量与实际数据库记录一致

## 相关文件

- `services/collect-service/internal/handler/collect_handler.go`
- `services/collect-service/internal/service/collect_service.go`
- `services/collect-service/internal/repository/collect_repository.go`

## 开发时间

2024年12月21日
