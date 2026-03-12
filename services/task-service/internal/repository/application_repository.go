package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/model"
	"gorm.io/gorm"
)

// ApplicationRepository 申请仓储接口
type ApplicationRepository interface {
	Create(ctx context.Context, application *model.Application) error
	GetByID(ctx context.Context, id uint) (*model.Application, error)
	GetMyApplications(ctx context.Context, userID uint, query *dto.ApplicationQuery) ([]model.Application, int64, error)
	GetTaskApplications(ctx context.Context, taskID uint, query *dto.ApplicationQuery) ([]model.Application, int64, error)
	GetReceivedApplications(ctx context.Context, userID uint, query *dto.ApplicationQuery) ([]model.Application, int64, error)
	Update(ctx context.Context, application *model.Application) error
	UpdateStatus(ctx context.Context, id uint, status string) error
	GetByTaskAndApplicant(ctx context.Context, taskID, applicantID uint) (*model.Application, error)
	HasExistingApplication(ctx context.Context, taskID, applicantID uint) (bool, error)
	IncrementContactCount(ctx context.Context, id uint) error
	BatchUpdateStatus(ctx context.Context, applicationIDs []uint, status string) error
}

// applicationRepository 申请仓储实现
type applicationRepository struct {
	db *gorm.DB
}

// NewApplicationRepository 创建申请仓储
func NewApplicationRepository(db *gorm.DB) ApplicationRepository {
	return &applicationRepository{db: db}
}

// Create 创建申请
func (r *applicationRepository) Create(ctx context.Context, application *model.Application) error {
	return r.db.WithContext(ctx).Create(application).Error
}

// GetByID 根据ID获取申请
func (r *applicationRepository) GetByID(ctx context.Context, id uint) (*model.Application, error) {
	var application model.Application
	err := r.db.WithContext(ctx).
		Preload("Task").
		First(&application, id).Error
	if err != nil {
		return nil, err
	}
	return &application, nil
}

// GetMyApplications 获取我的申请列表
func (r *applicationRepository) GetMyApplications(ctx context.Context, userID uint, query *dto.ApplicationQuery) ([]model.Application, int64, error) {
	var applications []model.Application
	var total int64

	db := r.db.WithContext(ctx).Model(&model.Application{}).Where("applicant_id = ?", userID)

	// 应用查询条件
	r.applyFilters(db, query)

	// 计算总数
	db.Count(&total)

	// 应用分页和排序
	offset := (query.Page - 1) * query.PageSize
	db = db.Order("created_at DESC")

	// 获取数据
	err := db.
		Preload("Task").
		Limit(query.PageSize).
		Offset(offset).
		Find(&applications).Error

	return applications, total, err
}

// GetTaskApplications 获取任务的申请列表
func (r *applicationRepository) GetTaskApplications(ctx context.Context, taskID uint, query *dto.ApplicationQuery) ([]model.Application, int64, error) {
	var applications []model.Application
	var total int64

	db := r.db.WithContext(ctx).Model(&model.Application{}).Where("task_id = ?", taskID)

	// 应用查询条件
	r.applyFilters(db, query)

	// 计算总数
	db.Count(&total)

	// 应用分页和排序
	offset := (query.Page - 1) * query.PageSize
	db = db.Order("created_at DESC")

	// 获取数据
	err := db.
		Preload("Task").
		Limit(query.PageSize).
		Offset(offset).
		Find(&applications).Error

	return applications, total, err
}

// Update 更新申请
func (r *applicationRepository) Update(ctx context.Context, application *model.Application) error {
	return r.db.WithContext(ctx).Save(application).Error
}

// UpdateStatus 更新申请状态
func (r *applicationRepository) UpdateStatus(ctx context.Context, id uint, status string) error {
	return r.db.WithContext(ctx).Model(&model.Application{}).Where("id = ?", id).Update("status", status).Error
}

// GetByTaskAndApplicant 根据任务和申请人获取申请
func (r *applicationRepository) GetByTaskAndApplicant(ctx context.Context, taskID, applicantID uint) (*model.Application, error) {
	var application model.Application
	err := r.db.WithContext(ctx).
		Where("task_id = ? AND applicant_id = ?", taskID, applicantID).
		First(&application).Error
	if err != nil {
		return nil, err
	}
	return &application, nil
}

// HasExistingApplication 检查是否存在申请
func (r *applicationRepository) HasExistingApplication(ctx context.Context, taskID, applicantID uint) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.Application{}).
		Where("task_id = ? AND applicant_id = ?", taskID, applicantID).
		Count(&count).Error
	return count > 0, err
}

// IncrementContactCount 增加联系次数
func (r *applicationRepository) IncrementContactCount(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&model.Application{}).Where("id = ?", id).
		UpdateColumn("contact_count", gorm.Expr("contact_count + 1")).Error
}

// BatchUpdateStatus 批量更新申请状态
func (r *applicationRepository) BatchUpdateStatus(ctx context.Context, applicationIDs []uint, status string) error {
	return r.db.WithContext(ctx).Model(&model.Application{}).Where("id IN ?", applicationIDs).Update("status", status).Error
}

// GetReceivedApplications 获取用户收到的申请列表
func (r *applicationRepository) GetReceivedApplications(ctx context.Context, userID uint, query *dto.ApplicationQuery) ([]model.Application, int64, error) {
	var applications []model.Application
	var total int64

	// 查询用户发布的任务的所有申请
	db := r.db.WithContext(ctx).Model(&model.Application{}).
		Table("task_service_applications as applications").
		Joins("JOIN task_service_tasks as tasks ON applications.task_id = tasks.id").
		Where("tasks.user_id = ?", userID)

	// 应用查询条件
	db = r.applyFilters(db, query)

	// 计算总数
	db.Count(&total)

	// 应用分页和排序
	offset := (query.Page - 1) * query.PageSize
	db = db.Order("applications.created_at DESC")

	// 获取数据
	err := db.
		Preload("Task").
		Limit(query.PageSize).
		Offset(offset).
		Find(&applications).Error

	return applications, total, err
}

// applyFilters 应用查询过滤器
func (r *applicationRepository) applyFilters(db *gorm.DB, query *dto.ApplicationQuery) *gorm.DB {
	if query.TaskID != 0 {
		db = db.Where("task_id = ?", query.TaskID)
	}
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.TaskType != "" {
		db = db.Where("task_type = ?", query.TaskType)
	}
	if query.ApplicantID != 0 {
		db = db.Where("applicant_id = ?", query.ApplicantID)
	}
	return db
}
