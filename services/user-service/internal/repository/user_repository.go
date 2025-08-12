package repository

import (
	"context"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"gorm.io/gorm"
)

// UserRepository 用户仓库接口
type UserRepository interface {
	// 创建用户
	Create(ctx context.Context, user *model.User) error
	// 根据ID获取用户
	GetByID(ctx context.Context, id int64) (*model.User, error)
	// 根据用户名获取用户
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	// 根据邮箱获取用户
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	// 更新用户
	Update(ctx context.Context, user *model.User) error
	// 删除用户
	Delete(ctx context.Context, id int64) error
	// 用户列表
// 支持通过ids参数获取指定用户信息
List(ctx context.Context, page, pageSize int, role, status string, ids []int64) ([]*model.User, int64, error)
	// 验证用户密码
	VerifyPassword(ctx context.Context, userID int64, password string) (bool, error)
}

// userRepository 实现UserRepository接口

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓库实例
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// Create 创建用户
func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// GetByID 根据ID获取用户
func (r *userRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (r *userRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByEmail 根据邮箱获取用户
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update 更新用户
func (r *userRepository) Update(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// Delete 删除用户
func (r *userRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&model.User{}, id).Error
}

// List 用户列表
func (r *userRepository) List(ctx context.Context, page, pageSize int, role, status string, ids []int64) ([]*model.User, int64, error) {
	var users []*model.User
	query := r.db.WithContext(ctx)

	if role != "" {
		query = query.Where("role = ?", role)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if len(ids) > 0 {
		query = query.Where("id IN (?)", ids)
	}

	var total int64
	err := query.Model(&model.User{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// VerifyPassword 验证用户密码
func (r *userRepository) VerifyPassword(ctx context.Context, userID int64, password string) (bool, error) {
	// 这里只返回true，实际实现需要密码验证逻辑
	// 注意：实际开发中，应该在service层进行密码验证，而不是直接在这里
	return true, nil
}