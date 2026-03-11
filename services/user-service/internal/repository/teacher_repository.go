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
	// 添加学生到老师
	AddStudent(ctx context.Context, teacherUserID, studentUserID int64) error
	// 从老师移除学生
	RemoveStudent(ctx context.Context, teacherUserID, studentUserID int64) error
	// 更新关联状态
	UpdateStudentRelationStatus(ctx context.Context, teacherUserID, studentUserID int64, status string) error
	// 获取老师的学生ID列表
	GetStudentIDsByTeacherID(ctx context.Context, teacherUserID int64) ([]int64, error)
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

// AddStudent 添加学生到老师
func (r *teacherRepository) AddStudent(ctx context.Context, teacherUserID, studentUserID int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 检查老师是否存在
		var teacher model.User
		if err := tx.Where("id = ? AND role = ?", teacherUserID, "teacher").First(&teacher).Error; err != nil {
			return err
		}

		// 检查学生是否存在
		var student model.User
		if err := tx.Where("id = ? AND role = ?", studentUserID, "student").First(&student).Error; err != nil {
			return err
		}

		// 检查关联是否已存在
		var count int64
		tx.Model(&model.TeacherStudentRelation{}).Where("teacher_user_id = ? AND student_user_id = ?", teacherUserID, studentUserID).Count(&count)
		if count > 0 {
			return nil // 关联已存在，直接返回
		}

		// 创建关联关系
		relation := &model.TeacherStudentRelation{
			TeacherUserID: teacherUserID,
			StudentUserID: studentUserID,
			Status:        "active",
		}
		return tx.Create(relation).Error
	})
}

// RemoveStudent 从老师移除学生
func (r *teacherRepository) RemoveStudent(ctx context.Context, teacherUserID, studentUserID int64) error {
	return r.db.WithContext(ctx).Where("teacher_user_id = ? AND student_user_id = ?", teacherUserID, studentUserID).Delete(&model.TeacherStudentRelation{}).Error
}

// UpdateStudentRelationStatus 更新关联状态
func (r *teacherRepository) UpdateStudentRelationStatus(ctx context.Context, teacherUserID, studentUserID int64, status string) error {
	return r.db.WithContext(ctx).Model(&model.TeacherStudentRelation{}).Where("teacher_user_id = ? AND student_user_id = ?", teacherUserID, studentUserID).Update("status", status).Error
}

// GetStudentIDsByTeacherID 获取老师的学生ID列表
func (r *teacherRepository) GetStudentIDsByTeacherID(ctx context.Context, teacherUserID int64) ([]int64, error) {
	var relations []*model.TeacherStudentRelation
	err := r.db.WithContext(ctx).Where("teacher_user_id = ? AND status = ?", teacherUserID, "active").Find(&relations).Error
	if err != nil {
		return nil, err
	}

	studentIDs := make([]int64, len(relations))
	for i, relation := range relations {
		studentIDs[i] = relation.StudentUserID
	}

	return studentIDs, nil
}
