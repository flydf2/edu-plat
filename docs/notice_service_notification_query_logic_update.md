# Notice Service 通知查询逻辑更新记录

## 修改日期
2025-08-23

## 修改内容
更新了 `GET /api/v1/notifications` 接口的查询逻辑，使其能够同时返回全局通知和用户专属通知。

## 业务需求
用户需要看到两种类型的通知：
1. **全局通知**: `target_user_id = 0` 的通知，所有人可见
2. **用户专属通知**: `target_user_id = 当前登录用户ID` 的通知，专门发给当前用户

## 技术实现

### 1. Service层修改

#### 接口更新
```go
// 修改前
GetUserNotifications(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error)

// 修改后
GetUserNotifications(ctx context.Context, userID uint, page, pageSize int, includeGlobal bool) ([]*model.Notification, int64, error)
```

#### 实现更新
```go
func (s *notificationService) GetUserNotifications(ctx context.Context, userID uint, page, pageSize int, includeGlobal bool) ([]*model.Notification, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	// 如果包含全局通知，则查询全局通知和用户专属通知
	if includeGlobal {
		return s.notificationRepo.GetByUserIDWithGlobal(ctx, userID, page, pageSize)
	}
	
	// 否则只查询用户专属通知
	return s.notificationRepo.GetByUserID(ctx, userID, page, pageSize)
}
```

### 2. Repository层修改

#### 接口新增
```go
// 新增方法
GetByUserIDWithGlobal(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error)
```

#### 实现新增
```go
func (r *notificationRepository) GetByUserIDWithGlobal(ctx context.Context, userID uint, page, pageSize int) ([]*model.Notification, int64, error) {
	var notifications []*model.Notification
	var total int64

	// 计算总数：全局通知（target_user_id = 0）+ 用户专属通知（target_user_id = userID）
	err := r.db.WithContext(ctx).Model(&model.Notification{}).
		Where("(target_user_id = ? OR target_user_id = ?)", 0, userID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 查询分页数据：全局通知 + 用户专属通知
	err = r.db.WithContext(ctx).
		Where("(target_user_id = ? OR target_user_id = ?)", 0, userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&notifications).Error

	return notifications, total, err
}
```

### 3. Handler层修改

#### 调用更新
```go
// 修改前
notifications, total, err := h.notificationService.GetUserNotifications(c.Request.Context(), uint(userID), page, pageSize)

// 修改后
// 获取用户通知列表，包括全局通知（target_user_id = 0）和用户专属通知（target_user_id = userID）
notifications, total, err := h.notificationService.GetUserNotifications(c.Request.Context(), uint(userID), page, pageSize, true)
```

## 查询逻辑说明

### SQL查询条件
```sql
-- 查询条件
WHERE (target_user_id = 0 OR target_user_id = ?)

-- 具体示例（假设当前用户ID为101）
WHERE (target_user_id = 0 OR target_user_id = 101)
```

### 返回数据说明
1. **全局通知**: `target_user_id = 0` 的通知，如系统公告、活动通知等
2. **用户专属通知**: `target_user_id = 101` 的通知，如个人消息、课程推荐等

### 排序规则
- 按 `created_at DESC` 排序，最新的通知在前
- 全局通知和用户专属通知混合排序

## 测试验证

### 测试页面
创建了 `test_notification_api.html` 测试页面，包含：
- 通知列表查询功能
- 通知创建功能
- 统计信息显示（全局通知数量、用户专属通知数量）
- 分页功能

### 测试步骤
1. 启动notice-service服务
2. 在浏览器中打开测试页面
3. 创建一些测试通知（包括全局通知和用户专属通知）
4. 查询通知列表，验证返回结果

### 预期结果
- 能够看到 `target_user_id = 0` 的全局通知
- 能够看到 `target_user_id = 当前用户ID` 的用户专属通知
- 总数统计正确
- 分页功能正常

## 兼容性说明

### 向后兼容
- 原有的 `GetByUserID` 方法保持不变
- 新增的 `GetByUserIDWithGlobal` 方法提供扩展功能
- Handler层默认使用新的查询逻辑

### 性能影响
- 查询条件从单一条件变为OR条件，可能影响性能
- 建议在 `target_user_id` 字段上建立索引
- 分页查询限制最大100条，避免性能问题

## 注意事项

1. **权限控制**: 全局通知对所有用户可见，用户专属通知只对目标用户可见
2. **数据一致性**: 确保 `target_user_id = 0` 的通知确实是全局通知
3. **性能优化**: 考虑在 `target_user_id` 字段上建立复合索引
4. **缓存策略**: 全局通知可以考虑缓存，减少数据库查询

## 后续优化建议

1. **通知分类**: 在返回结果中标识通知类型（全局/用户专属）
2. **过滤功能**: 支持按通知类型过滤
3. **批量操作**: 支持批量标记全局通知为已读
4. **实时推送**: 考虑使用WebSocket推送新通知

## 相关文件

### 修改的文件
- `internal/service/notification_service.go`
- `internal/repository/notification_repository.go`
- `internal/handler/notification_handler.go`

### 新增的文件
- `test_notification_api.html` (测试页面)

### 更新的文档
- `docs/api/notice-service-api-documentation.md`
- `docs/api/global_notice_api_implementation.md`

## 总结

本次更新成功实现了通知查询逻辑的优化，使用户能够同时看到全局通知和用户专属通知。通过分层架构的设计，保持了代码的清晰性和可维护性，同时提供了灵活的查询选项。测试页面验证了功能的正确性，为后续的功能扩展奠定了良好的基础。
