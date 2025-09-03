package service

import (
	"context"
	"errors"
	"time"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/model"
	"gorm.io/gorm"
)

type InterviewService struct {
	db *gorm.DB
}

func NewInterviewService(db *gorm.DB) *InterviewService {
	return &InterviewService{db: db}
}

// CreateInterview 创建面试安排
func (s *InterviewService) CreateInterview(ctx context.Context, userID uint, req dto.CreateInterviewRequest) (*dto.InterviewResponse, error) {
	// 验证任务和申请是否存在且匹配
	var application model.Application
	if err := s.db.WithContext(ctx).
		Where("id = ? AND task_id = ?", req.ApplicationID, req.TaskID).
		First(&application).Error; err != nil {
		return nil, errors.New("申请不存在或不匹配")
	}

	// 验证用户是否有权限创建面试
	var task model.Task
	if err := s.db.WithContext(ctx).First(&task, req.TaskID).Error; err != nil {
		return nil, errors.New("任务不存在")
	}

	// 检查是否已经存在面试安排
	var existingInterview model.Interview
	if err := s.db.WithContext(ctx).
		Where("application_id = ? AND status IN ?", req.ApplicationID, []dto.InterviewStatus{dto.InterviewStatusPending, dto.InterviewStatusConfirmed}).
		First(&existingInterview).Error; err == nil {
		return nil, errors.New("该申请已有待处理或已确认的面试安排")
	}

	interview := model.Interview{
		TaskID:        req.TaskID,
		ApplicationID: req.ApplicationID,
		InterviewerID: task.UserID,
		IntervieweeID: application.ApplicantID,
		ScheduledAt:   req.ScheduledAt,
		Duration:      req.Duration,
		Type:          string(req.Type),
		Status:        string(dto.InterviewStatusPending),
		Location:      req.Location,
		MeetingLink:   req.MeetingLink,
		Notes:         req.Notes,
	}

	if err := s.db.WithContext(ctx).Create(&interview).Error; err != nil {
		return nil, err
	}

	return s.GetInterviewDetail(ctx, userID, interview.ID)
}

// GetInterviewList 获取面试列表
func (s *InterviewService) GetInterviewList(ctx context.Context, userID uint, params dto.InterviewQueryParams) (*dto.InterviewListResponse, error) {
	var interviews []model.Interview
	query := s.db.WithContext(ctx).Model(&model.Interview{})

	// 根据角色筛选
	if params.Role == "interviewer" {
		query = query.Where("interviewer_id = ?", userID)
	} else if params.Role == "interviewee" {
		query = query.Where("interviewee_id = ?", userID)
	} else {
		query = query.Where("interviewer_id = ? OR interviewee_id = ?", userID, userID)
	}

	// 应用筛选条件
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.TaskID != nil {
		query = query.Where("task_id = ?", *params.TaskID)
	}
	if params.ApplicationID != nil {
		query = query.Where("application_id = ?", *params.ApplicationID)
	}
	if params.StartDate != nil {
		query = query.Where("scheduled_at >= ?", *params.StartDate)
	}
	if params.EndDate != nil {
		query = query.Where("scheduled_at <= ?", *params.EndDate)
	}

	// 计算总数
	var total int64
	query.Count(&total)

	// 分页查询
	offset := (params.Page - 1) * params.PageSize
	query = query.Preload("Task").
		Preload("Interviewee").
		Order("scheduled_at DESC").
		Limit(params.PageSize).
		Offset(offset)

	if err := query.Find(&interviews).Error; err != nil {
		return nil, err
	}

	// 转换为响应格式
	var responses []dto.InterviewResponse
	for _, interview := range interviews {
		responses = append(responses, s.convertToInterviewResponse(&interview))
	}

	return &dto.InterviewListResponse{
		List:     responses,
		Total:    int(total),
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// GetMyInterviewList 获取我的面试列表
func (s *InterviewService) GetMyInterviewList(ctx context.Context, userID uint, params dto.MyInterviewQueryParams) (*dto.InterviewListResponse, error) {
	var interviews []model.Interview
	query := s.db.WithContext(ctx).Model(&model.Interview{})

	// 获取与用户相关的面试（作为面试官或面试者）
	query = query.Where("interviewer_id = ? OR interviewee_id = ?", userID, userID)

	// 应用筛选条件
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.ApplicationID != nil {
		query = query.Where("application_id = ?", *params.ApplicationID)
	}
	if params.StartDate != nil {
		query = query.Where("scheduled_at >= ?", *params.StartDate)
	}
	if params.EndDate != nil {
		query = query.Where("scheduled_at <= ?", *params.EndDate)
	}

	// 关键词搜索（在任务标题、面试备注等字段中搜索）
	if params.Keyword != "" {
		query = query.Joins("JOIN tasks ON interviews.task_id = tasks.id").
			Where("tasks.title LIKE ? OR interviews.notes LIKE ?",
				"%"+params.Keyword+"%", "%"+params.Keyword+"%")
	}

	// 计算总数
	var total int64
	query.Count(&total)

	// 构建排序
	orderClause := "scheduled_at"
	switch params.Sort {
	case "interview_time":
		orderClause = "scheduled_at"
	case "created_at":
		orderClause = "created_at"
	case "duration":
		orderClause = "duration"
	default:
		orderClause = "scheduled_at"
	}

	if params.Order == "desc" {
		orderClause += " DESC"
	} else {
		orderClause += " ASC"
	}

	// 分页查询
	offset := (params.Page - 1) * params.PageSize
	query = query.Preload("Task").
		Order(orderClause).
		Limit(params.PageSize).
		Offset(offset)

	if err := query.Find(&interviews).Error; err != nil {
		return nil, err
	}

	// 转换为响应格式
	var responses []dto.InterviewResponse
	for _, interview := range interviews {
		responses = append(responses, s.convertToInterviewResponse(&interview))
	}

	return &dto.InterviewListResponse{
		List:     responses,
		Total:    int(total),
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// GetInterviewDetail 获取面试详情
func (s *InterviewService) GetInterviewDetail(ctx context.Context, userID uint, interviewID uint) (*dto.InterviewResponse, error) {
	var interview model.Interview

	err := s.db.WithContext(ctx).
		Preload("Task").
		First(&interview, interviewID).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("面试不存在")
		}
		return nil, err
	}

	// 验证用户是否有权限查看
	if interview.InterviewerID != userID && interview.IntervieweeID != userID {
		return nil, errors.New("无权限查看此面试")
	}

	response := s.convertToInterviewResponse(&interview)
	return &response, nil
}

// UpdateInterview 更新面试信息
func (s *InterviewService) UpdateInterview(ctx context.Context, userID uint, interviewID uint, req dto.UpdateInterviewRequest) (*dto.InterviewResponse, error) {
	var interview model.Interview
	if err := s.db.WithContext(ctx).First(&interview, interviewID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("面试不存在")
		}
		return nil, err
	}

	// 验证用户权限
	if interview.InterviewerID != userID {
		return nil, errors.New("无权限更新此面试")
	}

	// 检查状态是否允许更新
	if interview.Status == string(dto.InterviewStatusCompleted) || interview.Status == string(dto.InterviewStatusCancelled) {
		return nil, errors.New("已完成或已取消的面试不能更新")
	}

	// 更新字段
	if req.ScheduledAt != nil {
		interview.ScheduledAt = *req.ScheduledAt
	}
	if req.Duration != nil {
		interview.Duration = *req.Duration
	}
	if req.Type != nil {
		interview.Type = string(*req.Type)
	}
	if req.Location != nil {
		interview.Location = *req.Location
	}
	if req.MeetingLink != nil {
		interview.MeetingLink = *req.MeetingLink
	}
	if req.Notes != nil {
		interview.Notes = *req.Notes
	}

	if err := s.db.WithContext(ctx).Save(&interview).Error; err != nil {
		return nil, err
	}

	return s.GetInterviewDetail(ctx, userID, interviewID)
}

// UpdateInterviewStatus 更新面试状态
func (s *InterviewService) UpdateInterviewStatus(ctx context.Context, userID uint, interviewID uint, req dto.UpdateInterviewStatusRequest) error {
	var interview model.Interview
	if err := s.db.WithContext(ctx).First(&interview, interviewID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("面试不存在")
		}
		return err
	}

	// 验证用户权限
	if interview.InterviewerID != userID && interview.IntervieweeID != userID {
		return errors.New("无权限更新此面试状态")
	}

	// 状态转换验证
	currentStatus := dto.InterviewStatus(interview.Status)
	newStatus := req.Status

	if !isValidInterviewStatusTransition(currentStatus, newStatus) {
		return errors.New("无效的状态转换")
	}

	interview.Status = string(newStatus)
	if err := s.db.WithContext(ctx).Save(&interview).Error; err != nil {
		return err
	}

	return nil
}

// CancelInterview 取消面试
func (s *InterviewService) CancelInterview(ctx context.Context, userID uint, interviewID uint, req dto.CancelInterviewRequest) error {
	var interview model.Interview
	if err := s.db.WithContext(ctx).First(&interview, interviewID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("面试不存在")
		}
		return err
	}

	// 验证用户权限
	if interview.InterviewerID != userID && interview.IntervieweeID != userID {
		return errors.New("无权限取消此面试")
	}

	// 检查是否可以取消
	if interview.Status == string(dto.InterviewStatusCompleted) || interview.Status == string(dto.InterviewStatusCancelled) {
		return errors.New("已完成或已取消的面试不能再次取消")
	}

	interview.Status = string(dto.InterviewStatusCancelled)
	// 正确处理string和*string类型
	if req.Reason != "" {
		if interview.Notes == "" {
			interview.Notes = req.Reason
		} else {
			interview.Notes = interview.Notes + "\n" + req.Reason
		}
	}

	if err := s.db.WithContext(ctx).Save(&interview).Error; err != nil {
		return err
	}

	return nil
}

// GetInterviewResult 获取面试结果
func (s *InterviewService) GetInterviewResult(ctx context.Context, userID uint, interviewID uint) (*dto.InterviewResultResponse, error) {
	var interview model.Interview

	err := s.db.WithContext(ctx).
		Preload("Task").
		First(&interview, interviewID).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("面试不存在")
		}
		return nil, err
	}

	// 验证用户是否有权限查看
	if interview.InterviewerID != userID && interview.IntervieweeID != userID {
		return nil, errors.New("无权限查看此面试结果")
	}

	// 检查面试是否已完成
	if interview.Status != string(dto.InterviewStatusCompleted) {
		return nil, errors.New("面试尚未完成，无法查看结果")
	}

	// 转换为响应格式
	response := dto.InterviewResultResponse{
		ID:            interview.ID,
		TaskID:        interview.TaskID,
		ApplicationID: interview.ApplicationID,
		InterviewerID: interview.InterviewerID,
		IntervieweeID: interview.IntervieweeID,
		Status:        dto.InterviewStatus(interview.Status),
		Result:        dto.InterviewResult(interview.Result),
		CompletedAt:   interview.CompletedAt,
		Rating:        interview.Rating,
		Feedback:      interview.Feedback,
		Notes:         interview.Notes,
		Task: &dto.TaskResponse{
			ID:    interview.Task.ID,
			Title: interview.Task.Title,
			// 其他任务字段...
		},
		Application: &dto.ApplicationResponse{
			ID:     interview.Application.ID,
			Status: interview.Application.Status,
			// 其他申请字段...
		},
	}

	return &response, nil
}

// ContinueInterview 加入/继续面试
func (s *InterviewService) ContinueInterview(ctx context.Context, userID uint, interviewID uint, req dto.ContinueInterviewRequest) error {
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

	// 验证申请ID是否匹配
	if interview.ApplicationID != req.ApplicationID {
		return errors.New("申请ID不匹配")
	}

	// 检查面试状态是否允许继续
	if interview.Status == string(dto.InterviewStatusCompleted) || interview.Status == string(dto.InterviewStatusCancelled) {
		return errors.New("已完成或已取消的面试不能继续")
	}

	// 更新面试状态为已确认（如果之前是待确认）
	if interview.Status == string(dto.InterviewStatusPending) {
		interview.Status = string(dto.InterviewStatusConfirmed)
	}

	// 更新备注信息
	if req.Notes != "" {
		if interview.Notes == "" {
			interview.Notes = req.Notes
		} else {
			interview.Notes = interview.Notes + "\n" + req.Notes
		}
	}

	// 保存更新
	if err := s.db.WithContext(ctx).Save(&interview).Error; err != nil {
		return err
	}

	return nil
}

// UpdateInterviewSchedule 更新面试时间
func (s *InterviewService) UpdateInterviewSchedule(ctx context.Context, userID uint, interviewID uint, req dto.UpdateInterviewScheduleRequest) (*dto.InterviewResponse, error) {
	var interview model.Interview
	if err := s.db.WithContext(ctx).First(&interview, interviewID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("面试不存在")
		}
		return nil, err
	}

	// 验证用户权限
	if interview.InterviewerID != userID && interview.IntervieweeID != userID {
		return nil, errors.New("无权限更新此面试")
	}

	// 检查面试状态是否允许更新时间
	if interview.Status == string(dto.InterviewStatusCompleted) || interview.Status == string(dto.InterviewStatusCancelled) {
		return nil, errors.New("已完成或已取消的面试不能更新时间")
	}

	// 检查新时间是否与现有面试冲突
	var conflictingInterview model.Interview
	if err := s.db.WithContext(ctx).
		Where("id != ? AND application_id = ? AND status IN ? AND scheduled_at BETWEEN ? AND ?",
			interviewID, interview.ApplicationID,
			[]string{string(dto.InterviewStatusPending), string(dto.InterviewStatusConfirmed)},
			req.ScheduledAt.Add(-time.Duration(interview.Duration)*time.Minute),
			req.ScheduledAt.Add(time.Duration(interview.Duration)*time.Minute)).
		First(&conflictingInterview).Error; err == nil {
		return nil, errors.New("新时间与现有面试时间冲突")
	}

	// 更新面试时间
	interview.ScheduledAt = req.ScheduledAt

	// 更新备注信息
	if req.Reason != "" {
		if interview.Notes == "" {
			interview.Notes = req.Reason
		} else {
			interview.Notes = interview.Notes + "\n" + req.Reason
		}
	}

	// 如果面试状态是已确认，更新为待确认（因为时间变更需要重新确认）
	if interview.Status == string(dto.InterviewStatusConfirmed) {
		interview.Status = string(dto.InterviewStatusPending)
	}

	// 保存更新
	if err := s.db.WithContext(ctx).Save(&interview).Error; err != nil {
		return nil, err
	}

	// 返回更新后的面试信息
	updatedInterview, err := s.GetInterviewDetail(ctx, userID, interview.ID)
	if err != nil {
		return nil, err
	}
	return updatedInterview, nil
}

// ConfirmInterview 确认面试
func (s *InterviewService) ConfirmInterview(ctx context.Context, userID uint, interviewID uint) error {
	var interview model.Interview
	if err := s.db.WithContext(ctx).First(&interview, interviewID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("面试不存在")
		}
		return err
	}

	// 验证用户权限
	if interview.InterviewerID != userID && interview.IntervieweeID != userID {
		return errors.New("无权限确认此面试")
	}

	// 检查面试状态是否允许确认
	if interview.Status != string(dto.InterviewStatusPending) {
		return errors.New("只有待确认的面试才能确认")
	}

	// 检查面试时间是否已过
	if interview.ScheduledAt.Before(time.Now()) {
		return errors.New("面试时间已过，无法确认")
	}

	// 更新面试状态为已确认
	interview.Status = string(dto.InterviewStatusConfirmed)

	// 保存更新
	if err := s.db.WithContext(ctx).Save(&interview).Error; err != nil {
		return err
	}

	return nil
}

// CompleteInterview 完成面试
func (s *InterviewService) CompleteInterview(ctx context.Context, userID uint, interviewID uint, req dto.CompleteInterviewRequest) (*dto.InterviewResponse, error) {
	var interview model.Interview
	if err := s.db.WithContext(ctx).First(&interview, interviewID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("面试不存在")
		}
		return nil, err
	}

	// 验证用户权限
	if interview.InterviewerID != userID && interview.IntervieweeID != userID {
		return nil, errors.New("无权限完成此面试")
	}

	// 检查面试状态是否允许完成
	if interview.Status == string(dto.InterviewStatusCompleted) || interview.Status == string(dto.InterviewStatusCancelled) {
		return nil, errors.New("面试已完成或已取消，无法再次完成")
	}

	// 检查面试是否已经开始（可选，根据业务需求决定）
	// 这里我们假设只有已确认的面试才能完成
	if interview.Status != string(dto.InterviewStatusConfirmed) {
		return nil, errors.New("只有已确认的面试才能完成")
	}

	// 更新面试状态为已完成
	interview.Status = string(dto.InterviewStatusCompleted)

	// 更新面试结果
	interview.Result = string(req.Result)

	// 更新评分
	if req.Rating > 0 {
		interview.Rating = req.Rating
	}

	// 更新备注信息
	if req.Notes != "" {
		if interview.Notes == "" {
			interview.Notes = req.Notes
		} else {
			interview.Notes = interview.Notes + "\n" + req.Notes
		}
	}
	interview.CompletedAt = time.Now()
	// 保存更新
	if err := s.db.WithContext(ctx).Save(&interview).Error; err != nil {
		return nil, err
	}

	// 返回更新后的面试信息
	updatedInterview, err := s.GetInterviewDetail(ctx, userID, interview.ID)
	if err != nil {
		return nil, err
	}
	return updatedInterview, nil
}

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

// convertToInterviewResponse 转换为响应格式
func (s *InterviewService) convertToInterviewResponse(interview *model.Interview) dto.InterviewResponse {
	return dto.InterviewResponse{
		ID:            interview.ID,
		TaskID:        interview.TaskID,
		ApplicationID: interview.ApplicationID,
		InterviewerID: interview.InterviewerID,
		IntervieweeID: interview.IntervieweeID,
		ScheduledAt:   interview.ScheduledAt,
		Duration:      interview.Duration,
		Type:          dto.InterviewType(interview.Type),
		Status:        dto.InterviewStatus(interview.Status),
		Location:      interview.Location,
		MeetingLink:   interview.MeetingLink,
		Notes:         interview.Notes,
		CreatedAt:     interview.CreatedAt,
		UpdatedAt:     interview.UpdatedAt,
		Task: &dto.TaskResponse{
			ID:    interview.Task.ID,
			Title: interview.Task.Title,
			// 其他任务字段...
		},
		Application: &dto.ApplicationResponse{
			ID:     interview.Application.ID,
			Status: interview.Application.Status,
			// 其他申请字段...
		},
	}
}

// isValidInterviewStatusTransition 验证面试状态转换是否有效
func isValidInterviewStatusTransition(current, new dto.InterviewStatus) bool {
	validTransitions := map[dto.InterviewStatus][]dto.InterviewStatus{
		dto.InterviewStatusPending:   {dto.InterviewStatusConfirmed, dto.InterviewStatusCancelled},
		dto.InterviewStatusConfirmed: {dto.InterviewStatusCompleted, dto.InterviewStatusCancelled},
		dto.InterviewStatusCompleted: {},
		dto.InterviewStatusCancelled: {},
		dto.InterviewStatusNoShow:    {},
	}

	allowed, exists := validTransitions[current]
	if !exists {
		return false
	}

	for _, status := range allowed {
		if status == new {
			return true
		}
	}
	return false
}

// concatNotes 拼接备注信息
func concatNotes(existing *string, newNote string) *string {
	if existing == nil || *existing == "" {
		return &newNote
	}

	combined := *existing + "\n" + newNote
	return &combined
}
