package service

import (
	"errors"
	"math"

	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/repository"
	"github.com/rs/zerolog/log"
)

// institutionService 机构服务实现
type institutionService struct {
	repo repository.InstitutionRepository
}

// NewInstitutionService 创建机构服务实例
func NewInstitutionService(repo repository.InstitutionRepository) InstitutionService {
	return &institutionService{repo: repo}
}

// CreateInstitution 创建机构
func (s *institutionService) CreateInstitution(institution *model.Institution) (*model.Institution, error) {
	// 参数验证
	if institution.Name == "" {
		return nil, errors.New("机构名称不能为空")
	}
	if institution.Phone == "" {
		return nil, errors.New("联系电话不能为空")
	}
	if institution.Address == "" {
		return nil, errors.New("详细地址不能为空")
	}
	if institution.Description == "" {
		return nil, errors.New("机构简介不能为空")
	}
	if institution.BusinessLicense == "" {
		return nil, errors.New("请上传营业执照")
	}
	if institution.LegalPerson == "" {
		return nil, errors.New("法人姓名不能为空")
	}
	if institution.ContactPersonPhone == "" {
		return nil, errors.New("联系人电话不能为空")
	}
	if institution.CoverImage == "" {
		return nil, errors.New("请上传机构封面图片")
	}

	// 检查名称和电话是否已存在
	if s.repo.IsNameExists(institution.Name, 0) {
		return nil, errors.New("机构名称已存在")
	}
	if s.repo.IsPhoneExists(institution.Phone, 0) {
		return nil, errors.New("联系电话已存在")
	}

	// 创建机构
	err := s.repo.Create(institution)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create institution")
		return nil, errors.New("创建机构失败")
	}

	log.Info().Uint("id", institution.ID).Str("name", institution.Name).Msg("Institution created successfully")

	return institution, nil
}

// GetInstitutionByID 获取机构详情
func (s *institutionService) GetInstitutionByID(id uint) (*model.Institution, error) {
	institution, err := s.repo.GetByID(id)
	if err != nil {
		log.Error().Err(err).Uint("id", id).Msg("Failed to get institution by ID")
		return nil, errors.New("机构不存在")
	}

	return institution, nil
}

// GetInstitutionList 获取机构列表
func (s *institutionService) GetInstitutionList(params *model.InstitutionQueryParams) ([]model.Institution, int64, error) {
	// 设置默认分页参数
	if params.PageNum <= 0 {
		params.PageNum = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 10
	}

	institutions, total, err := s.repo.GetList(params)
	if err != nil {
		log.Error().Err(err).Interface("params", params).Msg("Failed to get institution list")
		return nil, 0, errors.New("获取机构列表失败")
	}

	return institutions, total, nil
}

// UpdateInstitution 更新机构
func (s *institutionService) UpdateInstitution(institution *model.Institution) (*model.Institution, error) {
	// 验证ID
	if institution.ID == 0 {
		return nil, errors.New("机构ID不能为空")
	}

	// 验证参数
	if institution.Name == "" {
		return nil, errors.New("机构名称不能为空")
	}
	if institution.Phone == "" {
		return nil, errors.New("联系电话不能为空")
	}
	if institution.Address == "" {
		return nil, errors.New("详细地址不能为空")
	}
	if institution.Description == "" {
		return nil, errors.New("机构简介不能为空")
	}
	if institution.BusinessLicense == "" {
		return nil, errors.New("请上传营业执照")
	}
	if institution.LegalPerson == "" {
		return nil, errors.New("法人姓名不能为空")
	}
	if institution.ContactPersonPhone == "" {
		return nil, errors.New("联系人电话不能为空")
	}
	if institution.CoverImage == "" {
		return nil, errors.New("请上传机构封面图片")
	}

	// 检查名称和电话是否已被其他机构使用
	if s.repo.IsNameExists(institution.Name, institution.ID) {
		return nil, errors.New("机构名称已存在")
	}
	if s.repo.IsPhoneExists(institution.Phone, institution.ID) {
		return nil, errors.New("联系电话已存在")
	}

	// 检查机构是否存在
	_, err := s.repo.GetByID(institution.ID)
	if err != nil {
		log.Error().Err(err).Uint("id", institution.ID).Msg("Institution not found")
		return nil, errors.New("机构不存在")
	}

	// 更新机构
	err = s.repo.Update(institution)
	if err != nil {
		log.Error().Err(err).Uint("id", institution.ID).Msg("Failed to update institution")
		return nil, errors.New("更新机构失败")
	}

	log.Info().Uint("id", institution.ID).Str("name", institution.Name).Msg("Institution updated successfully")

	return institution, nil
}

// DeleteInstitution 删除机构
func (s *institutionService) DeleteInstitution(id uint) error {
	// 检查机构是否存在
	existingInstitution, err := s.repo.GetByID(id)
	if err != nil {
		log.Error().Err(err).Uint("id", id).Msg("Institution not found")
		return errors.New("机构不存在")
	}

	// 执行删除
	err = s.repo.Delete(id)
	if err != nil {
		log.Error().Err(err).Uint("id", id).Msg("Failed to delete institution")
		return errors.New("删除机构失败")
	}

	log.Info().Uint("id", id).Str("name", existingInstitution.Name).Msg("Institution deleted successfully")

	return nil
}

// BatchDeleteInstitutions 批量删除机构
func (s *institutionService) BatchDeleteInstitutions(ids []uint) error {
	if len(ids) == 0 {
		return errors.New("请选择要删除的机构")
	}

	// 检查所有机构是否存在
	for _, id := range ids {
		_, err := s.repo.GetByID(id)
		if err != nil {
			log.Error().Err(err).Uint("id", id).Msg("Institution not found")
			return errors.New("部分机构不存在")
		}
	}

	// 执行批量删除
	err := s.repo.BatchDelete(ids)
	if err != nil {
		log.Error().Err(err).Interface("ids", ids).Msg("Failed to batch delete institutions")
		return errors.New("批量删除机构失败")
	}

	log.Info().Interface("ids", ids).Msg("Institutions batch deleted successfully")

	return nil
}

// UpdateInstitutionStatus 更新机构状态
func (s *institutionService) UpdateInstitutionStatus(ids []uint, status string) error {
	if len(ids) == 0 {
		return errors.New("请选择要更新的机构")
	}
	if status == "" {
		return errors.New("请指定状态")
	}

	// 检查所有机构是否存在
	for _, id := range ids {
		_, err := s.repo.GetByID(id)
		if err != nil {
			log.Error().Err(err).Uint("id", id).Msg("Institution not found")
			return errors.New("部分机构不存在")
		}
	}

	// 执行状态更新
	err := s.repo.UpdateStatus(ids, status)
	if err != nil {
		log.Error().Err(err).Interface("ids", ids).Str("status", status).Msg("Failed to update institution status")
		return errors.New("更新机构状态失败")
	}

	log.Info().Interface("ids", ids).Str("status", status).Msg("Institution status updated successfully")

	return nil
}

// UpdateInstitutionSortWeight 更新机构排序权重
func (s *institutionService) UpdateInstitutionSortWeight(id uint, sortWeight int) error {
	// 检查机构是否存在
	_, err := s.repo.GetByID(id)
	if err != nil {
		log.Error().Err(err).Uint("id", id).Msg("Institution not found")
		return errors.New("机构不存在")
	}

	// 验证排序权重
	if sortWeight < 0 || sortWeight > 100 {
		return errors.New("排序权重必须在0-100之间")
	}

	// 执行更新
	err = s.repo.UpdateSortWeight(id, sortWeight)
	if err != nil {
		log.Error().Err(err).Uint("id", id).Int("sortWeight", sortWeight).Msg("Failed to update institution sort weight")
		return errors.New("更新机构排序权重失败")
	}

	log.Info().Uint("id", id).Int("sortWeight", sortWeight).Msg("Institution sort weight updated successfully")

	return nil
}

// GetHotInstitutions 获取热门机构
func (s *institutionService) GetHotInstitutions(count int) ([]model.Institution, error) {
	if count <= 0 {
		count = 10
	}

	institutions, err := s.repo.GetHotInstitutions(count)
	if err != nil {
		log.Error().Err(err).Int("count", count).Msg("Failed to get hot institutions")
		return nil, errors.New("获取热门机构失败")
	}

	return institutions, nil
}

// GetRecommendedInstitutions 获取推荐机构
func (s *institutionService) GetRecommendedInstitutions(count int) ([]model.Institution, error) {
	if count <= 0 {
		count = 10
	}

	institutions, err := s.repo.GetRecommendedInstitutions(count)
	if err != nil {
		log.Error().Err(err).Int("count", count).Msg("Failed to get recommended institutions")
		return nil, errors.New("获取推荐机构失败")
	}

	return institutions, nil
}

// GetInstitutionStatistics 获取机构统计数据
func (s *institutionService) GetInstitutionStatistics() (map[string]int64, error) {
	statistics, err := s.repo.GetStatistics()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get institution statistics")
		return nil, errors.New("获取机构统计数据失败")
	}

	return statistics, nil
}

// GetNearbyInstitutions 获取附近机构
func (s *institutionService) GetNearbyInstitutions(latitude, longitude, radius float64) ([]model.Institution, error) {
	if radius <= 0 {
		radius = 1000 // 默认半径1公里
	}

	institutions, err := s.repo.GetNearbyInstitutions(latitude, longitude, radius)
	if err != nil {
		log.Error().Err(err).
			Float64("latitude", latitude).
			Float64("longitude", longitude).
			Float64("radius", radius).
			Msg("Failed to get nearby institutions")
		return nil, errors.New("获取附近机构失败")
	}

	// 为每个机构计算距离并添加距离字段
	for i := range institutions {
		// 简单的距离计算（欧几里得距离的近似）
		latDiff := (institutions[i].Latitude - latitude) * 111000 // 1度纬度约等于111km
		lngDiff := (institutions[i].Longitude - longitude) * 111000 * math.Cos(latitude*math.Pi/180)
		distance := math.Sqrt(latDiff*latDiff + lngDiff*lngDiff)
		
		// 设置距离字段
		institutions[i].Distance = distance
	}

	log.Info().
		Float64("latitude", latitude).
		Float64("longitude", longitude).
		Float64("radius", radius).
		Int("count", len(institutions)).
		Msg("Nearby institutions retrieved successfully")

	return institutions, nil
}
