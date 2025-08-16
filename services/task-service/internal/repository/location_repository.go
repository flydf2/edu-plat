package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/model"

	"gorm.io/gorm"
)

// LocationRepository 位置数据访问接口
type LocationRepository interface {
	Create(ctx context.Context, location *model.Location) error
	GetByID(ctx context.Context, id uint) (*model.Location, error)
	GetList(ctx context.Context, userID uint, locationType string, page, pageSize int) ([]model.Location, int64, error)
	Update(ctx context.Context, location *model.Location) error
	Delete(ctx context.Context, id uint) error
	GetDefault(ctx context.Context, userID uint, locationType string) (*model.Location, error)
	SetDefault(ctx context.Context, id uint, userID uint) error
	GetNearby(ctx context.Context, latitude, longitude float64, radius int, limit int) ([]model.Location, error)
	GetByAddress(ctx context.Context, address string) (*model.Location, error)
}

// locationRepository 位置数据访问实现
type locationRepository struct {
	db *gorm.DB
}

// NewLocationRepository 创建位置数据访问实例
func NewLocationRepository(db *gorm.DB) LocationRepository {
	return &locationRepository{db: db}
}

// Create 创建位置记录
func (r *locationRepository) Create(ctx context.Context, location *model.Location) error {
	return r.db.WithContext(ctx).Create(location).Error
}

// GetByID 根据ID获取位置详情
func (r *locationRepository) GetByID(ctx context.Context, id uint) (*model.Location, error) {
	var location model.Location
	err := r.db.WithContext(ctx).First(&location, id).Error
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// GetList 获取位置列表
func (r *locationRepository) GetList(ctx context.Context, userID uint, locationType string, page, pageSize int) ([]model.Location, int64, error) {
	var locations []model.Location
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Location{}).Where("user_id = ?", userID)

	if locationType != "" {
		query = query.Where("type = ?", locationType)
	}

	// 计算总数
	query.Count(&total)

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.
		Order("is_default DESC, created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&locations).Error

	return locations, total, err
}

// Update 更新位置信息
func (r *locationRepository) Update(ctx context.Context, location *model.Location) error {
	return r.db.WithContext(ctx).Save(location).Error
}

// Delete 删除位置记录
func (r *locationRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Location{}, id).Error
}

// GetDefault 获取默认位置
func (r *locationRepository) GetDefault(ctx context.Context, userID uint, locationType string) (*model.Location, error) {
	var location model.Location
	query := r.db.WithContext(ctx).Model(&model.Location{}).
		Where("user_id = ? AND is_default = ?", userID, true)

	if locationType != "" {
		query = query.Where("type = ?", locationType)
	}

	err := query.First(&location).Error
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// SetDefault 设置默认位置
func (r *locationRepository) SetDefault(ctx context.Context, id uint, userID uint) error {
	// 先取消其他默认位置
	err := r.db.WithContext(ctx).Model(&model.Location{}).
		Where("user_id = ? AND is_default = ?", userID, true).
		Update("is_default", false).Error
	if err != nil {
		return err
	}

	// 设置新的默认位置
	return r.db.WithContext(ctx).Model(&model.Location{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("is_default", true).Error
}

// GetNearby 获取附近的位置
func (r *locationRepository) GetNearby(ctx context.Context, latitude, longitude float64, radius int, limit int) ([]model.Location, error) {
	var locations []model.Location

	// 使用MySQL的空间函数计算距离
	err := r.db.WithContext(ctx).
		Raw(`
			SELECT *, 
			(6371000 * acos(cos(radians(?)) * cos(radians(latitude)) * 
			cos(radians(longitude) - radians(?)) + sin(radians(?)) * sin(radians(latitude)))) AS distance
			FROM locations 
			WHERE (6371000 * acos(cos(radians(?)) * cos(radians(latitude)) * 
			cos(radians(longitude) - radians(?)) + sin(radians(?)) * sin(radians(latitude)))) <= ?
			ORDER BY distance ASC
			LIMIT ?
		`, latitude, longitude, latitude, latitude, longitude, latitude, radius, limit).
		Scan(&locations).Error

	return locations, err
}

// GetByAddress 根据地址获取位置
func (r *locationRepository) GetByAddress(ctx context.Context, address string) (*model.Location, error) {
	var location model.Location
	err := r.db.WithContext(ctx).
		Where("address = ?", address).
		First(&location).Error

	if err != nil {
		return nil, err
	}
	return &location, nil
}
