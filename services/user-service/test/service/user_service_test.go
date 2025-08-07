package service

import (
	"context"
	"testing"
	"time"

	"service-edt-plat/services/user-service/internal/model"
	"service-edt-plat/services/user-service/internal/repository"
	"service-edt-plat/services/user-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

// MockUserRepository 是用户仓库的模拟实现
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, page, pageSize int, role, status string) ([]*model.User, int64, error) {
	args := m.Called(ctx, page, pageSize, role, status)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.User), args.Get(1).(int64), args.Error(2)
}

func (m *MockUserRepository) VerifyPassword(ctx context.Context, userID int64, password string) (bool, error) {
	args := m.Called(ctx, userID, password)
	return args.Bool(0), args.Error(1)
}

// MockTeacherRepository 是教师仓库的模拟实现
type MockTeacherRepository struct {
	mock.Mock
}

func (m *MockTeacherRepository) Create(ctx context.Context, profile *model.TeacherProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

func (m *MockTeacherRepository) GetByUserID(ctx context.Context, userID int64) (*model.TeacherProfile, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.TeacherProfile), args.Error(1)
}

func (m *MockTeacherRepository) GetByID(ctx context.Context, id int64) (*model.TeacherProfile, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.TeacherProfile), args.Error(1)
}

func (m *MockTeacherRepository) Update(ctx context.Context, profile *model.TeacherProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

func (m *MockTeacherRepository) List(ctx context.Context, page, pageSize int, subjects []string, location string, minRating, maxHourlyRate float64) ([]*model.TeacherProfile, int64, error) {
	args := m.Called(ctx, page, pageSize, subjects, location, minRating, maxHourlyRate)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.TeacherProfile), args.Get(1).(int64), args.Error(2)
}

func (m *MockTeacherRepository) UpdateVerificationStatus(ctx context.Context, userID int64, status string) error {
	args := m.Called(ctx, userID, status)
	return args.Error(0)
}

// MockStudentRepository 是学生仓库的模拟实现
type MockStudentRepository struct {
	mock.Mock
}

func (m *MockStudentRepository) Create(ctx context.Context, profile *model.StudentProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

func (m *MockStudentRepository) GetByUserID(ctx context.Context, userID int64) (*model.StudentProfile, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.StudentProfile), args.Error(1)
}

func (m *MockStudentRepository) Update(ctx context.Context, profile *model.StudentProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

func (m *MockStudentRepository) List(ctx context.Context, page, pageSize int, grade, location string) ([]*model.StudentProfile, int64, error) {
	args := m.Called(ctx, page, pageSize, grade, location)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.StudentProfile), args.Get(1).(int64), args.Error(2)
}

func TestUserService_Register(t *testing.T) {
	// 创建模拟仓库
	userRepo := new(MockUserRepository)
	teacherRepo := new(MockTeacherRepository)
	studentRepo := new(MockStudentRepository)

	// 设置模拟行为
	userRepo.On("GetByUsername", mock.Anything, "testuser").Return(nil, assert.AnError)
	userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(nil, assert.AnError)
	userRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)
	
	// 设置学生角色的模拟行为
	studentRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.StudentProfile")).Return(nil)

	// 设置教师角色的模拟行为 (用于其他测试场景)
	teacherRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.TeacherProfile")).Return(nil)

	// 创建服务
	svc := service.NewUserService(nil, userRepo, teacherRepo, studentRepo, nil)

	// 测试注册
	user, err := svc.Register(context.Background(), "testuser", "test@example.com", "password123", "13800138000", "student")

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "testuser", user.Username)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "student", user.Role)
	
	// 验证密码哈希
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("password123"))
	assert.NoError(t, err)

	// 验证模拟方法被调用
	userRepo.AssertExpectations(t)
	studentRepo.AssertExpectations(t)
}

func TestUserService_Register_UsernameExists(t *testing.T) {
	// 创建模拟仓库
	userRepo := new(MockUserRepository)
	teacherRepo := new(MockTeacherRepository)
	studentRepo := new(MockStudentRepository)

	// 设置模拟行为 - 用户名已存在
	existingUser := &model.User{ID: 1, Username: "testuser"}
	userRepo.On("GetByUsername", mock.Anything, "testuser").Return(existingUser, nil)

	// 创建服务
	svc := service.NewUserService(nil, userRepo, teacherRepo, studentRepo, nil)

	// 测试注册 - 预期失败
	user, err := svc.Register(context.Background(), "testuser", "test@example.com", "password123", "13800138000", "student")

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, "用户名已存在", err.Error())

	// 验证模拟方法被调用
	userRepo.AssertExpectations(t)
}

func TestUserService_Register_EmailExists(t *testing.T) {
	// 创建模拟仓库
	userRepo := new(MockUserRepository)
	teacherRepo := new(MockTeacherRepository)
	studentRepo := new(MockStudentRepository)

	// 设置模拟行为 - 邮箱已存在
	userRepo.On("GetByUsername", mock.Anything, "testuser").Return(nil, assert.AnError)
	existingEmailUser := &model.User{ID: 1, Email: "test@example.com"}
	userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(existingEmailUser, nil)

	// 创建服务
	svc := service.NewUserService(nil, userRepo, teacherRepo, studentRepo, nil)

	// 测试注册 - 预期失败
	user, err := svc.Register(context.Background(), "testuser", "test@example.com", "password123", "13800138000", "student")

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, "邮箱已被注册", err.Error())

	// 验证模拟方法被调用
	userRepo.AssertExpectations(t)
}

func TestUserService_Login(t *testing.T) {
	// 创建模拟仓库
	userRepo := new(MockUserRepository)
	teacherRepo := new(MockTeacherRepository)
	studentRepo := new(MockStudentRepository)

	// 创建测试用户
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &model.User{
		ID:           1,
		Username:     "testuser",
		PasswordHash: string(passwordHash),
		Role:         "student",
	}

	// 设置模拟行为
	userRepo.On("GetByUsername", mock.Anything, "testuser").Return(user, nil)
	userRepo.On("VerifyPassword", mock.Anything, int64(1), "password123").Return(true, nil)

	// 创建服务
	svc := service.NewUserService(nil, userRepo, teacherRepo, studentRepo, nil)

	// 测试登录
	loggedInUser, token, err := svc.Login(context.Background(), "testuser", "password123")

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, loggedInUser)
	assert.Equal(t, user.ID, loggedInUser.ID)
	assert.NotEmpty(t, token)

	// 验证模拟方法被调用
	userRepo.AssertExpectations(t)
}

func TestUserService_GetUserInfo(t *testing.T) {
	// 创建模拟仓库
	userRepo := new(MockUserRepository)
	teacherRepo := new(MockTeacherRepository)
	studentRepo := new(MockStudentRepository)

	// 创建测试用户
	user := &model.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
	}

	// 设置模拟行为
	userRepo.On("GetByID", mock.Anything, int64(1)).Return(user, nil)

	// 创建服务
	svc := service.NewUserService(nil, userRepo, teacherRepo, studentRepo, nil)

	// 测试获取用户信息
	retrievedUser, err := svc.GetUserInfo(context.Background(), 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, retrievedUser)
	assert.Equal(t, user.ID, retrievedUser.ID)
	assert.Equal(t, user.Username, retrievedUser.Username)
	assert.Equal(t, user.Email, retrievedUser.Email)

	// 验证模拟方法被调用
	userRepo.AssertExpectations(t)
}

func TestUserService_UpdateUserInfo(t *testing.T) {
	// 创建模拟仓库
	userRepo := new(MockUserRepository)
	teacherRepo := new(MockTeacherRepository)
	studentRepo := new(MockStudentRepository)

	// 创建测试用户
	user := &model.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
	}

	// 设置模拟行为
	userRepo.On("GetByID", mock.Anything, int64(1)).Return(user, nil)
	userRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)

	// 创建服务
	svc := service.NewUserService(nil, userRepo, teacherRepo, studentRepo, nil)

	// 测试更新用户信息
	birthDate, _ := time.Parse("2006-01-02", "1990-01-01")
	updatedUser, err := svc.UpdateUserInfo(context.Background(), 1, "张三", "avatar.jpg", 1, birthDate)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, updatedUser)
	assert.Equal(t, "张三", updatedUser.RealName)
	assert.Equal(t, "avatar.jpg", updatedUser.AvatarURL)
	assert.Equal(t, 1, updatedUser.Gender)
	assert.Equal(t, birthDate, updatedUser.BirthDate)
	assert.Equal(t, user.ID, updatedUser.ID)
	assert.Equal(t, user.Username, updatedUser.Username)
	assert.Equal(t, user.Email, updatedUser.Email)

	// 验证模拟方法被调用
	userRepo.AssertExpectations(t)
}