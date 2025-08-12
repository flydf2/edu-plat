package service

import (
	"context"
	"errors"
	"time"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/repository"
	"github.com/go-redis/redis/v8"
	"golang.org/x/crypto/bcrypt"
)

// UserService 用户服务接口
type UserService interface {
	// 注册用户
	Register(ctx context.Context, username, email, password, phone string, role string) (*model.User, error)
	// 用户登录
	Login(ctx context.Context, username, password string) (*model.User, string, error)
	// 获取用户信息
	GetUserInfo(ctx context.Context, userID int64) (*model.User, error)
	// 更新用户信息
	UpdateUserInfo(ctx context.Context, userID int64, realName, avatarURL string, gender int, birthDate time.Time) (*model.User, error)
	// 上传头像
	UploadAvatar(ctx context.Context, userID int64, avatarURL string) (*model.User, error)
	// 用户列表
// 支持通过ids参数获取指定用户信息
ListUsers(ctx context.Context, page, pageSize int, role, status string, ids []int64) ([]*model.User, int64, error)
	// 删除用户
	DeleteUser(ctx context.Context, userID int64) error
}

// userService 实现UserService接口
type userService struct {
	userRepo    repository.UserRepository
	teacherRepo repository.TeacherRepository
	studentRepo repository.StudentRepository
	redisClient *redis.Client
	cfg         *config.Config
}

// NewUserService 创建用户服务实例
func NewUserService(cfg *config.Config, userRepo repository.UserRepository, teacherRepo repository.TeacherRepository, studentRepo repository.StudentRepository, redisClient *redis.Client) UserService {
	return &userService{
		userRepo:    userRepo,
		teacherRepo: teacherRepo,
		studentRepo: studentRepo,
		redisClient: redisClient,
		cfg:         cfg,
	}
}

// Register 注册用户
func (s *userService) Register(ctx context.Context, username, email, password, phone string, role string) (*model.User, error) {
	// 检查用户名是否已存在
	existingUser, err := s.userRepo.GetByUsername(ctx, username)
	if err == nil && existingUser != nil {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	existingEmailUser, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil && existingEmailUser != nil {
		return nil, errors.New("邮箱已被注册")
	}

	// 密码加密
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	defaultTime := time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)
	// 创建用户
	user := &model.User{
		Username:     username,
		Email:        email,
		Phone:        phone,
		PasswordHash: string(passwordHash),
		Role:         role,
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		BirthDate:    &defaultTime,
		Gender:       0,
		RealName:     "",
		AvatarURL:    "",
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Login 用户登录
func (s *userService) Login(ctx context.Context, username, password string) (*model.User, string, error) {
	// 获取用户
	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, "", errors.New("用户不存在")
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, "", errors.New("密码错误")
	}

	// 生成JWT token
	token, err := middleware.GenerateToken(s.cfg, user.ID, user.Username, user.Role)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

// GetUserInfo 获取用户信息
func (s *userService) GetUserInfo(ctx context.Context, userID int64) (*model.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

// UpdateUserInfo 更新用户信息
func (s *userService) UpdateUserInfo(ctx context.Context, userID int64, realName, avatarURL string, gender int, birthDate time.Time) (*model.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user.RealName = realName
	user.AvatarURL = avatarURL
	user.Gender = gender
	user.BirthDate = &birthDate

	err = s.userRepo.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// UploadAvatar 上传头像
func (s *userService) UploadAvatar(ctx context.Context, userID int64, avatarURL string) (*model.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user.AvatarURL = avatarURL

	err = s.userRepo.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// ListUsers 用户列表
func (s *userService) ListUsers(ctx context.Context, page, pageSize int, role, status string, ids []int64) ([]*model.User, int64, error) {
	return s.userRepo.List(ctx, page, pageSize, role, status, ids)
}

// DeleteUser 删除用户
func (s *userService) DeleteUser(ctx context.Context, userID int64) error {
	return s.userRepo.Delete(ctx, userID)
}
