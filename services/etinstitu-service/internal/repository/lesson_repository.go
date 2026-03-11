package repository

import (
	"gorm.io/gorm"
	"time"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
)

// LessonRepository 课时仓库接口定义
type LessonRepository interface {
	// 创建课时
	Create(lesson *model.Lesson) error
	// 根据ID获取课时
	GetByID(id uint) (*model.Lesson, error)
	// 获取课时列表
	GetList(params *model.LessonQueryParams) ([]model.Lesson, int64, error)
	// 获取指定课程的课时列表
	GetListByCourseID(courseID uint, params *model.LessonQueryParams) ([]model.Lesson, int64, error)
	// 更新课时
	Update(lesson *model.Lesson) error
	// 删除课时
	Delete(id uint) error
	// 批量删除课时
	BatchDelete(ids []uint) error
	// 更新课时状态
	UpdateStatus(ids []uint, status string) error
	// 更新课时排序权重
	UpdateSortWeight(id uint, sortWeight int) error
	// 更新课时顺序
	UpdateLessonOrders(lessonOrders []model.LessonOrderItem) error
	// 获取课时统计数据
	GetStatistics() (map[string]int64, error)
	// 获取指定课程的课时数量
	GetLessonCountByCourseID(courseID uint) (int64, error)
}

// lessonRepository 课时仓库实现
type lessonRepository struct {
	db *gorm.DB
}

// NewLessonRepository 创建课时仓库实例
func NewLessonRepository(db *gorm.DB) LessonRepository {
	return &lessonRepository{db: db}
}

// Create 创建课时
func (r *lessonRepository) Create(lesson *model.Lesson) error {
	return r.db.Create(lesson).Error
}

// GetByID 根据ID获取课时
func (r *lessonRepository) GetByID(id uint) (*model.Lesson, error) {
	var lesson model.Lesson
	err := r.db.First(&lesson, id).Error
	if err == nil {
		// 查询关联的课程名称
		var course model.Course
		r.db.Model(&model.Course{}).Where("id = ?", lesson.CourseID).Select("name").Scan(&course)
		lesson.CourseName = course.Name
	}
	return &lesson, err
}

// GetList 获取课时列表
func (r *lessonRepository) GetList(params *model.LessonQueryParams) ([]model.Lesson, int64, error) {
	var lessons []model.Lesson
	var total int64

	// 构建查询
	query := r.db.Model(&model.Lesson{})

	// 应用筛选条件
	if params.Name != "" {
		query = query.Where("name LIKE ?", "%"+params.Name+"%")
	}
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.IsFree {
		query = query.Where("is_free = ?", true)
	}
	if params.StartDate != "" {
		query = query.Where("start_time >= ?", params.StartDate)
	}
	if params.EndDate != "" {
		query = query.Where("end_time <= ?", params.EndDate)
	}

	// 获取总数
	query.Count(&total)

	// 应用排序
	sortField := "lesson_order"
	sortOrder := "asc"

	if params.SortBy != "" {
		sortField = params.SortBy
	}
	if params.SortOrder != "" {
		sortOrder = params.SortOrder
	}

	query = query.Order(sortField + " " + sortOrder)

	// 应用分页
	if params.PageNum > 0 && params.PageSize > 0 {
		offset := (params.PageNum - 1) * params.PageSize
		query = query.Offset(offset).Limit(params.PageSize)
	}

	// 执行查询
	err := query.Find(&lessons).Error

	// 查询关联的课程名称
	for i := range lessons {
		var course model.Course
		r.db.Model(&model.Course{}).Where("id = ?", lessons[i].CourseID).Select("name").Scan(&course)
		lessons[i].CourseName = course.Name
	}

	return lessons, total, err
}

// GetListByCourseID 获取指定课程的课时列表
func (r *lessonRepository) GetListByCourseID(courseID uint, params *model.LessonQueryParams) ([]model.Lesson, int64, error) {
	var lessons []model.Lesson
	var total int64

	// 构建查询
	query := r.db.Model(&model.Lesson{}).Where("course_id = ?", courseID)

	// 应用筛选条件
	if params.Name != "" {
		query = query.Where("name LIKE ?", "%"+params.Name+"%")
	}
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.IsFree {
		query = query.Where("is_free = ?", true)
	}
	if params.StartDate != "" {
		query = query.Where("start_time >= ?", params.StartDate)
	}
	if params.EndDate != "" {
		query = query.Where("end_time <= ?", params.EndDate)
	}

	// 获取总数
	query.Count(&total)

	// 应用排序
	sortField := "lesson_order"
	sortOrder := "asc"

	if params.SortBy != "" {
		sortField = params.SortBy
	}
	if params.SortOrder != "" {
		sortOrder = params.SortOrder
	}

	query = query.Order(sortField + " " + sortOrder)

	// 应用分页
	if params.PageNum > 0 && params.PageSize > 0 {
		offset := (params.PageNum - 1) * params.PageSize
		query = query.Offset(offset).Limit(params.PageSize)
	}

	// 执行查询
	err := query.Find(&lessons).Error

	// 查询关联的课程名称
	var course model.Course
	r.db.Model(&model.Course{}).Where("id = ?", courseID).Select("name").Scan(&course)
	for i := range lessons {
		lessons[i].CourseName = course.Name
	}

	return lessons, total, err
}

// Update 更新课时
func (r *lessonRepository) Update(lesson *model.Lesson) error {
	return r.db.Save(lesson).Error
}

// Delete 删除课时
func (r *lessonRepository) Delete(id uint) error {
	return r.db.Delete(&model.Lesson{}, id).Error
}

// BatchDelete 批量删除课时
func (r *lessonRepository) BatchDelete(ids []uint) error {
	return r.db.Where("id IN ?", ids).Delete(&model.Lesson{}).Error
}

// UpdateStatus 更新课时状态
func (r *lessonRepository) UpdateStatus(ids []uint, status string) error {
	return r.db.Model(&model.Lesson{}).Where("id IN ?", ids).Update("status", status).Error
}

// UpdateSortWeight 更新课时排序权重
func (r *lessonRepository) UpdateSortWeight(id uint, sortWeight int) error {
	return r.db.Model(&model.Lesson{}).Where("id = ?", id).Update("sort_weight", sortWeight).Error
}

// UpdateLessonOrders 更新课时顺序
func (r *lessonRepository) UpdateLessonOrders(lessonOrders []model.LessonOrderItem) error {
	// 开始事务
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, item := range lessonOrders {
			// 更新单个课时的顺序
			if err := tx.Model(&model.Lesson{}).Where("id = ?", item.ID).Update("lesson_order", item.LessonOrder).Error;
				err != nil {
				return err
			}
		}
		return nil
	})
}

// GetStatistics 获取课时统计数据
func (r *lessonRepository) GetStatistics() (map[string]int64, error) {
	statistics := make(map[string]int64)

	// 总课时数
	total := int64(0)
	r.db.Model(&model.Lesson{}).Count(&total)
	statistics["total"] = total

	// 已发布课时数
	published := int64(0)
	r.db.Model(&model.Lesson{}).Where("status = ?", "published").Count(&published)
	statistics["published"] = published

	// 草稿课时数
	draft := int64(0)
	r.db.Model(&model.Lesson{}).Where("status = ?", "draft").Count(&draft)
	statistics["draft"] = draft

	// 已完成课时数
	completed := int64(0)
	r.db.Model(&model.Lesson{}).Where("status = ?", "completed").Count(&completed)
	statistics["completed"] = completed

	// 活跃课时数（进行中的）
	active := int64(0)
	now := time.Now()
	r.db.Model(&model.Lesson{}).Where("status = ? AND start_time <= ? AND end_time >= ?", "active", now, now).Count(&active)
	statistics["active"] = active

	return statistics, nil
}

// GetLessonCountByCourseID 获取指定课程的课时数量
func (r *lessonRepository) GetLessonCountByCourseID(courseID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Lesson{}).Where("course_id = ?", courseID).Count(&count).Error
	return count, err
}