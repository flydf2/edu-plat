package repository

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/reminder-service/internal/model"
	"gorm.io/gorm"
)

// ReminderRepository 日程数据仓库接口
type ReminderRepository interface {
	Create(ctx context.Context, reminder *model.Reminder) error
	Update(ctx context.Context, reminder *model.Reminder) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*model.Reminder, error)
	List(ctx context.Context, query ReminderQuery) ([]model.Reminder, int64, error)
	GetByDateRange(ctx context.Context, startTime, endTime time.Time, userID int64) ([]model.Reminder, error)
	
	// 参与者相关
	AddParticipant(ctx context.Context, participant *model.ReminderParticipant) error
	UpdateParticipant(ctx context.Context, participant *model.ReminderParticipant) error
	RemoveParticipant(ctx context.Context, reminderID, userID int64) error
	GetParticipants(ctx context.Context, reminderID int64) ([]model.ReminderParticipant, error)
	
	// 附件相关
	AddAttachment(ctx context.Context, attachment *model.ReminderAttachment) error
	RemoveAttachment(ctx context.Context, id int64) error
	GetAttachments(ctx context.Context, reminderID int64) ([]model.ReminderAttachment, error)
	
	// 例外处理
	AddException(ctx context.Context, exception *model.ReminderException) error
	GetExceptions(ctx context.Context, reminderID int64) ([]model.ReminderException, error)
}

// reminderRepository 日程数据仓库实现
type reminderRepository struct {
	db *gorm.DB
}

// ReminderQuery 查询参数
type ReminderQuery struct {
	StartTime   time.Time
	EndTime     time.Time
	Status      string
	Priority    string
	CreatedBy   int64
	Participant int64
	Page        int
	PageSize    int
}

// NewReminderRepository 创建新的日程仓库实例
func NewReminderRepository(db *gorm.DB) ReminderRepository {
	return &reminderRepository{db: db}
}

// Create 创建日程
func (r *reminderRepository) Create(ctx context.Context, reminder *model.Reminder) error {
	return r.db.WithContext(ctx).Create(reminder).Error
}

// Update 更新日程
func (r *reminderRepository) Update(ctx context.Context, reminder *model.Reminder) error {
	return r.db.WithContext(ctx).Save(reminder).Error
}

// Delete 删除日程（软删除）
func (r *reminderRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.Reminder{}, id).Error
}

// GetByID 根据ID获取日程详情
func (r *reminderRepository) GetByID(ctx context.Context, id int64) (*model.Reminder, error) {
	var reminder model.Reminder
	err := r.db.WithContext(ctx).
		Preload("Participants").
		Preload("Attachments").
		Preload("Exceptions").
		First(&reminder, id).Error
	
	if err != nil {
		return nil, err
	}
	return &reminder, nil
}

// List 获取日程列表
func (r *reminderRepository) List(ctx context.Context, query ReminderQuery) ([]model.Reminder, int64, error) {
	var reminders []model.Reminder
	var total int64

	db := r.db.WithContext(ctx).Model(&model.Reminder{})

	// 构建查询条件
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.Priority != "" {
		db = db.Where("priority = ?", query.Priority)
	}
	if query.CreatedBy > 0 {
		db = db.Where("created_by = ?", query.CreatedBy)
	}

	// 时间范围查询
	if !query.StartTime.IsZero() && !query.EndTime.IsZero() {
		db = db.Where("start_time >= ? AND end_time <= ?", query.StartTime, query.EndTime)
	}

	// 参与者查询
	if query.Participant > 0 {
		db = db.Joins("JOIN reminder_participants rp ON reminders.id = rp.reminder_id").
			Where("rp.user_id = ?", query.Participant)
	}

	// 计算总数
	db.Count(&total)

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	err := db.Preload("Participants").
		Preload("Attachments").
		Order("start_time ASC").
		Limit(query.PageSize).
		Offset(offset).
		Find(&reminders).Error

	return reminders, total, err
}

// GetByDateRange 根据日期范围获取日程
func (r *reminderRepository) GetByDateRange(ctx context.Context, startTime, endTime time.Time, userID int64) ([]model.Reminder, error) {
	var reminders []model.Reminder
	
	err := r.db.WithContext(ctx).
		Where("(created_by = ? OR id IN (SELECT reminder_id FROM reminder_participants WHERE user_id = ?)) AND start_time >= ? AND end_time <= ?", 
			userID, userID, startTime, endTime).
		Preload("Participants").
		Preload("Attachments").
		Order("start_time ASC").
		Find(&reminders).Error

	return reminders, err
}

// AddParticipant 添加参与者
func (r *reminderRepository) AddParticipant(ctx context.Context, participant *model.ReminderParticipant) error {
	return r.db.WithContext(ctx).Create(participant).Error
}

// UpdateParticipant 更新参与者状态
func (r *reminderRepository) UpdateParticipant(ctx context.Context, participant *model.ReminderParticipant) error {
	return r.db.WithContext(ctx).Model(&model.ReminderParticipant{}).
		Where("reminder_id = ? AND user_id = ?", participant.ReminderID, participant.UserID).
		Updates(map[string]interface{}{
			"status":        participant.Status,
			"role":          participant.Role,
			"response_note": participant.ResponseNote,
		}).Error
}

// RemoveParticipant 移除参与者
func (r *reminderRepository) RemoveParticipant(ctx context.Context, reminderID, userID int64) error {
	return r.db.WithContext(ctx).
		Where("reminder_id = ? AND user_id = ?", reminderID, userID).
		Delete(&model.ReminderParticipant{}).Error
}

// GetParticipants 获取日程参与者
func (r *reminderRepository) GetParticipants(ctx context.Context, reminderID int64) ([]model.ReminderParticipant, error) {
	var participants []model.ReminderParticipant
	err := r.db.WithContext(ctx).
		Where("reminder_id = ?", reminderID).
		Find(&participants).Error
	return participants, err
}

// AddAttachment 添加附件
func (r *reminderRepository) AddAttachment(ctx context.Context, attachment *model.ReminderAttachment) error {
	return r.db.WithContext(ctx).Create(attachment).Error
}

// RemoveAttachment 移除附件
func (r *reminderRepository) RemoveAttachment(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.ReminderAttachment{}, id).Error
}

// GetAttachments 获取日程附件
func (r *reminderRepository) GetAttachments(ctx context.Context, reminderID int64) ([]model.ReminderAttachment, error) {
	var attachments []model.ReminderAttachment
	err := r.db.WithContext(ctx).
		Where("reminder_id = ?", reminderID).
		Find(&attachments).Error
	return attachments, err
}

// AddException 添加例外
func (r *reminderRepository) AddException(ctx context.Context, exception *model.ReminderException) error {
	return r.db.WithContext(ctx).Create(exception).Error
}

// GetExceptions 获取日程例外
func (r *reminderRepository) GetExceptions(ctx context.Context, reminderID int64) ([]model.ReminderException, error) {
	var exceptions []model.ReminderException
	err := r.db.WithContext(ctx).
		Where("reminder_id = ?", reminderID).
		Find(&exceptions).Error
	return exceptions, err
}