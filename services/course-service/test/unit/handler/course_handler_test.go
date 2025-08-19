package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"


	"github.com/edt-platform/service-edt-plat/services/course-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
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
func (m *MockCourseService) GetCourseList(ctx context.Context, page, pageSize int, filters map[string]interface{}) ([]*model.Course, int64, error) {
	args := m.Called(ctx, page, pageSize, filters)
	return args.Get(0).([]*model.Course), args.Get(1).(int64), args.Error(2)
}

// GetCourseByID 模拟获取课程详情方法
func (m *MockCourseService) GetCourseByID(ctx context.Context, id int64) (*model.Course, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.Course), args.Error(1)
}

// UpdateCourseStatus 模拟更新课程状态方法
func (m *MockCourseService) UpdateCourseStatus(ctx context.Context, courseID int64, status string) error {
	args := m.Called(ctx, courseID, status)
	return args.Error(0)
}

// EnrollCourse 模拟报名课程方法
func (m *MockCourseService) EnrollCourse(ctx context.Context, enrollment *model.Enrollment) error {
	args := m.Called(ctx, enrollment)
	return args.Error(0)
}

// CheckEnrollment 模拟检查报名方法
func (m *MockCourseService) CheckEnrollment(ctx context.Context, userID, courseID int64) (bool, error) {
	args := m.Called(ctx, userID, courseID)
	return args.Bool(0), args.Error(1)
}

// DeleteCourse 模拟删除课程方法
func (m *MockCourseService) DeleteCourse(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// GetChaptersByCourseID 模拟获取课程章节方法
func (m *MockCourseService) GetChaptersByCourseID(ctx context.Context, courseID int64) ([]*model.Chapter, error) {
	args := m.Called(ctx, courseID)
	return args.Get(0).([]*model.Chapter), args.Error(1)
}

// SearchCourses 模拟搜索课程方法
func (m *MockCourseService) SearchCourses(ctx context.Context, keyword string, page, pageSize int) ([]*model.Course, int64, error) {
	args := m.Called(ctx, keyword, page, pageSize)
	return args.Get(0).([]*model.Course), args.Get(1).(int64), args.Error(2)
}

// GetCoursesByDateRange 模拟按日期范围查询课程方法
func (m *MockCourseService) GetCoursesByDateRange(ctx context.Context, startDate, endDate string, page, pageSize int) ([]*model.Course, int64, error) {
	args := m.Called(ctx, startDate, endDate, page, pageSize)
	return args.Get(0).([]*model.Course), args.Get(1).(int64), args.Error(2)
}

// UpdateCourse 模拟更新课程方法
func (m *MockCourseService) UpdateCourse(ctx context.Context, course *model.Course) error {
	args := m.Called(ctx, course)
	return args.Error(0)
}

// GetLessonsByChapterID 模拟获取章节下的课时方法
func (m *MockCourseService) GetLessonsByChapterID(ctx context.Context, chapterID int64) ([]*model.Lesson, error) {
	args := m.Called(ctx, chapterID)
	return args.Get(0).([]*model.Lesson), args.Error(1)
}

// UnEnrollCourse 模拟取消报名课程方法
func (m *MockCourseService) UnEnrollCourse(ctx context.Context, userID, courseID int64) error {
	args := m.Called(ctx, userID, courseID)
	return args.Error(0)
}

// GetUserEnrollments 模拟获取学员已报名课程方法
func (m *MockCourseService) GetUserEnrollments(ctx context.Context, userID int64, page, pageSize int) ([]*model.Enrollment, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	return args.Get(0).([]*model.Enrollment), args.Get(1).(int64), args.Error(2)
}

// GetRecommendedCourses 模拟获取推荐课程方法
func (m *MockCourseService) GetRecommendedCourses(ctx context.Context, userID int64, page, pageSize int) ([]*model.Course, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	return args.Get(0).([]*model.Course), args.Get(1).(int64), args.Error(2)
}

// GetCourseStudents 模拟获取课程报名的学生用户信息方法
func (m *MockCourseService) GetCourseStudents(ctx context.Context, courseID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	args := m.Called(ctx, courseID, page, pageSize, filters)
	return args.Get(0).([]*model.Enrollment), args.Get(1).(int64), args.Error(2)
}

// GetTeacherCourseStudents 模拟获取指定老师所有课程的学生信息方法
func (m *MockCourseService) GetTeacherCourseStudents(ctx context.Context, teacherID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	args := m.Called(ctx, teacherID, page, pageSize, filters)
	return args.Get(0).([]*model.Enrollment), args.Get(1).(int64), args.Error(2)
}

// GetStudentEnrollments 模拟获取指定学生的所有报课信息方法
func (m *MockCourseService) GetStudentEnrollments(ctx context.Context, studentID int64, page, pageSize int, filters map[string]interface{}) ([]*model.Enrollment, int64, error) {
	args := m.Called(ctx, studentID, page, pageSize, filters)
	return args.Get(0).([]*model.Enrollment), args.Get(1).(int64), args.Error(2)
}

// GetLearningStats 模拟获取学生学习统计方法
func (m *MockCourseService) GetLearningStats(ctx context.Context, studentID int64) (map[string]interface{}, error) {
	args := m.Called(ctx, studentID)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

// GetStudentAverageScore 模拟获取学生平均成绩方法
func (m *MockCourseService) GetStudentAverageScore(ctx context.Context, studentID int64) (float64, error) {
	args := m.Called(ctx, studentID)
	return args.Get(0).(float64), args.Error(1)
}

// GetUpcomingClasses 模拟获取学生近期课程方法
func (m *MockCourseService) GetUpcomingClasses(ctx context.Context, studentID int64, page, pageSize int) ([]*model.Class, int64, error) {
	args := m.Called(ctx, studentID, page, pageSize)
	return args.Get(0).([]*model.Class), args.Get(1).(int64), args.Error(2)
}

// GetCourseProgress 模拟获取学生课程进度方法
func (m *MockCourseService) GetCourseProgress(ctx context.Context, studentID int64, page, pageSize int) ([]*model.CourseProgress, int64, error) {
	args := m.Called(ctx, studentID, page, pageSize)
	return args.Get(0).([]*model.CourseProgress), args.Get(1).(int64), args.Error(2)
}

// 其他方法的模拟实现...

// TestCreateCourse 测试创建课程接口
func TestCreateCourse(t *testing.T) {
	// 初始化模拟服务
	// 创建模拟服务
	mockService := new(MockCourseService)
	// 使用构造函数创建处理器
	handler := handler.NewCourseHandler(mockService)

	// 设置测试数据
	course := model.Course{
		Title:       "测试课程",
		Description: "这是一个测试课程",
		Price:       99.99,
		TeacherID:   1,
		CategoryID:  1,
	}

	// 配置模拟服务的期望行为
	mockService.On("CreateCourse", mock.Anything, &course).Return(nil)

	// 创建测试上下文和请求
	router := gin.Default()
	// 创建一个简单的配置用于测试，使用与生成token相同的密钥
	jwtConfig := &config.JWTConfig{Secret: "your-secret-key"}
	authMiddleware := middleware.NewAuthMiddleware(jwtConfig)
	handler.RegisterRoutes(router.Group("/api"), authMiddleware)

	// 创建请求体
	jsonData, _ := json.Marshal(course)
	req, _ := http.NewRequest("POST", "/api/courses", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	// 生成有效的JWT令牌
	userID := int64(1)
	// 使用与配置文件一致的secret
	jwtSecret := "your-secret-key"
	// 打印JWT Secret以调试
	fmt.Printf("JWT Secret: %s\n", jwtSecret)
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": "testuser",
		"user_type": 1,
		"exp":       time.Now().Add(time.Hour * 24).Unix(),
	}
	// 明确指定签名方法为v5版本
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		fmt.Printf("JWT生成错误: %v\n", err)
	}
	// 打印生成的令牌以调试
	fmt.Printf("生成的JWT令牌: %s\n", signedToken)

	// 测试令牌验证
	parsedToken, err := jwt.Parse(signedToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})
	if err != nil {
		fmt.Printf("JWT验证错误: %v\n", err)
	} else if !parsedToken.Valid {
		fmt.Println("JWT令牌无效")
	} else {
		fmt.Println("JWT令牌验证通过")
		// 打印解析后的claims
		if claims, ok := parsedToken.Claims.(jwt.MapClaims); ok {
			fmt.Printf("解析的claims: %v\n", claims)
		}
	}

	req.Header.Set("Authorization", "Bearer " + signedToken)

	// 创建自定义HTTP客户端，禁用重定向
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// 执行请求
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusCreated, w.Code)

	// 解析响应体
	var resp response.StandardResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// 验证响应内容
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)
	assert.NotNil(t, resp.Data)

	// 验证模拟服务的方法是否被调用
	mockService.AssertExpectations(t)
}

// TestGetCourseList 测试获取课程列表接口
func TestGetCourseList(t *testing.T) {
	// 初始化模拟服务
	// 创建模拟服务
	mockService := new(MockCourseService)
	// 使用构造函数创建处理器
	handler := handler.NewCourseHandler(mockService)

	// 设置测试数据
	courses := []*model.Course{
		{
			ID:          1,
			Title:       "测试课程1",
			Description: "这是测试课程1",
		},
		{
			ID:          2,
			Title:       "测试课程2",
			Description: "这是测试课程2",
		},
	}
	total := int64(2)

	// 配置模拟服务的期望行为
	filters := map[string]interface{}{"categoryID": mock.Anything}
	mockService.On("GetCourseList", mock.Anything, 1, 10, filters).Return(courses, total, nil)

	// 创建测试上下文和请求
	router := gin.Default()
	// 创建一个简单的配置用于测试
	jwtConfig := &config.JWTConfig{Secret: "test-secret"}
	authMiddleware := middleware.NewAuthMiddleware(jwtConfig)
	handler.RegisterRoutes(router.Group("/api"), authMiddleware)

	// 创建请求
	req, _ := http.NewRequest("GET", "/api/courses?page=1&pageSize=10", nil)

	// 执行请求
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应体
	var resp response.StandardResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// 验证响应内容
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)
	assert.NotNil(t, resp.Data)

	// 验证模拟服务的方法是否被调用
	mockService.AssertExpectations(t)
}

// TestGetCourseByID 测试获取课程详情接口
func TestGetCourseByID(t *testing.T) {
	// 初始化模拟服务
	// 创建模拟服务
	mockService := new(MockCourseService)
	// 使用构造函数创建处理器
	handler := handler.NewCourseHandler(mockService)

	// 设置测试数据
	courseID := int64(1)
	course := &model.Course{
		ID:          courseID,
		Title:       "测试课程",
		Description: "这是一个测试课程",
	}

	// 配置模拟服务的期望行为
	mockService.On("GetCourseByID", mock.Anything, courseID).Return(course, nil)

	// 创建测试上下文和请求
	router := gin.Default()
	// 创建一个简单的配置用于测试
	jwtConfig := &config.JWTConfig{Secret: "test-secret"}
	authMiddleware := middleware.NewAuthMiddleware(jwtConfig)
	handler.RegisterRoutes(router.Group("/api"), authMiddleware)

	// 创建请求
	req, _ := http.NewRequest("GET", "/api/courses/"+strconv.FormatInt(courseID, 10), nil)

	// 执行请求
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应体
	var resp response.StandardResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// 验证响应内容
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)
	assert.NotNil(t, resp.Data)

	// 验证模拟服务的方法是否被调用
	mockService.AssertExpectations(t)
}

// TestEnrollCourse 测试报名课程接口
func TestEnrollCourse(t *testing.T) {
	// 初始化模拟服务
	// 创建模拟服务
	mockService := new(MockCourseService)
	// 使用构造函数创建处理器
	handler := handler.NewCourseHandler(mockService)

	// 设置测试数据
	courseID := int64(1)
	userID := int64(1)
	enrollment := &model.Enrollment{
		CourseID: courseID,
		UserID:   userID,
	}

	// 配置模拟服务的期望行为
	mockService.On("EnrollCourse", mock.Anything, enrollment).Return(nil)

	// 创建测试上下文和请求
	router := gin.Default()
	// 创建一个简单的配置用于测试
	jwtConfig := &config.JWTConfig{Secret: "test-secret"}
	authMiddleware := middleware.NewAuthMiddleware(jwtConfig)
	handler.RegisterRoutes(router.Group("/api"), authMiddleware)

	// 创建请求，确保使用正确的路由格式，避免重定向
	req, _ := http.NewRequest("POST", "/api/courses/"+strconv.FormatInt(courseID, 10)+"/enroll/", nil)
	// 禁用重定向
	req.Header.Set("Accept", "application/json")

	// 生成有效的JWT令牌
	jwtSecret := "your-secret-key"
	fmt.Printf("JWT Secret: %s\n", jwtSecret)
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": "testuser",
		"user_type": 1,
		"exp":       time.Now().Add(time.Hour * 24).Unix(),
	}
	fmt.Printf("Claims: %v\n", claims)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		fmt.Printf("JWT生成错误: %v\n", err)
	}
	fmt.Printf("生成的JWT令牌: %s\n", signedToken)

	// 本地验证JWT令牌
	parsedToken, err := jwt.Parse(signedToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		fmt.Printf("JWT验证错误: %v\n", err)
	} else if parsedToken.Valid {
		fmt.Printf("JWT令牌验证通过\n")
		if claims, ok := parsedToken.Claims.(jwt.MapClaims); ok {
			fmt.Printf("解析的claims: %v\n", claims)
		}
	} else {
		fmt.Printf("JWT令牌无效\n")
	}

	req.Header.Set("Authorization", "Bearer " + signedToken)

	// 执行请求
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应体
	var resp response.StandardResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// 验证响应内容
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)

	// 验证模拟服务的方法是否被调用
	mockService.AssertExpectations(t)
}

// 更多测试方法...