package repository

import (
	"context"
	"fmt"
	"math"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/model"
	"gorm.io/gorm"
)

// TaskRepository 任务仓储接口
type TaskRepository interface {
	Create(ctx context.Context, task *model.Task) error
	GetByID(ctx context.Context, id uint) (*model.Task, error)
	GetList(ctx context.Context, query *dto.TaskQuery) ([]model.Task, int64, error)
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id uint) error
	UpdateStatus(ctx context.Context, id uint, status string) error
	GetMyTasks(ctx context.Context, userID uint, query *dto.TaskQuery) ([]model.Task, int64, error)
	GetStats(ctx context.Context, userID uint) (*dto.TaskStatsResponse, error)
	Search(ctx context.Context, keyword string, query *dto.TaskQuery) ([]model.Task, int64, error)
	GetRecommendations(ctx context.Context, userID uint, limit int) ([]model.Task, error)
	GetPopularTasks(ctx context.Context, limit int) ([]model.Task, error)
	BatchUpdateStatus(ctx context.Context, taskIDs []uint, status string) error
	IncrementApplicationsCount(ctx context.Context, taskID uint) error
	DecrementApplicationsCount(ctx context.Context, taskID uint) error
}

// taskRepository 任务仓储实现
type taskRepository struct {
	db *gorm.DB
}

// NewTaskRepository 创建任务仓储
func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepository{db: db}
}

// Create 创建任务
func (r *taskRepository) Create(ctx context.Context, task *model.Task) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// GetByID 根据ID获取任务
func (r *taskRepository) GetByID(ctx context.Context, id uint) (*model.Task, error) {
	var task model.Task
	err := r.db.WithContext(ctx).
		Preload("User").
		First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// GetList 获取任务列表
func (r *taskRepository) GetList(ctx context.Context, query *dto.TaskQuery) ([]model.Task, int64, error) {
	var tasks []model.Task
	var total int64

	db := r.db.WithContext(ctx).Model(&model.Task{})

	// 应用查询条件
	r.applyFilters(db, query)

	// 计算总数
	db.Count(&total)

	// 应用分页和排序
	offset := (query.Page - 1) * query.PageSize
	db = r.applySorting(db, query)

	// 获取数据
	err := db.
		Preload("User").
		Limit(query.PageSize).
		Offset(offset).
		Find(&tasks).Error

	return tasks, total, err
}

// GetMyTasks 获取我的任务
func (r *taskRepository) GetMyTasks(ctx context.Context, userID uint, query *dto.TaskQuery) ([]model.Task, int64, error) {
	var tasks []model.Task
	var total int64

	db := r.db.WithContext(ctx).Model(&model.Task{}).Where("user_id = ?", userID)

	// 应用其他查询条件
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}

	// 计算总数
	db.Count(&total)

	// 应用分页和排序
	offset := (query.Page - 1) * query.PageSize
	db = db.Order("created_at DESC")

	// 获取数据
	err := db.
		Preload("User").
		Limit(query.PageSize).
		Offset(offset).
		Find(&tasks).Error

	return tasks, total, err
}

// GetStats 获取任务统计
func (r *taskRepository) GetStats(ctx context.Context, userID uint) (*dto.TaskStatsResponse, error) {
	var stats dto.TaskStatsResponse

	var err error
	// 增加一个userId为0的查询数据处理
	if userID == 0 {
		// 总任务数
		err = r.db.WithContext(ctx).Model(&model.Task{}).Count(&stats.TotalTasks).Error
		if err != nil {
			return nil, err
		}
	} else {
		// 总任务数
		err = r.db.WithContext(ctx).Model(&model.Task{}).Where("user_id = ?", userID).Count(&stats.TotalTasks).Error
		if err != nil {
			return nil, err
		}
	}

	// 活跃任务数
	if userID == 0 {
		err = r.db.WithContext(ctx).Model(&model.Task{}).Where("status = ?", "active").Count(&stats.ActiveTasks).Error
	} else {
		err = r.db.WithContext(ctx).Model(&model.Task{}).Where("user_id = ? AND status = ?", userID, "active").Count(&stats.ActiveTasks).Error
	}
	if err != nil {
		return nil, err
	}

	// 已完成任务数
	if userID == 0 {
		err = r.db.WithContext(ctx).Model(&model.Task{}).Where("status = ?", "completed").Count(&stats.CompletedTasks).Error
	} else {
		err = r.db.WithContext(ctx).Model(&model.Task{}).Where("user_id = ? AND status = ?", userID, "completed").Count(&stats.CompletedTasks).Error
	}
	if err != nil {
		return nil, err
	}

	// 收到的申请数
	if userID == 0 {
		err = r.db.WithContext(ctx).Model(&model.Application{}).
			Joins("JOIN tasks ON applications.task_id = tasks.id").
			Count(&stats.ApplicationsReceived).Error
	} else {
		err = r.db.WithContext(ctx).Model(&model.Application{}).
			Joins("JOIN tasks ON applications.task_id = tasks.id").
			Where("tasks.user_id = ?", userID).
			Count(&stats.ApplicationsReceived).Error
	}
	if err != nil {
		return nil, err
	}

	// 成功率（简化计算：已完成/总任务）
	if stats.TotalTasks > 0 {
		stats.SuccessRate = float64(stats.CompletedTasks) / float64(stats.TotalTasks)
	}

	return &stats, nil
}

// Search 搜索任务
func (r *taskRepository) Search(ctx context.Context, keyword string, query *dto.TaskQuery) ([]model.Task, int64, error) {
	var tasks []model.Task
	var total int64

	db := r.db.WithContext(ctx).Model(&model.Task{})

	// 搜索关键词
	if keyword != "" {
		db = db.Where("title LIKE ? OR description LIKE ? OR subject LIKE ? OR requirements LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 应用其他查询条件
	r.applyFilters(db, query)

	// 计算总数
	db.Count(&total)

	// 应用分页和排序
	offset := (query.Page - 1) * query.PageSize
	db = r.applySorting(db, query)

	// 获取数据
	err := db.
		Preload("User").
		Limit(query.PageSize).
		Offset(offset).
		Find(&tasks).Error

	return tasks, total, err
}

// GetRecommendations 获取推荐任务
func (r *taskRepository) GetRecommendations(ctx context.Context, userID uint, limit int) ([]model.Task, error) {
	var tasks []model.Task

	// 基于用户历史行为推荐（简化实现：获取最近活跃的任务）
	err := r.db.WithContext(ctx).
		Model(&model.Task{}).
		Where("status = ?", "active").
		Order("created_at DESC").
		Limit(limit).
		Preload("User").
		Find(&tasks).Error

	return tasks, err
}

// GetPopularTasks 获取热门任务
func (r *taskRepository) GetPopularTasks(ctx context.Context, limit int) ([]model.Task, error) {
	var tasks []model.Task

	err := r.db.WithContext(ctx).
		Model(&model.Task{}).
		Where("status = ?", "active").
		Order("applications_count DESC, created_at DESC").
		Limit(limit).
		Preload("User").
		Find(&tasks).Error

	return tasks, err
}

// Update 更新任务
func (r *taskRepository) Update(ctx context.Context, task *model.Task) error {
	return r.db.WithContext(ctx).Save(task).Error
}

// Delete 删除任务
func (r *taskRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Task{}, id).Error
}

// UpdateStatus 更新任务状态
func (r *taskRepository) UpdateStatus(ctx context.Context, id uint, status string) error {
	return r.db.WithContext(ctx).Model(&model.Task{}).Where("id = ?", id).Update("status", status).Error
}

// BatchUpdateStatus 批量更新任务状态
func (r *taskRepository) BatchUpdateStatus(ctx context.Context, taskIDs []uint, status string) error {
	return r.db.WithContext(ctx).Model(&model.Task{}).Where("id IN ?", taskIDs).Update("status", status).Error
}

// IncrementApplicationsCount 增加申请数量
func (r *taskRepository) IncrementApplicationsCount(ctx context.Context, taskID uint) error {
	return r.db.WithContext(ctx).Model(&model.Task{}).Where("id = ?", taskID).
		UpdateColumn("applications_count", gorm.Expr("applications_count + 1")).Error
}

// DecrementApplicationsCount 减少申请数量
func (r *taskRepository) DecrementApplicationsCount(ctx context.Context, taskID uint) error {
	return r.db.WithContext(ctx).Model(&model.Task{}).Where("id = ?", taskID).
		UpdateColumn("applications_count", gorm.Expr("applications_count - 1")).Error
}

// applyFilters 应用查询过滤器
func (r *taskRepository) applyFilters(db *gorm.DB, query *dto.TaskQuery) *gorm.DB {
	if query.TaskType != "" {
		db = db.Where("task_type = ?", query.TaskType)
	}
	if query.Subject != "" {
		db = db.Where("subject = ?", query.Subject)
	}
	if query.Grade != "" {
		db = db.Where("grade = ?", query.Grade)
	}
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.UserID > 0 {
		db = db.Where("user_id = ?", query.UserID)
	}
	if query.PriceMin > 0 {
		db = db.Where("price_amount >= ?", query.PriceMin)
	}
	if query.PriceMax > 0 {
		db = db.Where("price_amount <= ?", query.PriceMax)
	}

	// 地理位置过滤
	if query.Latitude != 0 && query.Longitude != 0 && query.Radius > 0 {
		// 使用简单的矩形范围查询（实际项目中应使用空间数据库）
		latMin := query.Latitude - float64(query.Radius)/111000 // 1度约111km
		latMax := query.Latitude + float64(query.Radius)/111000
		lngMin := query.Longitude - float64(query.Radius)/(111000*math.Cos(query.Latitude*math.Pi/180))
		lngMax := query.Longitude + float64(query.Radius)/(111000*math.Cos(query.Latitude*math.Pi/180))

		db = db.Where("location_latitude BETWEEN ? AND ?", latMin, latMax).
			Where("location_longitude BETWEEN ? AND ?", lngMin, lngMax)
	}

	return db
}

// applySorting 应用排序
func (r *taskRepository) applySorting(db *gorm.DB, query *dto.TaskQuery) *gorm.DB {
	sortBy := query.SortBy
	sortOrder := query.SortOrder

	if sortBy == "" {
		sortBy = "created_at"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}

	orderClause := fmt.Sprintf("%s %s", sortBy, sortOrder)
	return db.Order(orderClause)
}
