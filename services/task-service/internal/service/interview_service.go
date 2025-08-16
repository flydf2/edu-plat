package service

import (
	"context"
	"errors"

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
		Preload("Application").
		Preload("Interviewer").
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
		Items:    responses,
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
		Preload("Application").
		Preload("Interviewer").
		Preload("Interviewee").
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
		Interviewer: dto.UserResponse{
			ID:       interview.Interviewer.ID,
			Username: interview.Interviewer.Username,
			Email:    interview.Interviewer.Email,
			Phone:    interview.Interviewer.Phone,
			Avatar:   interview.Interviewer.Avatar,
			Role:     interview.Interviewer.Role,
		},
		Interviewee: dto.UserResponse{
			ID:       interview.Interviewee.ID,
			Username: interview.Interviewee.Username,
			Email:    interview.Interviewee.Email,
			Phone:    interview.Interviewee.Phone,
			Avatar:   interview.Interviewee.Avatar,
			Role:     interview.Interviewee.Role,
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
