package repository

import (
	"math"
	"time"

	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
	"gorm.io/gorm"
)

// InstitutionRepository 机构仓库接口定义
type InstitutionRepository interface {
	// 创建机构
	Create(institution *model.Institution) error
	// 根据ID获取机构
	GetByID(id uint) (*model.Institution, error)
	// 根据名称获取机构
	GetByName(name string) (*model.Institution, error)
	// 获取机构列表
	GetList(params *model.InstitutionQueryParams) ([]model.Institution, int64, error)
	// 更新机构
	Update(institution *model.Institution) error
	// 删除机构
	Delete(id uint) error
	// 批量删除机构
	BatchDelete(ids []uint) error
	// 更新机构状态
	UpdateStatus(ids []uint, status string) error
	// 更新机构排序权重
	UpdateSortWeight(id uint, sortWeight int) error
	// 获取热门机构
	GetHotInstitutions(count int) ([]model.Institution, error)
	// 获取推荐机构
	GetRecommendedInstitutions(count int) ([]model.Institution, error)
	// 获取机构统计数据
	GetStatistics() (map[string]int64, error)
	// 检查机构名称是否已存在
	IsNameExists(name string, id uint) bool
	// 检查机构电话是否已存在
	IsPhoneExists(phone string, id uint) bool
	// 获取附近机构
	GetNearbyInstitutions(latitude, longitude, radius float64) ([]model.Institution, error)
}

// institutionRepository 机构仓库实现
type institutionRepository struct {
	db *gorm.DB
}

// NewInstitutionRepository 创建机构仓库实例
func NewInstitutionRepository(db *gorm.DB) InstitutionRepository {
	return &institutionRepository{db: db}
}

// Create 创建机构
func (r *institutionRepository) Create(institution *model.Institution) error {
	return r.db.Create(institution).Error
}

// GetByID 根据ID获取机构
func (r *institutionRepository) GetByID(id uint) (*model.Institution, error) {
	var institution model.Institution
	err := r.db.First(&institution, id).Error
	return &institution, err
}

// GetByName 根据名称获取机构
func (r *institutionRepository) GetByName(name string) (*model.Institution, error) {
	var institution model.Institution
	err := r.db.Where("name = ?", name).First(&institution).Error
	return &institution, err
}

// GetList 获取机构列表
func (r *institutionRepository) GetList(params *model.InstitutionQueryParams) ([]model.Institution, int64, error) {
	var institutions []model.Institution
	var total int64

	// 构建查询
	query := r.db.Model(&model.Institution{})

	// 应用筛选条件
	if params.Name != "" {
		query = query.Where("name LIKE ?", "%"+params.Name+"%")
	}
	if params.Type != "" {
		query = query.Where("type = ?", params.Type)
	}
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}
	if params.MinRating > 0 {
		query = query.Where("rating >= ?", params.MinRating)
	}
	if params.Province != "" {
		query = query.Where("province = ?", params.Province)
	}
	if params.City != "" {
		query = query.Where("city = ?", params.City)
	}
	if params.District != "" {
		query = query.Where("district = ?", params.District)
	}
	if params.IsHot {
		query = query.Where("is_hot = ?", true)
	}
	if params.IsRecommended {
		query = query.Where("is_recommended = ?", true)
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
	err := query.Find(&institutions).Error

	return institutions, total, err
}

// Update 更新机构
func (r *institutionRepository) Update(institution *model.Institution) error {
	return r.db.Save(institution).Error
}

// Delete 删除机构
func (r *institutionRepository) Delete(id uint) error {
	return r.db.Delete(&model.Institution{}, id).Error
}

// BatchDelete 批量删除机构
func (r *institutionRepository) BatchDelete(ids []uint) error {
	return r.db.Where("id IN ?", ids).Delete(&model.Institution{}).Error
}

// UpdateStatus 更新机构状态
func (r *institutionRepository) UpdateStatus(ids []uint, status string) error {
	return r.db.Model(&model.Institution{}).Where("id IN ?", ids).Update("status", status).Error
}

// UpdateSortWeight 更新机构排序权重
func (r *institutionRepository) UpdateSortWeight(id uint, sortWeight int) error {
	return r.db.Model(&model.Institution{}).Where("id = ?", id).Update("sort_weight", sortWeight).Error
}

// GetHotInstitutions 获取热门机构
func (r *institutionRepository) GetHotInstitutions(count int) ([]model.Institution, error) {
	var institutions []model.Institution
	err := r.db.Where("is_hot = ?", true).Order("sort_weight DESC, rating DESC").Limit(count).Find(&institutions).Error
	return institutions, err
}

// GetRecommendedInstitutions 获取推荐机构
func (r *institutionRepository) GetRecommendedInstitutions(count int) ([]model.Institution, error) {
	var institutions []model.Institution
	err := r.db.Where("is_recommended = ?", true).Order("sort_weight DESC, rating DESC").Limit(count).Find(&institutions).Error
	return institutions, err
}

// GetStatistics 获取机构统计数据
func (r *institutionRepository) GetStatistics() (map[string]int64, error) {
	statistics := make(map[string]int64)

	// 总机构数
	total := int64(0)
	r.db.Model(&model.Institution{}).Count(&total)
	statistics["total"] = total

	// 活跃机构数
	active := int64(0)
	r.db.Model(&model.Institution{}).Where("status = ?", "normal").Count(&active)
	statistics["active"] = active

	// 热门机构数
	hot := int64(0)
	r.db.Model(&model.Institution{}).Where("is_hot = ?", true).Count(&hot)
	statistics["hot"] = hot

	// 推荐机构数
	recommended := int64(0)
	r.db.Model(&model.Institution{}).Where("is_recommended = ?", true).Count(&recommended)
	statistics["recommended"] = recommended

	// 新机构数（30天内创建的）
	newInstitutions := int64(0)
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	r.db.Model(&model.Institution{}).Where("created_at >= ?", thirtyDaysAgo).Count(&newInstitutions)
	statistics["new"] = newInstitutions

	return statistics, nil
}

// IsNameExists 检查机构名称是否已存在
func (r *institutionRepository) IsNameExists(name string, id uint) bool {
	var count int64
	query := r.db.Model(&model.Institution{}).Where("name = ?", name)

	// 如果提供了ID，排除当前机构
	if id > 0 {
		query = query.Where("id != ?", id)
	}

	query.Count(&count)
	return count > 0
}

// IsPhoneExists 检查机构电话是否已存在
func (r *institutionRepository) IsPhoneExists(phone string, id uint) bool {
	var count int64
	query := r.db.Model(&model.Institution{}).Where("phone = ?", phone)

	// 如果提供了ID，排除当前机构
	if id > 0 {
		query = query.Where("id != ?", id)
	}

	query.Count(&count)
	return count > 0
}

// GetNearbyInstitutions 获取附近机构
func (r *institutionRepository) GetNearbyInstitutions(latitude, longitude, radius float64) ([]model.Institution, error) {
	var institutions []model.Institution

	// 简化的地理位置查询：先获取所有正常状态的机构，然后在应用层计算距离
	err := r.db.Where("status = ? AND latitude IS NOT NULL AND longitude IS NOT NULL", "normal").
		Order("sort_weight DESC, rating DESC").
		Limit(100).
		Find(&institutions).Error

	if err != nil {
		return nil, err
	}

	// 在应用层过滤和排序（这里简化处理，实际项目中可以使用更高效的算法）
	var nearbyInstitutions []model.Institution
	for _, institution := range institutions {
		// 简单的距离计算（欧几里得距离的近似）
		latDiff := (institution.Latitude - latitude) * 111000 // 1度纬度约等于111km
		lngDiff := (institution.Longitude - longitude) * 111000 * math.Cos(latitude*math.Pi/180)
		distance := math.Sqrt(latDiff*latDiff + lngDiff*lngDiff)

		if distance <= radius {
			// 这里可以添加距离字段到响应中，但需要修改模型或创建新的响应结构
			nearbyInstitutions = append(nearbyInstitutions, institution)
		}
	}

	// 按距离排序（这里简化处理）
	if len(nearbyInstitutions) > 50 {
		nearbyInstitutions = nearbyInstitutions[:50]
	}

	return nearbyInstitutions, nil
}
