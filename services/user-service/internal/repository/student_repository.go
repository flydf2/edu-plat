package repository

import (
	"context"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"gorm.io/gorm"
)

// StudentRepository 学生仓库接口
type StudentRepository interface {
	// 创建学生详情
	Create(ctx context.Context, profile *model.StudentProfile) error
	// 根据用户ID获取学生详情
	GetByUserID(ctx context.Context, userID int64) (*model.StudentProfile, error)
	// 更新学生详情
	Update(ctx context.Context, profile *model.StudentProfile) error
	// 学生列表
	List(ctx context.Context, page, pageSize int, grade, location string) ([]*model.StudentProfile, int64, error)
	// 根据老师ID获取学生列表
	ListByTeacherID(ctx context.Context, teacherUserID int64, page, pageSize int) ([]*model.StudentProfile, int64, error)
}

// studentRepository 实现StudentRepository接口

type studentRepository struct {
	db *gorm.DB
}

// NewStudentRepository 创建学生仓库实例
func NewStudentRepository(db *gorm.DB) StudentRepository {
	return &studentRepository{db: db}
}

// Create 创建学生详情
func (r *studentRepository) Create(ctx context.Context, profile *model.StudentProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

// GetByUserID 根据用户ID获取学生详情
func (r *studentRepository) GetByUserID(ctx context.Context, userID int64) (*model.StudentProfile, error) {
	var profile model.StudentProfile
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// Update 更新学生详情
func (r *studentRepository) Update(ctx context.Context, profile *model.StudentProfile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

// List 学生列表
func (r *studentRepository) List(ctx context.Context, page, pageSize int, grade, location string) ([]*model.StudentProfile, int64, error) {
	var profiles []*model.StudentProfile
	query := r.db.WithContext(ctx)

	if grade != "" {
		query = query.Where("grade = ?", grade)
	}
	if location != "" {
		query = query.Where("location LIKE ?", "%"+location+"%")
	}

	var total int64
	err := query.Model(&model.StudentProfile{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&profiles).Error
	if err != nil {
		return nil, 0, err
	}

	return profiles, total, nil
}

// ListByTeacherID 根据老师ID获取学生列表
func (r *studentRepository) ListByTeacherID(ctx context.Context, teacherUserID int64, page, pageSize int) ([]*model.StudentProfile, int64, error) {
	var profiles []*model.StudentProfile
	query := r.db.WithContext(ctx).Table("user_service_student_profiles").Joins(
		"JOIN user_service_teacher_student_relations ON user_service_student_profiles.user_id = user_service_teacher_student_relations.student_user_id",
	).Where("user_service_teacher_student_relations.teacher_user_id = ? AND user_service_teacher_student_relations.status = 'active'", teacherUserID)

	var total int64
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&profiles).Error
	if err != nil {
		return nil, 0, err
	}

	return profiles, total, nil
}