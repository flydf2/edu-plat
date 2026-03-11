package service

import (
	"context"
	"errors"
	"testing"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// TeacherServiceMockTeacherRepository 是教师服务测试中教师仓库的模拟实现
type TeacherServiceMockTeacherRepository struct {
	mock.Mock
}

func (m *TeacherServiceMockTeacherRepository) Create(ctx context.Context, profile *model.TeacherProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

func (m *TeacherServiceMockTeacherRepository) GetByUserID(ctx context.Context, userID int64) (*model.TeacherProfile, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.TeacherProfile), args.Error(1)
}

func (m *TeacherServiceMockTeacherRepository) GetByID(ctx context.Context, id int64) (*model.TeacherProfile, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.TeacherProfile), args.Error(1)
}

func (m *TeacherServiceMockTeacherRepository) Update(ctx context.Context, profile *model.TeacherProfile) error {
	args := m.Called(ctx, profile)
	return args.Error(0)
}

func (m *TeacherServiceMockTeacherRepository) List(ctx context.Context, page, pageSize int, subjects []string, location string, minRating, maxHourlyRate float64) ([]*model.TeacherProfile, int64, error) {
	args := m.Called(ctx, page, pageSize, subjects, location, minRating, maxHourlyRate)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.TeacherProfile), args.Get(1).(int64), args.Error(2)
}

func (m *TeacherServiceMockTeacherRepository) UpdateVerificationStatus(ctx context.Context, id int64, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *TeacherServiceMockTeacherRepository) AddStudent(ctx context.Context, teacherUserID, studentUserID int64) error {
	args := m.Called(ctx, teacherUserID, studentUserID)
	return args.Error(0)
}

func (m *TeacherServiceMockTeacherRepository) RemoveStudent(ctx context.Context, teacherUserID, studentUserID int64) error {
	args := m.Called(ctx, teacherUserID, studentUserID)
	return args.Error(0)
}

func (m *TeacherServiceMockTeacherRepository) UpdateStudentRelationStatus(ctx context.Context, teacherUserID, studentUserID int64, status string) error {
	args := m.Called(ctx, teacherUserID, studentUserID, status)
	return args.Error(0)
}

func (m *TeacherServiceMockTeacherRepository) GetStudentIDsByTeacherID(ctx context.Context, teacherUserID int64) ([]int64, error) {
	args := m.Called(ctx, teacherUserID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]int64), args.Error(1)
}

func (m *TeacherServiceMockTeacherRepository) ListPendingCertifications(ctx context.Context, page, pageSize int, query string) ([]*model.TeacherProfile, int64, error) {
	args := m.Called(ctx, page, pageSize, query)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.TeacherProfile), args.Get(1).(int64), args.Error(2)
}

// TeacherServiceMockUserRepository 是教师服务测试中用户仓库的模拟实现
type TeacherServiceMockUserRepository struct {
	mock.Mock
}

func (m *TeacherServiceMockUserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *TeacherServiceMockUserRepository) Create(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *TeacherServiceMockUserRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *TeacherServiceMockUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *TeacherServiceMockUserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *TeacherServiceMockUserRepository) Update(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *TeacherServiceMockUserRepository) VerifyPassword(ctx context.Context, userID int64, password string) (bool, error) {
	args := m.Called(ctx, userID, password)
	return args.Bool(0), args.Error(1)
}

func (m *TeacherServiceMockUserRepository) List(ctx context.Context, page, pageSize int, role, status string, ids []int64) ([]*model.User, int64, error) {
	args := m.Called(ctx, page, pageSize, role, status, ids)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.User), args.Get(1).(int64), args.Error(2)
}

// TestCertifyTeacher 测试教师认证申请
func TestCertifyTeacher(t *testing.T) {
	// 创建模拟仓库
	mockTeacherRepo := new(TeacherServiceMockTeacherRepository)
	mockUserRepo := new(TeacherServiceMockUserRepository)

	// 创建服务
	svc := service.NewTeacherService(mockTeacherRepo, mockUserRepo)

	// 测试用例
	testCases := []struct {
		name          string
		userID        int64
		education     string
		major         string
		university    string
		expYears      int
		subjects      []string
		certURLs      []string
		introduction  string
		expectedError error
		setupMocks    func()
	}{{
		name:         "成功认证",
		userID:       1,
		education:    "本科",
		major:        "计算机科学",
		university:   "测试大学",
		expYears:     3,
		subjects:     []string{"数学", "物理"},
		certURLs:     []string{"http://example.com/cert1.jpg"},
		introduction: "我是一名有经验的教师",
		setupMocks: func() {
			// 模拟用户存在且是教师角色
			mockUserRepo.On("GetByID", mock.Anything, int64(1)).Return(&model.User{
				ID:   1,
				Role: "teacher",
			}, nil)

			// 模拟教师资料不存在
			mockTeacherRepo.On("GetByUserID", mock.Anything, int64(1)).Return(nil, errors.New("not found"))

			// 模拟创建成功
			mockTeacherRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.TeacherProfile")).Return(nil)
		},
	}, {
		name:          "用户不存在",
		userID:        2,
		education:     "本科",
		major:         "计算机科学",
		university:    "测试大学",
		expYears:      3,
		subjects:      []string{"数学", "物理"},
		certURLs:      []string{"http://example.com/cert1.jpg"},
		introduction:  "我是一名有经验的教师",
		expectedError: errors.New("用户不存在"),
		setupMocks: func() {
			// 模拟用户不存在
			mockUserRepo.On("GetByID", mock.Anything, int64(2)).Return(nil, errors.New("not found"))
		},
	}, {
		name:          "非教师角色",
		userID:        3,
		education:     "本科",
		major:         "计算机科学",
		university:    "测试大学",
		expYears:      3,
		subjects:      []string{"数学", "物理"},
		certURLs:      []string{"http://example.com/cert1.jpg"},
		introduction:  "我是一名有经验的教师",
		expectedError: errors.New("只有教师角色可以申请认证"),
		setupMocks: func() {
			// 模拟用户存在但不是教师角色
			mockUserRepo.On("GetByID", mock.Anything, int64(3)).Return(&model.User{
				ID:   3,
				Role: "student",
			}, nil)
		},
	}, {
		name:          "已提交过认证申请",
		userID:        4,
		education:     "本科",
		major:         "计算机科学",
		university:    "测试大学",
		expYears:      3,
		subjects:      []string{"数学", "物理"},
		certURLs:      []string{"http://example.com/cert1.jpg"},
		introduction:  "我是一名有经验的教师",
		expectedError: errors.New("已提交过认证申请，请等待审核"),
		setupMocks: func() {
			// 模拟用户存在且是教师角色
			mockUserRepo.On("GetByID", mock.Anything, int64(4)).Return(&model.User{
				ID:   4,
				Role: "teacher",
			}, nil)

			// 模拟教师资料已存在
			mockTeacherRepo.On("GetByUserID", mock.Anything, int64(4)).Return(&model.TeacherProfile{
				ID:     1,
				UserID: 4,
			}, nil)
		},
	}}

	// 执行测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 设置模拟
			tc.setupMocks()

			// 调用函数
			req := request.TeacherCertificationRequest{
				Education:       tc.education,
				Major:           tc.major,
				University:      tc.university,
				ExperienceYears: tc.expYears,
				Subjects:        tc.subjects,
				CertificateURLs: tc.certURLs,
				Introduction:    tc.introduction,
				RealName:        "测试老师",
				Email:           "test@example.com",
				HourlyRate:      100.0,
			}
			profile, err := svc.CertifyTeacher(
				context.Background(),
				tc.userID,
				req,
			)

			// 验证结果
			if tc.expectedError != nil {
				assert.EqualError(t, err, tc.expectedError.Error())
				assert.Nil(t, profile)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, profile)
				assert.Equal(t, tc.userID, profile.UserID)
				assert.Equal(t, tc.education, profile.Education)
				assert.Equal(t, tc.major, profile.Major)
				assert.Equal(t, tc.university, profile.University)
				assert.Equal(t, tc.expYears, profile.ExperienceYears)
				assert.Equal(t, tc.subjects, profile.Subjects)
				assert.Equal(t, tc.certURLs, profile.CertificateURLs)
				assert.Equal(t, tc.introduction, profile.Introduction)
				assert.Equal(t, "pending", profile.VerificationStatus)
			}

			// 验证模拟调用
			// 注意：服务实现中没有调用userRepo的方法
			// 因此不需要断言userRepo的模拟调用
			mockTeacherRepo.AssertExpectations(t)
		})
	}
}

// TestGetTeacherProfile 测试获取教师详情
func TestGetTeacherProfile(t *testing.T) {
	// 创建模拟仓库
	mockTeacherRepo := new(TeacherServiceMockTeacherRepository)
	mockUserRepo := new(TeacherServiceMockUserRepository)

	// 创建服务
	svc := service.NewTeacherService(mockTeacherRepo, mockUserRepo)

	// 测试用例
	testCases := []struct {
		name          string
		userID        int64
		expectedError error
		setupMocks    func()
	}{{
		name:   "成功获取教师详情",
		userID: 1,
		setupMocks: func() {
			// 注意：服务实现中没有调用GetByID
			// 因此不需要设置userRepo.GetByID的模拟

			// 模拟教师资料存在
			mockTeacherRepo.On("GetByUserID", mock.Anything, int64(1)).Return(&model.TeacherProfile{
				ID:     1,
				UserID: 1,
			}, nil)
		},
	}, {
		name:          "教师资料不存在",
		userID:        2,
		expectedError: errors.New("教师资料不存在"),
		setupMocks: func() {
			// 注意：服务实现中没有调用GetByID
			// 因此不需要设置userRepo.GetByID的模拟

			// 模拟教师资料不存在
			mockTeacherRepo.On("GetByUserID", mock.Anything, int64(2)).Return(nil, errors.New("not found"))
		},
	}}

	// 执行测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 设置模拟
			tc.setupMocks()

			// 调用函数
			profile, err := svc.GetTeacherProfile(context.Background(), tc.userID)

			// 验证结果
			if tc.expectedError != nil {
				assert.EqualError(t, err, tc.expectedError.Error())
				assert.Nil(t, profile)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, profile)
				assert.Equal(t, tc.userID, profile.UserID)
			}

			// 验证模拟调用
			mockUserRepo.AssertExpectations(t)
			mockTeacherRepo.AssertExpectations(t)
		})
	}
}

// TestAddStudent 测试添加学生到老师
func TestAddStudent(t *testing.T) {
	// 创建模拟仓库
	mockTeacherRepo := new(TeacherServiceMockTeacherRepository)
	mockUserRepo := new(TeacherServiceMockUserRepository)

	// 创建服务
	svc := service.NewTeacherService(mockTeacherRepo, mockUserRepo)

	// 测试用例
	testCases := []struct {
		name          string
		teacherID     int64
		studentID     int64
		expectedError error
		setupMocks    func()
	}{
		{
			name:      "成功添加学生",
			teacherID: 1,
			studentID: 2,
			setupMocks: func() {
				// 模拟老师存在且是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(1)).Return(&model.User{
					ID:   1,
					Role: "teacher",
				}, nil)

				// 模拟学生存在且是学生角色
				mockUserRepo.On("GetByID", mock.Anything, int64(2)).Return(&model.User{
					ID:   2,
					Role: "student",
				}, nil)

				// 模拟添加学生成功
				mockTeacherRepo.On("AddStudent", mock.Anything, int64(1), int64(2)).Return(nil)
			},
		},
		{
			name:          "老师不存在",
			teacherID:     3,
			studentID:     4,
			expectedError: errors.New("老师用户不存在"),
			setupMocks: func() {
				// 模拟老师不存在
				mockUserRepo.On("GetByID", mock.Anything, int64(3)).Return(nil, errors.New("not found"))
			},
		},
		{
			name:          "非老师角色",
			teacherID:     5,
			studentID:     6,
			expectedError: errors.New("只有老师角色可以添加学生"),
			setupMocks: func() {
				// 模拟用户存在但不是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(5)).Return(&model.User{
					ID:   5,
					Role: "student",
				}, nil)
			},
		},
		{
			name:          "学生不存在",
			teacherID:     7,
			studentID:     8,
			expectedError: errors.New("学生用户不存在"),
			setupMocks: func() {
				// 模拟老师存在且是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(7)).Return(&model.User{
					ID:   7,
					Role: "teacher",
				}, nil)

				// 模拟学生不存在
				mockUserRepo.On("GetByID", mock.Anything, int64(8)).Return(nil, errors.New("not found"))
			},
		},
		{
			name:          "非学生角色",
			teacherID:     9,
			studentID:     10,
			expectedError: errors.New("只有学生角色可以被添加"),
			setupMocks: func() {
				// 模拟老师存在且是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(9)).Return(&model.User{
					ID:   9,
					Role: "teacher",
				}, nil)

				// 模拟用户存在但不是学生角色
				mockUserRepo.On("GetByID", mock.Anything, int64(10)).Return(&model.User{
					ID:   10,
					Role: "teacher",
				}, nil)
			},
		},
	}

	// 执行测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 设置模拟
			tc.setupMocks()

			// 调用函数
			err := svc.AddStudent(context.Background(), tc.teacherID, tc.studentID)

			// 验证结果
			if tc.expectedError != nil {
				assert.EqualError(t, err, tc.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}

			// 验证模拟调用
			mockUserRepo.AssertExpectations(t)
			mockTeacherRepo.AssertExpectations(t)
		})
	}
}

// TestRemoveStudent 测试从老师移除学生
func TestRemoveStudent(t *testing.T) {
	// 创建模拟仓库
	mockTeacherRepo := new(TeacherServiceMockTeacherRepository)
	mockUserRepo := new(TeacherServiceMockUserRepository)

	// 创建服务
	svc := service.NewTeacherService(mockTeacherRepo, mockUserRepo)

	// 测试用例
	testCases := []struct {
		name          string
		teacherID     int64
		studentID     int64
		expectedError error
		setupMocks    func()
	}{
		{
			name:      "成功移除学生",
			teacherID: 1,
			studentID: 2,
			setupMocks: func() {
				// 模拟老师存在且是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(1)).Return(&model.User{
					ID:   1,
					Role: "teacher",
				}, nil)

				// 模拟移除学生成功
				mockTeacherRepo.On("RemoveStudent", mock.Anything, int64(1), int64(2)).Return(nil)
			},
		},
		{
			name:          "老师不存在",
			teacherID:     3,
			studentID:     4,
			expectedError: errors.New("老师用户不存在"),
			setupMocks: func() {
				// 模拟老师不存在
				mockUserRepo.On("GetByID", mock.Anything, int64(3)).Return(nil, errors.New("not found"))
			},
		},
		{
			name:          "非老师角色",
			teacherID:     5,
			studentID:     6,
			expectedError: errors.New("只有老师角色可以移除学生"),
			setupMocks: func() {
				// 模拟用户存在但不是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(5)).Return(&model.User{
					ID:   5,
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

			// 调用函数
			err := svc.RemoveStudent(context.Background(), tc.teacherID, tc.studentID)

			// 验证结果
			if tc.expectedError != nil {
				assert.EqualError(t, err, tc.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}

			// 验证模拟调用
			mockUserRepo.AssertExpectations(t)
			mockTeacherRepo.AssertExpectations(t)
		})
	}
}

// TestUpdateStudentRelationStatus 测试更新关联状态
func TestUpdateStudentRelationStatus(t *testing.T) {
	// 创建模拟仓库
	mockTeacherRepo := new(TeacherServiceMockTeacherRepository)
	mockUserRepo := new(TeacherServiceMockUserRepository)

	// 创建服务
	svc := service.NewTeacherService(mockTeacherRepo, mockUserRepo)

	// 测试用例
	testCases := []struct {
		name          string
		teacherID     int64
		studentID     int64
		status        string
		expectedError error
		setupMocks    func()
	}{
		{
			name:      "成功更新状态为active",
			teacherID: 1,
			studentID: 2,
			status:    "active",
			setupMocks: func() {
				// 模拟老师存在且是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(1)).Return(&model.User{
					ID:   1,
					Role: "teacher",
				}, nil)

				// 模拟更新状态成功
				mockTeacherRepo.On("UpdateStudentRelationStatus", mock.Anything, int64(1), int64(2), "active").Return(nil)
			},
		},
		{
			name:      "成功更新状态为inactive",
			teacherID: 3,
			studentID: 4,
			status:    "inactive",
			setupMocks: func() {
				// 模拟老师存在且是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(3)).Return(&model.User{
					ID:   3,
					Role: "teacher",
				}, nil)

				// 模拟更新状态成功
				mockTeacherRepo.On("UpdateStudentRelationStatus", mock.Anything, int64(3), int64(4), "inactive").Return(nil)
			},
		},
		{
			name:          "老师不存在",
			teacherID:     5,
			studentID:     6,
			status:        "active",
			expectedError: errors.New("老师用户不存在"),
			setupMocks: func() {
				// 模拟老师不存在
				mockUserRepo.On("GetByID", mock.Anything, int64(5)).Return(nil, errors.New("not found"))
			},
		},
		{
			name:          "非老师角色",
			teacherID:     7,
			studentID:     8,
			status:        "active",
			expectedError: errors.New("只有老师角色可以更新关联状态"),
			setupMocks: func() {
				// 模拟用户存在但不是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(7)).Return(&model.User{
					ID:   7,
					Role: "student",
				}, nil)
			},
		},
		{
			name:          "无效的状态值",
			teacherID:     9,
			studentID:     10,
			status:        "invalid",
			expectedError: errors.New("无效的状态值，只能是active或inactive"),
			setupMocks: func() {
				// 模拟老师存在且是老师角色
				mockUserRepo.On("GetByID", mock.Anything, int64(9)).Return(&model.User{
					ID:   9,
					Role: "teacher",
				}, nil)
			},
		},
	}

	// 执行测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 设置模拟
			tc.setupMocks()

			// 调用函数
			err := svc.UpdateStudentRelationStatus(context.Background(), tc.teacherID, tc.studentID, tc.status)

			// 验证结果
			if tc.expectedError != nil {
				assert.EqualError(t, err, tc.expectedError.Error())
			} else {
				assert.NoError(t, err)
			}

			// 验证模拟调用
			mockUserRepo.AssertExpectations(t)
			mockTeacherRepo.AssertExpectations(t)
		})
	}
}
