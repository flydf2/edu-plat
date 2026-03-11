package service

import (
	"github.com/edt-platform/service-edt-plat/services/etinstitu-service/internal/model"
)

// InstitutionService 机构服务接口定义
type InstitutionService interface {
	// 创建机构
	CreateInstitution(institution *model.Institution) (*model.Institution, error)
	// 获取机构详情
	GetInstitutionByID(id uint) (*model.Institution, error)
	// 获取机构列表
	GetInstitutionList(params *model.InstitutionQueryParams) ([]model.Institution, int64, error)
	// 更新机构
	UpdateInstitution(institution *model.Institution) (*model.Institution, error)
	// 删除机构
	DeleteInstitution(id uint) error
	// 批量删除机构
	BatchDeleteInstitutions(ids []uint) error
	// 更新机构状态
	UpdateInstitutionStatus(ids []uint, status string) error
	// 更新机构排序权重
	UpdateInstitutionSortWeight(id uint, sortWeight int) error
	// 获取热门机构
	GetHotInstitutions(count int) ([]model.Institution, error)
	// 获取推荐机构
	GetRecommendedInstitutions(count int) ([]model.Institution, error)
	// 获取机构统计数据
	GetInstitutionStatistics() (map[string]int64, error)
	// 获取附近机构
	GetNearbyInstitutions(latitude, longitude, radius float64) ([]model.Institution, error)
}
