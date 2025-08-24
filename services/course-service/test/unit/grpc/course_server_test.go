package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/grpc/server"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// MockCourseService 是CourseService的模拟实现
type MockCourseService struct {
	mock.Mock
}

// CreateCourse 模拟创建课程方法
func (m *MockCourseService) CreateCourse(ctx context.Context, course *model.Course) error {
	args := m.Called(ctx, course)
	if args.Get(0) != nil {
		return args.Error(0)
	}
	// 设置模拟的ID
	course.ID = 1
	return nil
}

// GetCourseList 模拟获取课程列表方法
func (m *MockCourseService) GetCourseList(ctx context.Context, page, pageSize int, categoryID uint64) ([]*model.Course, int64, error) {
	args := m.Called(ctx, page, pageSize, categoryID)
	return args.Get(0).([]*model.Course), args.Get(1).(int64), args.Error(2)
}

// GetCourseByID 模拟获取课程详情方法
func (m *MockCourseService) GetCourseByID(ctx context.Context, id uint64) (*model.Course, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.Course), args.Error(1)
}

// UpdateCourseStatus 模拟更新课程状态方法
func (m *MockCourseService) UpdateCourseStatus(ctx context.Context, id uint64, status int) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

// EnrollCourse 模拟报名课程方法
func (m *MockCourseService) EnrollCourse(ctx context.Context, courseID, userID uint64) error {
	args := m.Called(ctx, courseID, userID)
	return args.Error(0)
}

// TestCreateCourse 测试创建课程gRPC方法
func TestCreateCourse(t *testing.T) {
	// 初始化模拟服务
	mockService := new(MockCourseService)
	server := &server.CourseServer{
		CourseService: mockService,
	}

	// 设置测试数据
	now := time.Now()
	req := &server.CreateCourseRequest{
		Title:         "测试课程",
		Description:   "这是一个测试课程",
		Price:         99.99,
		OriginalPrice: 199.99,
		CategoryId:    1,
		TeacherId:     1,
		Level:         "beginner",
		Duration:      3600,
		Status:        "draft",
		StartDate:     timestamppb.New(now),
		EndDate:       timestamppb.New(now.Add(30 * 24 * time.Hour)),
	}

	// 配置模拟服务的期望行为
	mockService.On("CreateCourse", mock.Anything, mock.AnythingOfType("*model.Course")).Return(nil)

	// 执行gRPC调用
	resp, err := server.CreateCourse(context.Background(), req)

	// 验证响应
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), resp.Id)
	assert.Equal(t, req.Title, resp.Title)

	// 验证模拟服务的方法是否被调用
	mockService.AssertExpectations(t)
}

// TestGetCourseList 测试获取课程列表gRPC方法
func TestGetCourseList(t *testing.T) {
	// 初始化模拟服务
	mockService := new(MockCourseService)
	server := &server.CourseServer{
		CourseService: mockService,
	}

	// 设置测试数据
	now := time.Now()
	courses := []*model.Course{
		{
			ID:          1,
			Title:       "测试课程1",
			Description: "这是测试课程1",
			Price:       99.99,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          2,
			Title:       "测试课程2",
			Description: "这是测试课程2",
			Price:       199.99,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}
	total := int64(2)

	// 配置模拟服务的期望行为
	mockService.On("GetCourseList", mock.Anything, 1, 10, mock.Anything).Return(courses, total, nil)

	// 执行gRPC调用
	resp, err := server.GetCourseList(context.Background(), &server.GetCourseListRequest{
		Page:     1,
		PageSize: 10,
		Filters:  map[string]string{},
	})

	// 验证响应
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, total, resp.Total)
	assert.Len(t, resp.Courses, len(courses))
	assert.Equal(t, courses[0].Title, resp.Courses[0].Title)
	assert.Equal(t, courses[1].Title, resp.Courses[1].Title)

	// 验证模拟服务的方法是否被调用
	mockService.AssertExpectations(t)
}

// TestGetCourseByID 测试获取课程详情gRPC方法
func TestGetCourseByID(t *testing.T) {
	// 初始化模拟服务
	mockService := new(MockCourseService)
	server := &server.CourseServer{
		CourseService: mockService,
	}

	// 设置测试数据
	now := time.Now()
	courseID := int64(1)
	course := &model.Course{
		ID:          courseID,
		Title:       "测试课程",
		Description: "这是一个测试课程",
		Price:       99.99,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// 配置模拟服务的期望行为
	mockService.On("GetCourseByID", mock.Anything, courseID).Return(course, nil)

	// 执行gRPC调用
	resp, err := server.GetCourseByID(context.Background(), &server.GetCourseByIDRequest{
		Id: courseID,
	})

	// 验证响应
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, courseID, resp.Id)
	assert.Equal(t, course.Title, resp.Title)
	assert.Equal(t, course.Description, resp.Description)

	// 验证模拟服务的方法是否被调用
	mockService.AssertExpectations(t)
}

// 更多测试方法...
