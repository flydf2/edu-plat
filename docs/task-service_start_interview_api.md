# 开始面试API实现

## 修改内容

### 1. 在service层添加StartInterview方法

在`/System/Volumes/Data/webcode/service-edt-plat/services/task-service/internal/service/interview_service.go`文件中添加了`StartInterview`方法，实现了开始面试的核心业务逻辑。

```go
// StartInterview 开始面试
func (s *InterviewService) StartInterview(ctx context.Context, userID uint, interviewID uint) error {
	var interview model.Interview
	if err := s.db.WithContext(ctx).First(&interview, interviewID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("面试不存在")
		}
		return err
	}

	// 验证用户权限
	if interview.InterviewerID != userID && interview.IntervieweeID != userID {
		return errors.New("无权限操作此面试")
	}

	// 检查面试状态是否允许开始
	if interview.Status != string(dto.InterviewStatusConfirmed) {
		return errors.New("只有已确认的面试才能开始")
	}

	// 可以在这里添加开始面试的额外逻辑
	// 例如：记录开始时间、生成会议链接等

	// 保存更新
	if err := s.db.WithContext(ctx).Save(&interview).Error; err != nil {
		return err
	}

	return nil
}
```

### 2. 在handler层添加StartInterview处理函数和路由注册

在`/System/Volumes/Data/webcode/service-edt-plat/services/task-service/internal/handler/interview_handler.go`文件中添加了`StartInterview`处理函数，并在`RegisterRoutes`方法中注册了对应的路由。

```go
// StartInterview 开始面试
// @Summary 开始面试
// @Description 开始指定的面试
// @Tags 面试管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Param id path int true "面试ID"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 401 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/interviews/{id}/start [post]
func (h *InterviewHandler) StartInterview(c *gin.Context) {
	interviewID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.NewAPIResponse(http.StatusBadRequest, "无效的面试ID", nil))
		return
	}

	userID := c.GetUint("user_id")
	if err := h.interviewService.StartInterview(c.Request.Context(), userID, uint(interviewID)); err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewAPIResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	c.JSON(http.StatusOK, dto.NewAPIResponse(http.StatusOK, "面试已开始", nil))
}
```

路由注册：
```go
// RegisterRoutes 注册路由
func (h *InterviewHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	interviewGroup := router.Group("/interviews")
	{
		// 其他路由...
		interviewGroup.POST("/:id/start", authMiddleware, h.StartInterview) // 新增开始面试路由
	}
}
```

## API说明

新增的开始面试API支持以下功能：

1. **路径**：`/api/v1/interviews/{id}/start`
2. **方法**：`POST`
3. **参数**：
   - `Authorization`：Bearer token，用于身份验证
   - `id`：面试ID，从URL路径中获取
4. **返回结果**：
   - 成功：HTTP 200，返回消息"面试已开始"
   - 失败：根据错误类型返回相应的HTTP状态码和错误消息

## 业务逻辑说明

1. 验证面试ID是否有效
2. 验证用户是否有权限操作该面试（必须是面试官或面试者）
3. 验证面试状态是否为已确认（只有已确认的面试才能开始）
4. 目前实现为基础版本，未来可以根据需要扩展额外的开始面试逻辑，如记录开始时间、生成会议链接等

## 注意事项

1. 调用此API前，面试必须处于已确认状态
2. 只有面试官或面试者才能开始面试
3. 此API目前主要用于状态流转和权限验证，未来可能扩展更多功能

## 测试建议

1. 测试用已确认状态的面试ID调用此API
2. 测试用待确认、已完成或已取消状态的面试ID调用此API（应返回相应的错误信息）
3. 测试用非面试官或非面试者的身份调用此API（应返回权限错误）

## 变更记录

- 2023-08-15：添加开始面试API的初步实现