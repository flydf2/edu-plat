package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"gorm.io/gorm"
)

// TeacherRepository 教师仓库接口
type TeacherRepository interface {
	// 创建教师详情
	Create(ctx context.Context, profile *model.TeacherProfile) error
	// 根据用户ID获取教师详情
	GetByUserID(ctx context.Context, userID int64) (*model.TeacherProfile, error)
	// 根据ID获取教师详情
	GetByID(ctx context.Context, id int64) (*model.TeacherProfile, error)
	// 更新教师详情
	Update(ctx context.Context, profile *model.TeacherProfile) error
	// 教师列表
	List(ctx context.Context, page, pageSize int, subjects []string, location string, minRating, maxHourlyRate float64) ([]*model.TeacherProfile, int64, error)
	// 更新教师认证状态
	UpdateVerificationStatus(ctx context.Context, userID int64, status string) error
	// 获取待审核教师认证申请列表
	ListPendingCertifications(ctx context.Context, page, pageSize int, query string) ([]*model.TeacherProfile, int64, error)
}

// teacherRepository 实现TeacherRepository接口

type teacherRepository struct {
	db *gorm.DB
}

// NewTeacherRepository 创建教师仓库实例
func NewTeacherRepository(db *gorm.DB) TeacherRepository {
	return &teacherRepository{db: db}
}

// Create 创建教师详情
func (r *teacherRepository) Create(ctx context.Context, profile *model.TeacherProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

// GetByUserID 根据用户ID获取教师详情
func (r *teacherRepository) GetByUserID(ctx context.Context, userID int64) (*model.TeacherProfile, error) {
	var profile model.TeacherProfile
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// GetByID 根据ID获取教师详情
func (r *teacherRepository) GetByID(ctx context.Context, id int64) (*model.TeacherProfile, error) {
	var profile model.TeacherProfile
	err := r.db.WithContext(ctx).First(&profile, id).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// Update 更新教师详情
func (r *teacherRepository) Update(ctx context.Context, profile *model.TeacherProfile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

// List 教师列表
func (r *teacherRepository) List(ctx context.Context, page, pageSize int, subjects []string, location string, minRating, maxHourlyRate float64) ([]*model.TeacherProfile, int64, error) {
	var profiles []*model.TeacherProfile
	query := r.db.WithContext(ctx)

	if len(subjects) > 0 {
		query = query.Where("JSON_CONTAINS(subjects, ?)", subjects)
	}
	if location != "" {
		query = query.Where("location LIKE ?", "%"+location+"%")
	}
	if minRating > 0 {
		query = query.Where("rating >= ?", minRating)
	}
	if maxHourlyRate > 0 {
		query = query.Where("hourly_rate <= ?", maxHourlyRate)
	}

	var total int64
	err := query.Model(&model.TeacherProfile{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&profiles).Error
	if err != nil {
		return nil, 0, err
	}

	return profiles, total, nil
}

// UpdateVerificationStatus 更新教师认证状态
func (r *teacherRepository) UpdateVerificationStatus(ctx context.Context, userID int64, status string) error {
	return r.db.WithContext(ctx).Model(&model.TeacherProfile{}).Where("user_id = ?", userID).Update("verification_status", status).Error
}

// ListPendingCertifications 获取待审核教师认证申请列表
func (r *teacherRepository) ListPendingCertifications(ctx context.Context, page, pageSize int, query string) ([]*model.TeacherProfile, int64, error) {
	var profiles []*model.TeacherProfile
	queryBuilder := r.db.WithContext(ctx).Where("verification_status = ?", "pending")

	// 添加搜索条件
	if query != "" {
		queryBuilder = queryBuilder.Where(
			"(real_name LIKE ? OR email LIKE ? OR phone LIKE ? OR university LIKE ? OR subject LIKE ?)",
			"%"+query+"%", "%"+query+"%", "%"+query+"%", "%"+query+"%", "%"+query+"%",
		)
	}

	// 计算总数
	var total int64
	err := queryBuilder.Model(&model.TeacherProfile{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	err = queryBuilder.Offset((page - 1) * pageSize).Limit(pageSize).Order("created_at DESC").Find(&profiles).Error
	if err != nil {
		return nil, 0, err
	}

	return profiles, total, nil
}
