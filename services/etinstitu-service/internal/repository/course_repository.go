package repository

import (
	"gorm.io/gorm"
	"time"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
)

// CourseRepository 课程仓库接口定义
type CourseRepository interface {
	// 创建课程
	Create(course *model.Course) error
	// 根据ID获取课程
	GetByID(id uint) (*model.Course, error)
	// 根据名称获取课程
	GetByName(name string) (*model.Course, error)
	// 获取课程列表
	GetList(params *model.CourseQueryParams) ([]model.Course, int64, error)
	// 更新课程
	Update(course *model.Course) error
	// 删除课程
	Delete(id uint) error
	// 批量删除课程
	BatchDelete(ids []uint) error
	// 更新课程状态
	UpdateStatus(ids []uint, status string) error
	// 更新课程排序权重
	UpdateSortWeight(id uint, sortWeight int) error
	// 获取热门课程
	GetHotCourses(count int) ([]model.Course, error)
	// 获取推荐课程
	GetRecommendedCourses(count int) ([]model.Course, error)
	// 获取课程统计数据
	GetStatistics() (map[string]int64, error)
	// 检查课程名称是否已存在
	IsNameExists(name string, id uint, institutionID uint) bool
	// 获取指定机构的课程数量
	GetCourseCountByInstitutionID(institutionID uint) (int64, error)
}

// courseRepository 课程仓库实现
type courseRepository struct {
	db *gorm.DB
}

// NewCourseRepository 创建课程仓库实例
func NewCourseRepository(db *gorm.DB) CourseRepository {
	return &courseRepository{db: db}
}

// Create 创建课程
func (r *courseRepository) Create(course *model.Course) error {
	return r.db.Create(course).Error
}

// GetByID 根据ID获取课程
func (r *courseRepository) GetByID(id uint) (*model.Course, error) {
	var course model.Course
	err := r.db.First(&course, id).Error
	if err == nil {
		// 查询关联的机构名称
		var institution model.Institution
		r.db.Model(&model.Institution{}).Where("id = ?", course.InstitutionID).Select("name").Scan(&institution)
		course.InstitutionName = institution.Name
	}
	return &course, err
}

// GetByName 根据名称获取课程
func (r *courseRepository) GetByName(name string) (*model.Course, error) {
	var course model.Course
	err := r.db.Where("name = ?", name).First(&course).Error
	return &course, err
}

// GetList 获取课程列表
func (r *courseRepository) GetList(params *model.CourseQueryParams) ([]model.Course, int64, error) {
	var courses []model.Course
	var total int64

	// 构建查询
	query := r.db.Model(&model.Course{})

	// 应用筛选条件
	if params.Name != "" {
		query = query.Where("name LIKE ?", "%"+params.Name+"%")
	}
	if params.InstitutionID > 0 {
		query = query.Where("institution_id = ?", params.InstitutionID)
	}
	if params.Type != "" {
		query = query.Where("type = ?", params.Type)
	}
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.Subject != "" {
		query = query.Where("subject = ?", params.Subject)
	}
	if params.MinPrice > 0 {
		query = query.Where("price >= ?", params.MinPrice)
	}
	if params.MaxPrice > 0 {
		query = query.Where("price <= ?", params.MaxPrice)
	}
	if params.StartDate != "" {
		query = query.Where("start_date >= ?", params.StartDate)
	}
	if params.EndDate != "" {
		query = query.Where("end_date <= ?", params.EndDate)
	}

	// 获取总数
	query.Count(&total)

	// 应用排序
	sortField := "id"
	sortOrder := "desc"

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
	err := query.Find(&courses).Error

	// 查询关联的机构名称
	for i := range courses {
		var institution model.Institution
		r.db.Model(&model.Institution{}).Where("id = ?", courses[i].InstitutionID).Select("name").Scan(&institution)
		courses[i].InstitutionName = institution.Name
	}

	return courses, total, err
}

// Update 更新课程
func (r *courseRepository) Update(course *model.Course) error {
	return r.db.Save(course).Error
}

// Delete 删除课程
func (r *courseRepository) Delete(id uint) error {
	return r.db.Delete(&model.Course{}, id).Error
}

// BatchDelete 批量删除课程
func (r *courseRepository) BatchDelete(ids []uint) error {
	return r.db.Where("id IN ?", ids).Delete(&model.Course{}).Error
}

// UpdateStatus 更新课程状态
func (r *courseRepository) UpdateStatus(ids []uint, status string) error {
	return r.db.Model(&model.Course{}).Where("id IN ?", ids).Update("status", status).Error
}

// UpdateSortWeight 更新课程排序权重
func (r *courseRepository) UpdateSortWeight(id uint, sortWeight int) error {
	return r.db.Model(&model.Course{}).Where("id = ?", id).Update("sort_weight", sortWeight).Error
}

// GetHotCourses 获取热门课程
func (r *courseRepository) GetHotCourses(count int) ([]model.Course, error) {
	var courses []model.Course
	err := r.db.Where("is_hot = ?", true).Order("sort_weight DESC, rating DESC").Limit(count).Find(&courses).Error

	// 查询关联的机构名称
	for i := range courses {
		var institution model.Institution
		r.db.Model(&model.Institution{}).Where("id = ?", courses[i].InstitutionID).Select("name").Scan(&institution)
		courses[i].InstitutionName = institution.Name
	}

	return courses, err
}

// GetRecommendedCourses 获取推荐课程
func (r *courseRepository) GetRecommendedCourses(count int) ([]model.Course, error) {
	var courses []model.Course
	err := r.db.Where("is_recommended = ?", true).Order("sort_weight DESC, rating DESC").Limit(count).Find(&courses).Error

	// 查询关联的机构名称
	for i := range courses {
		var institution model.Institution
		r.db.Model(&model.Institution{}).Where("id = ?", courses[i].InstitutionID).Select("name").Scan(&institution)
		courses[i].InstitutionName = institution.Name
	}

	return courses, err
}

// GetStatistics 获取课程统计数据
func (r *courseRepository) GetStatistics() (map[string]int64, error) {
	statistics := make(map[string]int64)

	// 总课程数
	total := int64(0)
	r.db.Model(&model.Course{}).Count(&total)
	statistics["total"] = total

	// 已发布课程数
	published := int64(0)
	r.db.Model(&model.Course{}).Where("status = ?", "published").Count(&published)
	statistics["published"] = published

	// 草稿课程数
	draft := int64(0)
	r.db.Model(&model.Course{}).Where("status = ?", "draft").Count(&draft)
	statistics["draft"] = draft

	// 已关闭课程数
	closed := int64(0)
	r.db.Model(&model.Course{}).Where("status = ?", "closed").Count(&closed)
	statistics["closed"] = closed

	// 热门课程数
	hot := int64(0)
	r.db.Model(&model.Course{}).Where("is_hot = ?", true).Count(&hot)
	statistics["hot"] = hot

	// 推荐课程数
	recommended := int64(0)
	r.db.Model(&model.Course{}).Where("is_recommended = ?", true).Count(&recommended)
	statistics["recommended"] = recommended

	// 即将开始的课程数（未来7天内开始的）
	comingSoon := int64(0)
	now := time.Now()
	sevenDaysLater := now.AddDate(0, 0, 7)
	r.db.Model(&model.Course{}).Where("start_date BETWEEN ? AND ?", now.Format("2006-01-02"), sevenDaysLater.Format("2006-01-02")).Count(&comingSoon)
	statistics["comingSoon"] = comingSoon

	return statistics, nil
}

// IsNameExists 检查课程名称是否已存在
func (r *courseRepository) IsNameExists(name string, id uint, institutionID uint) bool {
	var count int64
	query := r.db.Model(&model.Course{}).Where("name = ? AND institution_id = ?", name, institutionID)
	if id > 0 {
		query = query.Where("id != ?", id)
	}
	query.Count(&count)
	return count > 0
}

// GetCourseCountByInstitutionID 获取指定机构的课程数量
func (r *courseRepository) GetCourseCountByInstitutionID(institutionID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Course{}).Where("institution_id = ?", institutionID).Count(&count).Error
	return count, err
}