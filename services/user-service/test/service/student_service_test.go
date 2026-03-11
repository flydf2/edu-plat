package service

import (
	"context"
	"errors"
	"testing"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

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

func (m *MockStudentRepository) List(ctx context.Context, page, pageSize int, name string, grade string) ([]*model.StudentProfile, int64, error) {
	args := m.Called(ctx, page, pageSize, name, grade)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.StudentProfile), args.Get(1).(int64), args.Error(2)
}

func (m *MockStudentRepository) ListByTeacherID(ctx context.Context, teacherUserID int64, page, pageSize int) ([]*model.StudentProfile, int64, error) {
	args := m.Called(ctx, teacherUserID, page, pageSize)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.StudentProfile), args.Get(1).(int64), args.Error(2)
}

// MockUserRepositoryForStudent 是用户仓库的模拟实现
type MockUserRepositoryForStudent struct {
	mock.Mock
}

func (m *MockUserRepositoryForStudent) GetByID(ctx context.Context, id int64) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepositoryForStudent) Update(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepositoryForStudent) Create(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepositoryForStudent) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepositoryForStudent) List(ctx context.Context, page, pageSize int, role, status string, excludeIDs []int64) ([]*model.User, int64, error) {
	args := m.Called(ctx, page, pageSize, role, status, excludeIDs)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.User), args.Get(1).(int64), args.Error(2)
}

func (m *MockUserRepositoryForStudent) VerifyPassword(ctx context.Context, userID int64, password string) (bool, error) {
	args := m.Called(ctx, userID, password)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepositoryForStudent) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepositoryForStudent) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

// TestGetStudentProfile 测试获取学生详情
func TestGetStudentProfile(t *testing.T) {
	// 创建模拟仓库
	mockStudentRepo := new(MockStudentRepository)
	mockUserRepo := new(MockUserRepositoryForStudent)

	// 创建服务
	svc := service.NewStudentService(mockStudentRepo, mockUserRepo)

	// 测试用例
	testCases := []struct {
		name          string
		userID        int64
		expectedError error
		setupMocks    func()
	}{{
		name:   "成功获取学生详情",
		userID: 1,
		setupMocks: func() {
			// 模拟用户存在且是学生角色
			mockUserRepo.On("GetByID", mock.Anything, int64(1)).Return(&model.User{
				ID:   1,
				Role: "student",
			}, nil)

			// 模拟学生资料存在
			mockStudentRepo.On("GetByUserID", mock.Anything, int64(1)).Return(&model.StudentProfile{
				ID:     1,
				UserID: 1,
			}, nil)
		},
	}, {
		name:          "用户不存在",
		userID:        2,
		expectedError: errors.New("用户不存在"),
		setupMocks: func() {
			// 模拟用户不存在
			mockUserRepo.On("GetByID", mock.Anything, int64(2)).Return(nil, errors.New("用户不存在"))
			mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)
			mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)
		},
	}, {
		name:          "用户不是学生角色",
		userID:        3,
		expectedError: errors.New("用户不是学生角色"),
		setupMocks: func() {
			// 模拟用户存在但不是学生角色
			mockUserRepo.On("GetByID", mock.Anything, int64(3)).Return(&model.User{
				ID:   3,
				Role: "teacher",
			}, nil)
			mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)
			mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)
		},
	}, {
		name:          "学生资料不存在",
		userID:        4,
		expectedError: errors.New("学生资料不存在"),
		setupMocks: func() {
			// 模拟用户存在且是学生角色
			mockUserRepo.On("GetByID", mock.Anything, int64(4)).Return(&model.User{
				ID:   4,
				Role: "student",
			}, nil)

			// 模拟学生资料不存在
			mockStudentRepo.On("GetByUserID", mock.Anything, int64(4)).Return(nil, errors.New("学生资料不存在"))
			mockStudentRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.StudentProfile")).Return(nil)
			mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)
			mockStudentRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.StudentProfile")).Return(nil)
			mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)
		},
	},
	}

	// 执行测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 设置模拟
			tc.setupMocks()

			// 调用服务方法
			profile, err := svc.GetStudentProfile(context.Background(), tc.userID)

			// 验证结果
			if tc.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tc.expectedError.Error(), err.Error())
				assert.Nil(t, profile)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, profile)
				assert.Equal(t, tc.userID, profile.UserID)
			}

			// 验证模拟方法被调用
			mockStudentRepo.AssertExpectations(t)
			mockUserRepo.AssertExpectations(t)
		})
	}
}

// TestUpdateStudentProfile 测试更新学生资料
func TestUpdateStudentProfile(t *testing.T) {
	// 创建模拟仓库
	mockStudentRepo := new(MockStudentRepository)
	mockUserRepo := new(MockUserRepositoryForStudent)

	// 创建服务
	svc := service.NewStudentService(mockStudentRepo, mockUserRepo)

	// 测试用例
	type updateStudentProfileTestCase struct {
		name          string
		userID        int64
		userName      string
		age           int
		profileData   *model.StudentProfile
		avatarURL     string
		bio           string
		expectedError error
		setupMocks    func()
	}

	testCases := []updateStudentProfileTestCase{{
		name:     "成功更新学生资料",
		userID:   1,
		userName: "张三",
		age:      18,
		profileData: &model.StudentProfile{
			UserID: 1,
			Grade:  "大一",
		},
		avatarURL: "https://example.com/avatar1.jpg",
		bio:       "我是一名大学生。",
		setupMocks: func() {
			// 模拟用户存在且是学生角色
			mockUserRepo.On("GetByID", mock.Anything, int64(1)).Return(&model.User{
				ID:   1,
				Role: "student",
			}, nil)

			// 模拟学生资料存在
			mockStudentRepo.On("GetByUserID", mock.Anything, int64(1)).Return(&model.StudentProfile{
				ID:     1,
				UserID: 1,
			}, nil)

			// 模拟更新成功
			mockStudentRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.StudentProfile")).Return(nil)
			mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)
		},
	}, {
		name:     "用户不存在",
		userID:   2,
		userName: "",
		age:      0,
		profileData: &model.StudentProfile{
			UserID: 2,
		},
		avatarURL:     "",
		bio:           "",
		expectedError: errors.New("用户不存在"),
		setupMocks: func() {
			// 模拟用户不存在
			mockUserRepo.On("GetByID", mock.Anything, int64(2)).Return(nil, errors.New("用户不存在"))
		},
	}, {
		name:     "用户不是学生角色",
		userID:   3,
		userName: "李四",
		age:      30,
		profileData: &model.StudentProfile{
			UserID: 3,
		},
		avatarURL:     "https://example.com/avatar3.jpg",
		bio:           "我是一名老师。",
		expectedError: errors.New("用户不是学生角色"),
		setupMocks: func() {
			// 模拟用户存在但不是学生角色
			mockUserRepo.On("GetByID", mock.Anything, int64(3)).Return(&model.User{
				ID:   3,
				Role: "teacher",
			}, nil)
		},
	}, {
		name:     "学生资料不存在，创建新资料",
		userID:   4,
		userName: "王五",
		age:      17,
		profileData: &model.StudentProfile{
			UserID: 4,
			Grade:  "高二",
		},
		avatarURL: "https://example.com/avatar4.jpg",
		bio:       "我是一名新生。",
		setupMocks: func() {
			// 模拟用户存在且是学生角色
			mockUserRepo.On("GetByID", mock.Anything, int64(4)).Return(&model.User{
				ID:   4,
				Role: "student",
			}, nil)

			// 模拟学生资料不存在
			mockStudentRepo.On("GetByUserID", mock.Anything, int64(4)).Return(nil, errors.New("学生资料不存在"))

			// 模拟创建学生资料
			mockStudentRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.StudentProfile")).Return(nil)
			mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)
		},
	}, {
		name:     "学生资料不存在，创建新资料",
		userID:   5,
		userName: "赵六",
		age:      16,
		profileData: &model.StudentProfile{
			UserID: 5,
			Grade:  "高一",
		},
		avatarURL: "https://example.com/avatar5.jpg",
		bio:       "我是一名高一新生。",
		setupMocks: func() {
			// 模拟用户存在且是学生角色
			mockUserRepo.On("GetByID", mock.Anything, int64(5)).Return(&model.User{
				ID:   5,
				Role: "student",
			}, nil)

			// 模拟学生资料不存在
			mockStudentRepo.On("GetByUserID", mock.Anything, int64(5)).Return(nil, errors.New("学生资料不存在"))

			// 模拟创建学生资料
			mockStudentRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.StudentProfile")).Return(nil)
			mockUserRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil)
		},
	},
	}

	// 执行测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 设置模拟
			tc.setupMocks()

			// 调用服务方法
			profile, err := svc.UpdateStudentProfile(
				context.Background(),
				tc.userID,
				tc.userName,
				tc.age,
				tc.profileData.Grade,
				tc.profileData.School,
				tc.profileData.LearningSubjects,
				tc.avatarURL,
				tc.bio,
			)
			_ = profile // 避免未使用变量错误

			// 验证结果
			if tc.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tc.expectedError.Error(), err.Error())
			} else {
				assert.NoError(t, err)
			}

			// 验证模拟方法被调用
			mockStudentRepo.AssertExpectations(t)
			mockUserRepo.AssertExpectations(t)
		})
	}
}

// TestListStudents 测试列出学生
func TestListStudents(t *testing.T) {
	// 创建模拟仓库
	mockStudentRepo := new(MockStudentRepository)
	mockUserRepo := new(MockUserRepositoryForStudent)

	// 创建服务
	svc := service.NewStudentService(mockStudentRepo, mockUserRepo)

	// 测试数据
	students := []*model.StudentProfile{
		{ID: 1, UserID: 1},
		{ID: 2, UserID: 2},
	}

	// 设置模拟行为
	mockStudentRepo.On("List", mock.Anything, 1, 10, "", "").Return(students, int64(2), nil)
	mockStudentRepo.On("List", mock.Anything, 1, 10, "大一", "").Return(students[:1], int64(1), nil)
	mockStudentRepo.On("List", mock.Anything, 1, 10, "", "数学").Return(students[:1], int64(1), nil)

	// 测试用例
	testCases := []struct {
		name          string
		page          int
		pageSize      int
		nameQuery     string
		gradeQuery    string
		subjectQuery  string
		expectedCount int
		expectedTotal int64
	}{{
		name:          "获取所有学生",
		page:          1,
		pageSize:      10,
		expectedCount: 2,
		expectedTotal: 2,
	}, {
		name:          "按姓名搜索",
		page:          1,
		pageSize:      10,
		nameQuery:     "张",
		expectedCount: 1,
		expectedTotal: 1,
	}, {
		name:          "按年级搜索",
		page:          1,
		pageSize:      10,
		gradeQuery:    "大一",
		expectedCount: 1,
		expectedTotal: 1,
	},
	}

	// 执行测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 调用服务方法
			result, total, err := svc.ListStudents(context.Background(), tc.page, tc.pageSize, tc.nameQuery, 0, tc.gradeQuery, tc.subjectQuery)

			// 验证结果
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedCount, len(result))
			assert.Equal(t, tc.expectedTotal, total)

			// 验证模拟方法被调用
			mockStudentRepo.AssertExpectations(t)
		})
	}
}

// TestListStudentsByTeacherID 测试根据老师ID获取学生列表
func TestListStudentsByTeacherID(t *testing.T) {
	// 创建模拟仓库
	mockStudentRepo := new(MockStudentRepository)
	mockUserRepo := new(MockUserRepositoryForStudent)

	// 创建服务
	svc := service.NewStudentService(mockStudentRepo, mockUserRepo)

	// 测试数据
	students := []*model.StudentProfile{
		{ID: 1, UserID: 1, Grade: "高一"},
		{ID: 2, UserID: 2, Grade: "高二"},
	}

	// 测试用例
	testCases := []struct {
		name          string
		teacherID     int64
		page          int
		pageSize      int
		expectedError error
		setupMocks    func()
	}{
		{
			name:      "成功获取老师的学生列表",
			teacherID: 1,
			page:      1,
			pageSize:  10,
			setupMocks: func() {
				// 模拟老师用户存在且是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(1)).Return(&model.User{
					ID:   1,
					Role: "teacher",
				}, nil)

				// 模拟获取学生列表成功
				mockStudentRepo.On("ListByTeacherID", mock.Anything, int64(1), 1, 10).Return(students, int64(2), nil)
			},
		},
		{
			name:          "老师用户不存在",
			teacherID:     2,
			page:          1,
			pageSize:      10,
			expectedError: errors.New("老师用户不存在"),
			setupMocks: func() {
				// 模拟老师用户不存在
				mockUserRepo.On("GetByID", mock.Anything, int64(2)).Return(nil, errors.New("老师用户不存在"))
			},
		},
		{
			name:          "用户不是老师角色",
			teacherID:     3,
			page:          1,
			pageSize:      10,
			expectedError: errors.New("只有老师角色可以查看关联学生"),
			setupMocks: func() {
				// 模拟用户存在但不是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(3)).Return(&model.User{
					ID:   3,
					Role: "student",
				}, nil)
			},
		},
	}

	// 执行测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 设置模拟
			tc.setupMocks()

			// 调用服务方法
			result, total, err := svc.ListStudentsByTeacherID(context.Background(), tc.teacherID, tc.page, tc.pageSize)

			// 验证结果
			if tc.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tc.expectedError.Error(), err.Error())
				assert.Nil(t, result)
				assert.Equal(t, int64(0), total)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, len(students), len(result))
				assert.Equal(t, int64(2), total)
			}

			// 验证模拟方法被调用
			mockStudentRepo.AssertExpectations(t)
			mockUserRepo.AssertExpectations(t)
		})
	}
}
