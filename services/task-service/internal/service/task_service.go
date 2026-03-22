package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/flydf2/edu-plat/services/task-service/internal/dto"
	"github.com/flydf2/edu-plat/services/task-service/internal/model"
	"github.com/flydf2/edu-plat/services/task-service/internal/repository"
)

// TaskService 任务服务接口
type TaskService interface {
	CreateTask(ctx context.Context, req *dto.CreateTaskRequest, userID uint) (*dto.TaskResponse, error)
	GetTask(ctx context.Context, id uint) (*dto.TaskResponse, error)
	GetTaskList(ctx context.Context, query *dto.TaskQuery) (*dto.TaskListResponse, error)
	UpdateTask(ctx context.Context, id uint, req *dto.UpdateTaskRequest, userID uint) (*dto.TaskResponse, error)
	DeleteTask(ctx context.Context, id uint, userID uint) error
	UpdateTaskStatus(ctx context.Context, id uint, req *dto.UpdateTaskStatusRequest, userID uint) error
	GetMyTasks(ctx context.Context, userID uint, query *dto.TaskQuery) (*dto.TaskListResponse, error)
	GetTaskStats(ctx context.Context, userID uint) (*dto.TaskStatsResponse, error)
	SearchTasks(ctx context.Context, keyword string, query *dto.TaskQuery) (*dto.TaskListResponse, error)
	GetRecommendations(ctx context.Context, userID uint, limit int) ([]dto.TaskResponse, error)
	GetPopularTasks(ctx context.Context, limit int) ([]dto.TaskResponse, error)
	BatchUpdateTaskStatus(ctx context.Context, req *dto.BatchTaskActionRequest, userID uint) error
	CheckEligibility(ctx context.Context, taskID uint, userID uint) (*dto.EligibilityResult, error)
	GetTeacherTaskStats(ctx context.Context, userID uint, req *dto.TeacherTaskStatsRequest) (*dto.TeacherTaskStats, error)
	GetTeacherStudentTasks(ctx context.Context, teacherID, studentID uint, page, pageSize int, status string) ([]model.TaskTransaction, int64, error)
	// 任务草稿相关方法
	SaveTaskDraft(ctx context.Context, req *dto.SaveTaskDraftRequest, userID uint) (*dto.TaskDraftResponse, error)
	GetTaskDraft(ctx context.Context, draftID uint, userID uint) (*dto.TaskDraftResponse, error)
	ListTaskDrafts(ctx context.Context, userID uint, page, pageSize int) (*dto.TaskDraftListResponse, error)
	DeleteTaskDraft(ctx context.Context, draftID uint, userID uint) error
	// 任务模板相关方法
	SaveTaskTemplate(ctx context.Context, req *dto.SaveTaskTemplateRequest, userID uint) (*dto.TaskTemplateResponse, error)
	GetTaskTemplate(ctx context.Context, templateID uint, userID uint) (*dto.TaskTemplateResponse, error)
	ListTaskTemplates(ctx context.Context, userID uint, isPublic *bool, page, pageSize int) (*dto.TaskTemplateListResponse, error)
	DeleteTaskTemplate(ctx context.Context, templateID uint, userID uint) error
	// 任务复制方法
	CopyTask(ctx context.Context, req *dto.CopyTaskRequest, userID uint) (*dto.TaskResponse, error)
	// 从模板创建任务方法
	CreateTaskFromTemplate(ctx context.Context, req *dto.CreateTaskFromTemplateRequest, userID uint) (*dto.TaskResponse, error)
}

// taskService 任务服务实现
type taskService struct {
	taskRepo        repository.TaskRepository
	applicationRepo repository.ApplicationRepository
}

// NewTaskService 创建任务服务
func NewTaskService(taskRepo repository.TaskRepository, applicationRepo repository.ApplicationRepository) TaskService {
	return &taskService{taskRepo: taskRepo, applicationRepo: applicationRepo}
}

// CreateTask 创建任务
func (s *taskService) CreateTask(ctx context.Context, req *dto.CreateTaskRequest, userID uint) (*dto.TaskResponse, error) {
	// 任务类型已在DTO层验证，此处不再重复验证

	// 创建任务模型 - 严格按照前端字段
	task := &model.Task{
		UserID:          userID,
		TaskType:        req.TaskType,
		TeachType:       req.TeachType,
		CourseType:      req.CourseType,
		ScheduleType:    req.ScheduleType,
		Title:           req.Title,
		Description:     req.Description,
		Subject:         req.Subject,
		Level:           req.Level,
		Grade:           req.Grade,
		StudentCount:    req.StudentCount,
		Requirements:    req.Requirements,
		PaymentMethods:  joinStringArray(req.PaymentMethods),
		Objectives:      req.Objectives,
		TeachingMethods: req.TeachingMethods,
		Commitments:     req.Commitments,
		Materials:       joinStringArray(req.Materials),
		Status:          "active",

		// 位置信息 - 直接使用前端字段
		LocationType: req.LocationType,
		Location: model.TaskLocation{
			Address:   req.Location.Address,
			Latitude:  req.Location.Latitude,
			Longitude: req.Location.Longitude,
			Radius:    req.Location.Radius,
		},

		// 时间安排 - 直接使用前端字段
		Schedule: model.Schedule{
			StartDate:      req.AvailableTime.StartDate,
			EndDate:        req.AvailableTime.EndDate,
			Duration:       req.Duration,
			Frequency:      req.Frequency,
			PreferredTimes: joinStringArray(req.PreferredTimes),
			TotalHours:     req.TotalHours,
		},

		// 价格信息 - 直接使用前端字段
		Price: model.Price{
			Amount: req.Price.Amount,
			Unit:   req.PriceType,
		},
	}

	// 保存任务
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	// 返回响应
	return s.convertToTaskResponse(task), nil
}

// GetTask 获取任务详情
func (s *taskService) GetTask(ctx context.Context, id uint) (*dto.TaskResponse, error) {
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return s.convertToTaskResponse(task), nil
}

// GetTaskList 获取任务列表
func (s *taskService) GetTaskList(ctx context.Context, query *dto.TaskQuery) (*dto.TaskListResponse, error) {
	// 设置默认值
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	tasks, total, err := s.taskRepo.GetList(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get task list: %w", err)
	}

	// 转换响应
	responses := make([]dto.TaskResponse, len(tasks))
	for i, task := range tasks {
		responses[i] = *s.convertToTaskResponse(&task)
	}

	return &dto.TaskListResponse{
		List:     responses,
		Total:    total,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

// UpdateTask 更新任务
func (s *taskService) UpdateTask(ctx context.Context, id uint, req *dto.UpdateTaskRequest, userID uint) (*dto.TaskResponse, error) {
	// 获取原任务
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	// 检查权限
	if task.UserID != userID {
		return nil, errors.New("permission denied: not task owner")
	}

	// 更新字段
	task.TaskType = req.TaskType
	task.TeachType = req.TeachType
	task.CourseType = req.CourseType
	task.ScheduleType = req.ScheduleType
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Subject != nil {
		task.Subject = *req.Subject
	}
	if req.Grade != nil {
		task.Grade = *req.Grade
	}
	task.Level = req.Level
	// 更新位置 - 严格按照前端字段
	if req.Location != nil {
		task.Location = model.TaskLocation{
			Address:   req.Location.Address,
			Latitude:  req.Location.Latitude,
			Longitude: req.Location.Longitude,
			Radius:    req.Location.Radius,
		}
	}
	if req.LocationType != nil {
		task.LocationType = *req.LocationType
	}

	// 更新时间安排 - 严格按照前端字段
	if req.AvailableTime != nil || req.Duration != nil || req.Frequency != nil || req.PreferredTimes != nil || req.TotalHours != nil {
		if req.AvailableTime != nil {
			task.Schedule.StartDate = req.AvailableTime.StartDate
			task.Schedule.EndDate = req.AvailableTime.EndDate
		}
		if req.Duration != nil {
			task.Schedule.Duration = *req.Duration
		}
		if req.Frequency != nil {
			task.Schedule.Frequency = *req.Frequency
		}
		if req.PreferredTimes != nil {
			task.Schedule.PreferredTimes = joinStringArray(req.PreferredTimes)
		}
		if req.TotalHours != nil {
			task.Schedule.TotalHours = *req.TotalHours
		}
	}

	// 更新价格信息 - 严格按照前端字段
	if req.Price != nil || req.PriceType != nil {
		if req.Price != nil {
			task.Price.Amount = req.Price.Amount
		}
		if req.PriceType != nil {
			task.Price.Unit = *req.PriceType
		}
	}
	task.PaymentMethods = joinStringArray(req.PaymentMethods)
	if req.StudentCount != nil {
		task.StudentCount = *req.StudentCount
	}
	if req.Requirements != nil {
		task.Requirements = *req.Requirements
	}
	task.Objectives = req.Objectives
	task.TeachingMethods = req.TeachingMethods
	task.Commitments = req.Commitments
	task.Materials = joinStringArray(req.Materials)

	// 保存更新
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}

	return s.convertToTaskResponse(task), nil
}

// DeleteTask 删除任务
func (s *taskService) DeleteTask(ctx context.Context, id uint, userID uint) error {
	// 获取任务
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	// 检查权限（管理员操作时跳过权限检查）
	if userID != 0 && task.UserID != userID {
		return errors.New("permission denied: not task owner")
	}

	// 删除任务
	if err := s.taskRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	return nil
}

// UpdateTaskStatus 更新任务状态
func (s *taskService) UpdateTaskStatus(ctx context.Context, id uint, req *dto.UpdateTaskStatusRequest, userID uint) error {
	// 获取任务
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	// 检查权限（管理员操作时跳过权限检查）
	if userID != 0 && task.UserID != userID {
		return errors.New("permission denied: not task owner")
	}

	// 验证状态转换
	if !isValidStatusTransition(task.Status, req.Status) {
		return fmt.Errorf("invalid status transition from %s to %s", task.Status, req.Status)
	}

	// 更新状态
	if err := s.taskRepo.UpdateStatus(ctx, id, req.Status); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	return nil
}

// GetMyTasks 获取我的任务
func (s *taskService) GetMyTasks(ctx context.Context, userID uint, query *dto.TaskQuery) (*dto.TaskListResponse, error) {
	// 设置默认值
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	tasks, total, err := s.taskRepo.GetMyTasks(ctx, userID, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get my tasks: %w", err)
	}

	// 转换响应
	responses := make([]dto.TaskResponse, len(tasks))
	for i, task := range tasks {
		responses[i] = *s.convertToTaskResponse(&task)
	}

	return &dto.TaskListResponse{
		List:     responses,
		Total:    total,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

// GetTaskStats 获取任务统计
func (s *taskService) GetTaskStats(ctx context.Context, userID uint) (*dto.TaskStatsResponse, error) {
	return s.taskRepo.GetStats(ctx, userID)
}

// GetTeacherTaskStats 获取教师任务统计
func (s *taskService) GetTeacherTaskStats(ctx context.Context, userID uint, req *dto.TeacherTaskStatsRequest) (*dto.TeacherTaskStats, error) {
	return s.taskRepo.GetTeacherTaskStats(ctx, userID, req)
}

// SearchTasks 搜索任务
func (s *taskService) SearchTasks(ctx context.Context, keyword string, query *dto.TaskQuery) (*dto.TaskListResponse, error) {
	// 设置默认值
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	tasks, total, err := s.taskRepo.Search(ctx, keyword, query)
	if err != nil {
		return nil, fmt.Errorf("failed to search tasks: %w", err)
	}

	// 转换响应
	responses := make([]dto.TaskResponse, len(tasks))
	for i, task := range tasks {
		responses[i] = *s.convertToTaskResponse(&task)
	}

	return &dto.TaskListResponse{
		List:     responses,
		Total:    total,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

// GetRecommendations 获取推荐任务
func (s *taskService) GetRecommendations(ctx context.Context, userID uint, limit int) ([]dto.TaskResponse, error) {
	if limit <= 0 {
		limit = 10
	}

	tasks, err := s.taskRepo.GetRecommendations(ctx, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get recommendations: %w", err)
	}

	responses := make([]dto.TaskResponse, len(tasks))
	for i, task := range tasks {
		responses[i] = *s.convertToTaskResponse(&task)
	}

	return responses, nil
}

// GetPopularTasks 获取热门任务
func (s *taskService) GetPopularTasks(ctx context.Context, limit int) ([]dto.TaskResponse, error) {
	if limit <= 0 {
		limit = 10
	}

	tasks, err := s.taskRepo.GetPopularTasks(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get popular tasks: %w", err)
	}

	responses := make([]dto.TaskResponse, len(tasks))
	for i, task := range tasks {
		responses[i] = *s.convertToTaskResponse(&task)
	}

	return responses, nil
}

// BatchUpdateTaskStatus 批量更新任务状态
func (s *taskService) BatchUpdateTaskStatus(ctx context.Context, req *dto.BatchTaskActionRequest, userID uint) error {
	if len(req.TaskIDs) == 0 {
		return errors.New("no task IDs provided")
	}

	// 验证操作类型
	var targetStatus string
	switch req.Action {
	case "pause":
		targetStatus = "paused"
	case "resume":
		targetStatus = "active"
	case "cancel":
		targetStatus = "cancelled"
	default:
		return errors.New("invalid action")
	}

	// 批量更新
	if err := s.taskRepo.BatchUpdateStatus(ctx, req.TaskIDs, targetStatus); err != nil {
		return fmt.Errorf("failed to batch update task status: %w", err)
	}

	return nil
}

// convertToTaskResponse 转换任务模型到响应
func (s *taskService) convertToTaskResponse(task *model.Task) *dto.TaskResponse {
	response := &dto.TaskResponse{
		ID:           task.ID,
		UserID:       task.UserID,
		TaskType:     task.TaskType,
		TeachType:    task.TeachType,
		CourseType:   task.CourseType,
		ScheduleType: task.ScheduleType,
		Title:        task.Title,
		Description:  task.Description,
		Subject:      task.Subject,
		Grade:        task.Grade,
		Level:        task.Level,
		Location: dto.LocationDTO{
			Address:      task.Location.Address,
			Latitude:     task.Location.Latitude,
			Longitude:    task.Location.Longitude,
			Radius:       task.Location.Radius,
			LocationType: task.LocationType,
		},
		Schedule: dto.ScheduleDTO{
			StartDate:      task.Schedule.StartDate,
			EndDate:        task.Schedule.EndDate,
			Duration:       task.Schedule.Duration,
			Frequency:      task.Schedule.Frequency,
			PreferredTimes: splitStringArray(task.Schedule.PreferredTimes),
			TotalHours:     task.Schedule.TotalHours,
		},
		Price: dto.PriceDTO{
			Amount: task.Price.Amount,
			Unit:   task.Price.Unit,
		},
		PaymentMethods:    splitStringArray(task.PaymentMethods),
		StudentCount:      task.StudentCount,
		Requirements:      task.Requirements,
		Objectives:        task.Objectives,
		TeachingMethods:   task.TeachingMethods,
		Commitments:       task.Commitments,
		Materials:         splitStringArray(task.Materials),
		Status:            task.Status,
		ApplicationsCount: task.ApplicationsCount,
		CreatedAt:         task.CreatedAt,
		UpdatedAt:         task.UpdatedAt,
	}

	return response
}

// isValidStatusTransition 检查状态转换是否有效
func isValidStatusTransition(from, to string) bool {
	validTransitions := map[string][]string{
		"active":    {"paused", "completed", "cancelled"},
		"paused":    {"active", "completed", "cancelled"},
		"completed": {"active"},
		"cancelled": {"active"},
	}

	allowed, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, status := range allowed {
		if status == to {
			return true
		}
	}
	return false
}

// Helper functions
func joinStringArray(arr any) string {
	// 使用json对象
	jsonStr, err := json.Marshal(arr)
	if err != nil {
		return string(jsonStr)
	}
	return string(jsonStr)
}

// splitStringArray 分割字符串数组
func splitStringArray(str string) any {
	var arr any
	json.Unmarshal([]byte(str), &arr)
	return arr
}

// CheckEligibility 检查用户是否有资格接任务
func (s *taskService) CheckEligibility(ctx context.Context, taskID uint, userID uint) (*dto.EligibilityResult, error) {
	// 1. 获取任务信息
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	// 2. 基本检查：确保任务状态为active
	if task.Status != "active" {
		return &dto.EligibilityResult{
				IsEligible: false,
				Reasons:    []string{"任务当前不可接单"},
			},
			nil
	}

	// 3. 查询用户是否已经申请了该任务
	hasExistingApplication, err := s.applicationRepo.HasExistingApplication(ctx, taskID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing application: %w", err)
	}

	// 检查是否已经申请了该任务
	if hasExistingApplication {
		return &dto.EligibilityResult{
				IsEligible: false,
				Reasons:    []string{"您已经申请了该任务"},
			},
			nil
	}

	// 4. 返回资格检查结果
	return &dto.EligibilityResult{
			IsEligible:  true,
			Reasons:     []string{},
			Score:       90.0, // 示例匹配度评分
			MissingInfo: map[string]string{},
		},
		nil
}

// GetTeacherStudentTasks 获取指定老师和学生的所有任务
func (s *taskService) GetTeacherStudentTasks(ctx context.Context, teacherID, studentID uint, page, pageSize int, status string) ([]model.TaskTransaction, int64, error) {
	// 设置默认值
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	// 调用仓库层的方法获取数据
	return s.taskRepo.GetTeacherStudentTasks(ctx, teacherID, studentID, page, pageSize, status)
}

// SaveTaskDraft 保存任务草稿
func (s *taskService) SaveTaskDraft(ctx context.Context, req *dto.SaveTaskDraftRequest, userID uint) (*dto.TaskDraftResponse, error) {
	// 将任务数据转换为JSON字符串
	taskDataJSON, err := json.Marshal(req.TaskData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal task data: %w", err)
	}

	// 创建任务草稿
	draft := &model.TaskDraft{
		UserID:    userID,
		DraftName: req.DraftName,
		TaskData:  string(taskDataJSON),
	}

	// 保存草稿
	if err := s.taskRepo.SaveTaskDraft(ctx, draft); err != nil {
		return nil, fmt.Errorf("failed to save task draft: %w", err)
	}

	// 解析任务数据
	var taskData any
	if err := json.Unmarshal([]byte(draft.TaskData), &taskData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task data: %w", err)
	}

	// 构建响应
	response := &dto.TaskDraftResponse{
		ID:        draft.ID,
		UserID:    draft.UserID,
		DraftName: draft.DraftName,
		TaskData:  taskData,
		CreatedAt: draft.CreatedAt,
		UpdatedAt: draft.UpdatedAt,
	}

	return response, nil
}

// GetTaskDraft 获取任务草稿
func (s *taskService) GetTaskDraft(ctx context.Context, draftID uint, userID uint) (*dto.TaskDraftResponse, error) {
	// 获取草稿
	draft, err := s.taskRepo.GetTaskDraft(ctx, draftID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task draft: %w", err)
	}

	// 解析任务数据
	var taskData any
	if err := json.Unmarshal([]byte(draft.TaskData), &taskData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task data: %w", err)
	}

	// 构建响应
	response := &dto.TaskDraftResponse{
		ID:        draft.ID,
		UserID:    draft.UserID,
		DraftName: draft.DraftName,
		TaskData:  taskData,
		CreatedAt: draft.CreatedAt,
		UpdatedAt: draft.UpdatedAt,
	}

	return response, nil
}

// ListTaskDrafts 获取任务草稿列表
func (s *taskService) ListTaskDrafts(ctx context.Context, userID uint, page, pageSize int) (*dto.TaskDraftListResponse, error) {
	// 设置默认值
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	// 获取草稿列表
	drafts, total, err := s.taskRepo.ListTaskDrafts(ctx, userID, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to get task drafts: %w", err)
	}

	// 构建响应
	responses := make([]dto.TaskDraftResponse, len(drafts))
	for i, draft := range drafts {
		var taskData any
		if err := json.Unmarshal([]byte(draft.TaskData), &taskData); err != nil {
			return nil, fmt.Errorf("failed to unmarshal task data: %w", err)
		}

		responses[i] = dto.TaskDraftResponse{
			ID:        draft.ID,
			UserID:    draft.UserID,
			DraftName: draft.DraftName,
			TaskData:  taskData,
			CreatedAt: draft.CreatedAt,
			UpdatedAt: draft.UpdatedAt,
		}
	}

	return &dto.TaskDraftListResponse{
		List:     responses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// DeleteTaskDraft 删除任务草稿
func (s *taskService) DeleteTaskDraft(ctx context.Context, draftID uint, userID uint) error {
	return s.taskRepo.DeleteTaskDraft(ctx, draftID, userID)
}

// SaveTaskTemplate 保存任务模板
func (s *taskService) SaveTaskTemplate(ctx context.Context, req *dto.SaveTaskTemplateRequest, userID uint) (*dto.TaskTemplateResponse, error) {
	// 将任务数据转换为JSON字符串
	taskDataJSON, err := json.Marshal(req.TaskData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal task data: %w", err)
	}

	// 创建任务模板
	template := &model.TaskTemplate{
		UserID:       userID,
		TemplateName: req.TemplateName,
		TaskData:     string(taskDataJSON),
		IsPublic:     req.IsPublic,
	}

	// 保存模板
	if err := s.taskRepo.SaveTaskTemplate(ctx, template); err != nil {
		return nil, fmt.Errorf("failed to save task template: %w", err)
	}

	// 解析任务数据
	var taskData any
	if err := json.Unmarshal([]byte(template.TaskData), &taskData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task data: %w", err)
	}

	// 构建响应
	response := &dto.TaskTemplateResponse{
		ID:           template.ID,
		UserID:       template.UserID,
		TemplateName: template.TemplateName,
		TaskData:     taskData,
		IsPublic:     template.IsPublic,
		CreatedAt:    template.CreatedAt,
		UpdatedAt:    template.UpdatedAt,
	}

	return response, nil
}

// GetTaskTemplate 获取任务模板
func (s *taskService) GetTaskTemplate(ctx context.Context, templateID uint, userID uint) (*dto.TaskTemplateResponse, error) {
	// 获取模板
	template, err := s.taskRepo.GetTaskTemplate(ctx, templateID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task template: %w", err)
	}

	// 解析任务数据
	var taskData any
	if err := json.Unmarshal([]byte(template.TaskData), &taskData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task data: %w", err)
	}

	// 构建响应
	response := &dto.TaskTemplateResponse{
		ID:           template.ID,
		UserID:       template.UserID,
		TemplateName: template.TemplateName,
		TaskData:     taskData,
		IsPublic:     template.IsPublic,
		CreatedAt:    template.CreatedAt,
		UpdatedAt:    template.UpdatedAt,
	}

	return response, nil
}

// ListTaskTemplates 获取任务模板列表
func (s *taskService) ListTaskTemplates(ctx context.Context, userID uint, isPublic *bool, page, pageSize int) (*dto.TaskTemplateListResponse, error) {
	// 设置默认值
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	// 获取模板列表
	templates, total, err := s.taskRepo.ListTaskTemplates(ctx, userID, isPublic, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to get task templates: %w", err)
	}

	// 构建响应
	responses := make([]dto.TaskTemplateResponse, len(templates))
	for i, template := range templates {
		var taskData any
		if err := json.Unmarshal([]byte(template.TaskData), &taskData); err != nil {
			return nil, fmt.Errorf("failed to unmarshal task data: %w", err)
		}

		responses[i] = dto.TaskTemplateResponse{
			ID:           template.ID,
			UserID:       template.UserID,
			TemplateName: template.TemplateName,
			TaskData:     taskData,
			IsPublic:     template.IsPublic,
			CreatedAt:    template.CreatedAt,
			UpdatedAt:    template.UpdatedAt,
		}
	}

	return &dto.TaskTemplateListResponse{
		List:     responses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// DeleteTaskTemplate 删除任务模板
func (s *taskService) DeleteTaskTemplate(ctx context.Context, templateID uint, userID uint) error {
	return s.taskRepo.DeleteTaskTemplate(ctx, templateID, userID)
}

// CopyTask 复制任务
func (s *taskService) CopyTask(ctx context.Context, req *dto.CopyTaskRequest, userID uint) (*dto.TaskResponse, error) {
	// 获取原任务
	originalTask, err := s.taskRepo.GetByID(ctx, req.TaskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get original task: %w", err)
	}

	// 创建新任务
	newTask := &model.Task{
		UserID:          userID,
		TaskType:        originalTask.TaskType,
		TeachType:       originalTask.TeachType,
		CourseType:      originalTask.CourseType,
		ScheduleType:    originalTask.ScheduleType,
		Title:           req.NewTitle,
		Description:     originalTask.Description,
		Subject:         originalTask.Subject,
		Grade:           originalTask.Grade,
		Level:           originalTask.Level,
		LocationType:    originalTask.LocationType,
		Location:        originalTask.Location,
		Schedule:        originalTask.Schedule,
		Price:           originalTask.Price,
		PaymentMethods:  originalTask.PaymentMethods,
		StudentCount:    originalTask.StudentCount,
		Requirements:    originalTask.Requirements,
		Objectives:      originalTask.Objectives,
		TeachingMethods: originalTask.TeachingMethods,
		Commitments:     originalTask.Commitments,
		Materials:       originalTask.Materials,
		Status:          req.NewStatus,
	}

	// 如果未指定状态，默认为active
	if newTask.Status == "" {
		newTask.Status = "active"
	}

	// 保存新任务
	if err := s.taskRepo.Create(ctx, newTask); err != nil {
		return nil, fmt.Errorf("failed to create copied task: %w", err)
	}

	// 构建响应
	return s.convertToTaskResponse(newTask), nil
}

// CreateTaskFromTemplate 从模板创建任务
func (s *taskService) CreateTaskFromTemplate(ctx context.Context, req *dto.CreateTaskFromTemplateRequest, userID uint) (*dto.TaskResponse, error) {
	// 获取模板
	template, err := s.taskRepo.GetTaskTemplate(ctx, req.TemplateID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task template: %w", err)
	}

	// 解析模板中的任务数据
	var templateTaskData map[string]interface{}
	if err := json.Unmarshal([]byte(template.TaskData), &templateTaskData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal template task data: %w", err)
	}

	// 合并用户提供的任务数据
	if req.TaskData != nil {
		if taskDataMap, ok := req.TaskData.(map[string]interface{}); ok {
			for key, value := range taskDataMap {
				templateTaskData[key] = value
			}
		}
	}

	// 将合并后的数据转换为CreateTaskRequest
	taskDataJSON, err := json.Marshal(templateTaskData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal task data: %w", err)
	}

	var createReq dto.CreateTaskRequest
	if err := json.Unmarshal(taskDataJSON, &createReq); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task data to CreateTaskRequest: %w", err)
	}

	// 创建任务
	return s.CreateTask(ctx, &createReq, userID)
}
