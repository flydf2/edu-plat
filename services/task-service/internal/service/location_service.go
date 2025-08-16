package service

import (
	"context"
	"errors"
	"math"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/model"
	"gorm.io/gorm"
)

type LocationService struct {
	db *gorm.DB
}

func NewLocationService(db *gorm.DB) *LocationService {
	return &LocationService{db: db}
}

// CreateLocation 创建位置信息
func (s *LocationService) CreateLocation(ctx context.Context, userID uint, req dto.CreateLocationRequest) (*dto.LocationResponse, error) {
	// 如果设置为默认地址，取消其他默认地址
	if req.IsDefault {
		if err := s.db.WithContext(ctx).
			Model(&model.Location{}).
			Where("user_id = ? AND is_default = ?", userID, true).
			Update("is_default", false).Error; err != nil {
			return nil, err
		}
	}
// 创建位置
	location := model.Location{
		UserID:    userID,
		Name:      req.Name,
		Type:      string(req.Type),
		Address:   req.Address,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		IsDefault: req.IsDefault,
	}

	if err := s.db.WithContext(ctx).Create(&location).Error; err != nil {
		return nil, err
	}

	return s.GetLocationDetail(ctx, userID, location.ID)
}

// GetLocationList 获取位置列表
func (s *LocationService) GetLocationList(ctx context.Context, userID uint, params dto.LocationQueryParams) (*dto.LocationListResponse, error) {
	var locations []model.Location
	query := s.db.WithContext(ctx).Model(&model.Location{}).Where("user_id = ?", userID)

	// 应用筛选条件
	if params.Type != "" {
		query = query.Where("type = ?", params.Type)
	}
	if params.IsDefault != nil {
		query = query.Where("is_default = ?", *params.IsDefault)
	}

	// 计算总数
	var total int64
	query.Count(&total)

	// 分页查询
	offset := (params.Page - 1) * params.PageSize
	query = query.Order("is_default DESC, created_at DESC").
		Limit(params.PageSize).
		Offset(offset)

	if err := query.Find(&locations).Error; err != nil {
		return nil, err
	}

	// 转换为响应格式
	var responses []dto.LocationResponse
	for _, location := range locations {
		responses = append(responses, s.convertToLocationResponse(&location))
	}

	return &dto.LocationListResponse{
		List:     responses,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// GetLocationDetail 获取位置详情
func (s *LocationService) GetLocationDetail(ctx context.Context, userID uint, locationID uint) (*dto.LocationResponse, error) {
	var location model.Location

	err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, locationID).
		First(&location).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("位置不存在或无权限访问")
		}
		return nil, err
	}

	response := s.convertToLocationResponse(&location)
	return &response, nil
}

// UpdateLocation 更新位置信息
func (s *LocationService) UpdateLocation(ctx context.Context, userID uint, locationID uint, req dto.UpdateLocationRequest) (*dto.LocationResponse, error) {
	var location model.Location
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, locationID).
		First(&location).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("位置不存在或无权限访问")
		}
		return nil, err
	}

	// 如果设置为默认地址，取消其他默认地址
	if req.IsDefault != nil && *req.IsDefault {
		if err := s.db.WithContext(ctx).
			Model(&model.Location{}).
			Where("user_id = ? AND is_default = ? AND id != ?", userID, true, locationID).
			Update("is_default", false).Error; err != nil {
			return nil, err
		}
	}

	// 更新字段
	if req.Name != nil {
		location.Name = *req.Name
	}
	if req.Type != nil {
		location.Type = string(*req.Type)
	}
	if req.Address != nil {
		location.Address = *req.Address
	}
	if req.Latitude != nil {
		location.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		location.Longitude = *req.Longitude
	}
	if req.Radius != nil {
		location.Radius = *req.Radius
	}
	if req.IsDefault != nil {
		location.IsDefault = *req.IsDefault
	}

	if err := s.db.WithContext(ctx).Save(&location).Error; err != nil {
		return nil, err
	}

	return s.GetLocationDetail(ctx, userID, locationID)
}

// DeleteLocation 删除位置信息
func (s *LocationService) DeleteLocation(ctx context.Context, userID uint, locationID uint) error {
	result := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, locationID).
		Delete(&model.Location{})

	if result.RowsAffected == 0 {
		return errors.New("位置不存在或无权限删除")
	}

	return result.Error
}

// GetNearbyLocations 获取附近的位置
func (s *LocationService) GetNearbyLocations(ctx context.Context, latitude, longitude float64, radius, limit int) (*dto.LocationListResponse, error) {
	if radius <= 0 {
		radius = 5000 // 默认5公里
	}
	if limit <= 0 {
		limit = 10 // 默认10条
	}

	// 计算经纬度范围（简化版，实际应使用更精确的地理计算）
	latChange := float64(radius) / 111000.0 // 每度约111公里
	lonChange := float64(radius) / (111000.0 * math.Cos(latitude*math.Pi/180.0))

	var locations []model.Location
	err := s.db.WithContext(ctx).
		Where("latitude BETWEEN ? AND ?", latitude-latChange, latitude+latChange).
		Where("longitude BETWEEN ? AND ?", longitude-lonChange, longitude+lonChange).
		Limit(limit).
		Find(&locations).Error

	if err != nil {
		return nil, err
	}

	// 计算精确距离并排序（这里简化处理）
	var responses []dto.LocationResponse
	for _, location := range locations {
		distance := calculateDistance(latitude, longitude, location.Latitude, location.Longitude)
		if distance <= float64(radius) {
			responses = append(responses, s.convertToLocationResponse(&location))
		}
	}

	return &dto.LocationListResponse{
		List:     responses,
		Total:    int64(len(responses)),
		Page:     1,
		PageSize: len(responses),
	}, nil
}

// ValidateAddress 验证地址信息
func (s *LocationService) ValidateAddress(ctx context.Context, address string) (*dto.AddressValidationResponse, error) {
	// 这里应该调用地图API进行地址验证
	// 为简化实现，返回模拟数据

	// 模拟地址验证
	response := &dto.AddressValidationResponse{
		Valid:     true,
		Latitude:  31.2304, // 上海示例坐标
		Longitude: 121.4737,
		Formatted: "上海市浦东新区" + address,
	}

	// 实际应用中，这里应该调用高德地图、百度地图等API
	// response, err := mapService.Geocode(address)
	// if err != nil {
	//     return nil, err
	// }

	return response, nil
}

// convertToLocationResponse 转换为响应格式
func (s *LocationService) convertToLocationResponse(location *model.Location) dto.LocationResponse {
	return dto.LocationResponse{
		ID:        location.ID,
		Name:      location.Name,
		Type:      dto.LocationType(location.Type),
		Address:   location.Address,
		Latitude:  location.Latitude,
		Longitude: location.Longitude,
		Radius:    location.Radius,
		IsDefault: location.IsDefault,
		CreatedAt: location.CreatedAt,
		UpdatedAt: location.UpdatedAt,
	}
}

// calculateDistance 计算两点间的距离（简化版，使用Haversine公式）
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000 // 地球半径（米）

	lat1Rad := lat1 * math.Pi / 180.0
	lat2Rad := lat2 * math.Pi / 180.0
	latDelta := (lat2 - lat1) * math.Pi / 180.0
	lonDelta := (lon2 - lon1) * math.Pi / 180.0

	a := math.Sin(latDelta/2)*math.Sin(latDelta/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(lonDelta/2)*math.Sin(lonDelta/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}
