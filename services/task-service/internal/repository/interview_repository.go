package repository

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/model"

	"gorm.io/gorm"
)

// InterviewRepository 面试数据访问接口
type InterviewRepository interface {
	Create(ctx context.Context, interview *model.Interview) error
	GetByID(ctx context.Context, id uint) (*model.Interview, error)
	GetList(ctx context.Context, userID uint, role string, status string, taskID *uint, applicationID *uint, page, pageSize int) ([]model.Interview, int64, error)
	Update(ctx context.Context, interview *model.Interview) error
	UpdateStatus(ctx context.Context, id uint, status string) error
	Delete(ctx context.Context, id uint) error
	GetByApplicationID(ctx context.Context, applicationID uint) ([]model.Interview, error)
	GetPendingInterviews(ctx context.Context, userID uint, role string) ([]model.Interview, error)
}

// interviewRepository 面试数据访问实现
type interviewRepository struct {
	db *gorm.DB
}

// NewInterviewRepository 创建面试数据访问实例
func NewInterviewRepository(db *gorm.DB) InterviewRepository {
	return &interviewRepository{db: db}
}

// Create 创建面试记录
func (r *interviewRepository) Create(ctx context.Context, interview *model.Interview) error {
	return r.db.WithContext(ctx).Create(interview).Error
}

// GetByID 根据ID获取面试详情
func (r *interviewRepository) GetByID(ctx context.Context, id uint) (*model.Interview, error) {
	var interview model.Interview
	err := r.db.WithContext(ctx).
		Preload("Task").
		Preload("Application").
		Preload("Interviewer").
		Preload("Interviewee").
		First(&interview, id).Error

	if err != nil {
		return nil, err
	}
	return &interview, nil
}

// GetList 获取面试列表
func (r *interviewRepository) GetList(ctx context.Context, userID uint, role string, status string, taskID *uint, applicationID *uint, page, pageSize int) ([]model.Interview, int64, error) {
	var interviews []model.Interview
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Interview{})

	// 根据角色筛选
	if role == "interviewer" {
		query = query.Where("interviewer_id = ?", userID)
	} else if role == "interviewee" {
		query = query.Where("interviewee_id = ?", userID)
	} else {
		query = query.Where("interviewer_id = ? OR interviewee_id = ?", userID, userID)
	}

	// 应用筛选条件
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if taskID != nil {
		query = query.Where("task_id = ?", *taskID)
	}
	if applicationID != nil {
		query = query.Where("application_id = ?", *applicationID)
	}

	// 计算总数
	query.Count(&total)

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.
		Preload("Task").
		Preload("Application").
		Preload("Interviewer").
		Preload("Interviewee").
		Order("scheduled_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&interviews).Error

	return interviews, total, err
}

// Update 更新面试信息
func (r *interviewRepository) Update(ctx context.Context, interview *model.Interview) error {
	return r.db.WithContext(ctx).Save(interview).Error
}

// UpdateStatus 更新面试状态
func (r *interviewRepository) UpdateStatus(ctx context.Context, id uint, status string) error {
	return r.db.WithContext(ctx).Model(&model.Interview{}).Where("id = ?", id).Update("status", status).Error
}

// Delete 删除面试记录
func (r *interviewRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Interview{}, id).Error
}

// GetByApplicationID 根据申请ID获取面试记录
func (r *interviewRepository) GetByApplicationID(ctx context.Context, applicationID uint) ([]model.Interview, error) {
	var interviews []model.Interview
	err := r.db.WithContext(ctx).
		Where("application_id = ?", applicationID).
		Order("created_at DESC").
		Find(&interviews).Error
	return interviews, err
}

// GetPendingInterviews 获取待处理的面试
func (r *interviewRepository) GetPendingInterviews(ctx context.Context, userID uint, role string) ([]model.Interview, error) {
	var interviews []model.Interview
	query := r.db.WithContext(ctx).Model(&model.Interview{})

	if role == "interviewer" {
		query = query.Where("interviewer_id = ?", userID)
	} else {
		query = query.Where("interviewee_id = ?", userID)
	}

	err := query.Where("status IN ?", []string{"pending", "confirmed"}).
		Where("scheduled_at > ?", time.Now()).
		Order("scheduled_at ASC").
		Find(&interviews).Error
	
	return interviews, err
}
