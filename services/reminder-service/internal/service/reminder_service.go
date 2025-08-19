package service

import (
	"context"
	"errors"
	"time"

	"github.com/edt-platform/service-edt-plat/services/reminder-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/reminder-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/reminder-service/internal/repository"
)

// ReminderService 日程服务接口
type ReminderService interface {
	CreateReminder(ctx context.Context, req *dto.CreateReminderRequest, userID int64) (*dto.ReminderResponse, error)
	UpdateReminder(ctx context.Context, id int64, req *dto.UpdateReminderRequest) (*dto.ReminderResponse, error)
	DeleteReminder(ctx context.Context, id int64) error
	GetReminder(ctx context.Context, id int64) (*dto.ReminderResponse, error)
	ListReminders(ctx context.Context, query dto.ReminderQuery) (*dto.ReminderListResponse, error)
	GetRemindersByDateRange(ctx context.Context, startTime, endTime time.Time, userID int64) ([]dto.ReminderResponse, error)
	
	// 参与者相关
	AddParticipant(ctx context.Context, reminderID int64, req *dto.AddParticipantRequest) error
	UpdateParticipantStatus(ctx context.Context, reminderID, userID int64, req *dto.UpdateParticipantRequest) error
	RemoveParticipant(ctx context.Context, reminderID, userID int64) error
	
	// 附件相关
	AddAttachment(ctx context.Context, reminderID int64, req *dto.AttachmentRequest, userID int64) error
	RemoveAttachment(ctx context.Context, attachmentID int64) error
	
	// 重复日程处理
	GenerateRecurringInstances(ctx context.Context, reminderID int64, startDate, endDate time.Time) ([]dto.ReminderResponse, error)
}

// reminderService 日程服务实现
type reminderService struct {
	repo repository.ReminderRepository
}

// NewReminderService 创建新的日程服务实例
func NewReminderService(repo repository.ReminderRepository) ReminderService {
	return &reminderService{repo: repo}
}

// CreateReminder 创建日程
func (s *reminderService) CreateReminder(ctx context.Context, req *dto.CreateReminderRequest, userID int64) (*dto.ReminderResponse, error) {
	// 验证时间
	if req.EndTime.Before(req.StartTime) {
		return nil, errors.New("结束时间不能早于开始时间")
	}

	reminder := &model.Reminder{
		Title:          req.Title,
		Description:    req.Description,
		StartTime:      req.StartTime,
		EndTime:        req.EndTime,
		AllDay:         req.AllDay,
		RepeatType:     req.RepeatType,
		RepeatInterval: req.RepeatInterval,
		RepeatEndDate:  req.RepeatEndDate,
		ReminderTime:   req.ReminderTime,
		ReminderType:   req.ReminderType,
		CreatedBy:      userID,
		Location:       req.Location,
		Color:          req.Color,
		Priority:       req.Priority,
	}

	// 创建日程
	if err := s.repo.Create(ctx, reminder); err != nil {
		return nil, err
	}

	// 添加参与者
	for _, participantID := range req.ParticipantIDs {
		participant := &model.ReminderParticipant{
			ReminderID: reminder.ID,
			UserID:     participantID,
			Role:       "attendee",
			Status:     "pending",
		}
		if err := s.repo.AddParticipant(ctx, participant); err != nil {
			return nil, err
		}
	}

	// 添加附件
	for _, attachment := range req.Attachments {
		att := &model.ReminderAttachment{
			ReminderID: reminder.ID,
			FileName:   attachment.FileName,
			FileURL:    attachment.FileURL,
			FileSize:   attachment.FileSize,
			FileType:   attachment.FileType,
			UploadedBy: userID,
		}
		if err := s.repo.AddAttachment(ctx, att); err != nil {
			return nil, err
		}
	}

	return s.GetReminder(ctx, reminder.ID)
}

// UpdateReminder 更新日程
func (s *reminderService) UpdateReminder(ctx context.Context, id int64, req *dto.UpdateReminderRequest) (*dto.ReminderResponse, error) {
	reminder, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Title != nil {
		reminder.Title = *req.Title
	}
	if req.Description != nil {
		reminder.Description = *req.Description
	}
	if req.StartTime != nil {
		reminder.StartTime = *req.StartTime
	}
	if req.EndTime != nil {
		reminder.EndTime = *req.EndTime
	}
	if req.AllDay != nil {
		reminder.AllDay = *req.AllDay
	}
	if req.RepeatType != nil {
		reminder.RepeatType = *req.RepeatType
	}
	if req.RepeatInterval != nil {
		reminder.RepeatInterval = *req.RepeatInterval
	}
	if req.RepeatEndDate != nil {
		reminder.RepeatEndDate = req.RepeatEndDate
	}
	if req.ReminderTime != nil {
		reminder.ReminderTime = req.ReminderTime
	}
	if req.ReminderType != nil {
		reminder.ReminderType = *req.ReminderType
	}
	if req.Location != nil {
		reminder.Location = *req.Location
	}
	if req.Color != nil {
		reminder.Color = *req.Color
	}
	if req.Priority != nil {
		reminder.Priority = *req.Priority
	}
	if req.Status != nil {
		reminder.Status = *req.Status
	}

	// 验证时间
	if reminder.EndTime.Before(reminder.StartTime) {
		return nil, errors.New("结束时间不能早于开始时间")
	}

	if err := s.repo.Update(ctx, reminder); err != nil {
		return nil, err
	}

	return s.GetReminder(ctx, id)
}

// DeleteReminder 删除日程
func (s *reminderService) DeleteReminder(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// GetReminder 获取日程详情
func (s *reminderService) GetReminder(ctx context.Context, id int64) (*dto.ReminderResponse, error) {
	reminder, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.convertToResponse(reminder), nil
}

// ListReminders 获取日程列表
func (s *reminderService) ListReminders(ctx context.Context, query dto.ReminderQuery) (*dto.ReminderListResponse, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	reminders, total, err := s.repo.List(ctx, repository.ReminderQuery{
		StartTime:   query.StartTime,
		EndTime:     query.EndTime,
		Status:      query.Status,
		Priority:    query.Priority,
		CreatedBy:   query.CreatedBy,
		Participant: query.Participant,
		Page:        query.Page,
		PageSize:    query.PageSize,
	})
	if err != nil {
		return nil, err
	}

	var responses []dto.ReminderResponse
	for _, reminder := range reminders {
		responses = append(responses, *s.convertToResponse(&reminder))
	}

	return &dto.ReminderListResponse{
		Total: total,
		List:  responses,
	}, nil
}

// GetRemindersByDateRange 根据日期范围获取日程
func (s *reminderService) GetRemindersByDateRange(ctx context.Context, startTime, endTime time.Time, userID int64) ([]dto.ReminderResponse, error) {
	reminders, err := s.repo.GetByDateRange(ctx, startTime, endTime, userID)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ReminderResponse, len(reminders))
	for i, reminder := range reminders {
		responses[i] = *s.convertToResponse(&reminder)
	}

	return responses, nil
}

// AddParticipant 添加参与者
func (s *reminderService) AddParticipant(ctx context.Context, reminderID int64, req *dto.AddParticipantRequest) error {
	participant := &model.ReminderParticipant{
		ReminderID: reminderID,
		UserID:     req.UserID,
		Role:       req.Role,
		Status:     "pending",
	}
	return s.repo.AddParticipant(ctx, participant)
}

// UpdateParticipantStatus 更新参与者状态
func (s *reminderService) UpdateParticipantStatus(ctx context.Context, reminderID, userID int64, req *dto.UpdateParticipantRequest) error {
	participant := &model.ReminderParticipant{
		ReminderID:   reminderID,
		UserID:       userID,
		Status:       req.Status,
		ResponseNote: req.ResponseNote,
	}
	return s.repo.UpdateParticipant(ctx, participant)
}

// RemoveParticipant 移除参与者
func (s *reminderService) RemoveParticipant(ctx context.Context, reminderID, userID int64) error {
	return s.repo.RemoveParticipant(ctx, reminderID, userID)
}

// AddAttachment 添加附件
func (s *reminderService) AddAttachment(ctx context.Context, reminderID int64, req *dto.AttachmentRequest, userID int64) error {
	attachment := &model.ReminderAttachment{
		ReminderID: reminderID,
		FileName:   req.FileName,
		FileURL:    req.FileURL,
		FileSize:   req.FileSize,
		FileType:   req.FileType,
		UploadedBy: userID,
	}
	return s.repo.AddAttachment(ctx, attachment)
}

// RemoveAttachment 移除附件
func (s *reminderService) RemoveAttachment(ctx context.Context, attachmentID int64) error {
	return s.repo.RemoveAttachment(ctx, attachmentID)
}

// GenerateRecurringInstances 生成重复日程实例
func (s *reminderService) GenerateRecurringInstances(ctx context.Context, reminderID int64, startDate, endDate time.Time) ([]dto.ReminderResponse, error) {
	reminder, err := s.repo.GetByID(ctx, reminderID)
	if err != nil {
		return nil, err
	}

	if reminder.RepeatType == "none" {
		return []dto.ReminderResponse{*s.convertToResponse(reminder)}, nil
	}

	// 获取例外信息
	exceptions, err := s.repo.GetExceptions(ctx, reminderID)
	if err != nil {
		return nil, err
	}

	exceptionMap := make(map[string]bool)
	for _, ex := range exceptions {
		exceptionMap[ex.ExceptionDate.Format("2006-01-02")] = ex.IsCancelled
	}

	var instances []dto.ReminderResponse
	current := reminder.StartTime

	for current.Before(endDate) {
		// 检查是否在日期范围内
		if current.After(startDate) {
			// 检查是否是例外日期
			dateStr := current.Format("2006-01-02")
			if cancelled, exists := exceptionMap[dateStr]; !exists || !cancelled {
				instance := *s.convertToResponse(reminder)
				// 调整时间
				instance.StartTime = current
				instance.EndTime = current.Add(reminder.EndTime.Sub(reminder.StartTime))
				instances = append(instances, instance)
			}
		}

		// 计算下一个日期
		switch reminder.RepeatType {
		case "daily":
			current = current.AddDate(0, 0, reminder.RepeatInterval)
		case "weekly":
			current = current.AddDate(0, 0, 7*reminder.RepeatInterval)
		case "monthly":
			current = current.AddDate(0, reminder.RepeatInterval, 0)
		case "yearly":
			current = current.AddDate(reminder.RepeatInterval, 0, 0)
		}

		// 检查是否超出重复结束日期
		if reminder.RepeatEndDate != nil && current.After(*reminder.RepeatEndDate) {
			break
		}
	}

	return instances, nil
}

// convertToResponse 将模型转换为响应DTO
func (s *reminderService) convertToResponse(reminder *model.Reminder) *dto.ReminderResponse {
	participants := make([]dto.ParticipantResponse, len(reminder.Participants))
	for i, p := range reminder.Participants {
		participants[i] = dto.ParticipantResponse{
			ID:           p.ID,
			UserID:       p.UserID,
			Role:         p.Role,
			Status:       p.Status,
			ResponseNote: p.ResponseNote,
			CreatedAt:    p.CreatedAt,
			UpdatedAt:    p.UpdatedAt,
		}
	}

	attachments := make([]dto.AttachmentResponse, len(reminder.Attachments))
	for i, a := range reminder.Attachments {
		attachments[i] = dto.AttachmentResponse{
			ID:         a.ID,
			FileName:   a.FileName,
			FileURL:    a.FileURL,
			FileSize:   a.FileSize,
			FileType:   a.FileType,
			UploadedBy: a.UploadedBy,
			CreatedAt:  a.CreatedAt,
		}
	}

	return &dto.ReminderResponse{
		ID:             reminder.ID,
		Title:          reminder.Title,
		Description:    reminder.Description,
		StartTime:      reminder.StartTime,
		EndTime:        reminder.EndTime,
		AllDay:         reminder.AllDay,
		RepeatType:     reminder.RepeatType,
		RepeatInterval: reminder.RepeatInterval,
		RepeatEndDate:  reminder.RepeatEndDate,
		ReminderTime:   reminder.ReminderTime,
		ReminderType:   reminder.ReminderType,
		Status:         reminder.Status,
		CreatedBy:      reminder.CreatedBy,
		Location:       reminder.Location,
		Color:          reminder.Color,
		Priority:       reminder.Priority,
		CreatedAt:      reminder.CreatedAt,
		UpdatedAt:      reminder.UpdatedAt,
		Participants:   participants,
		Attachments:    attachments,
	}
}