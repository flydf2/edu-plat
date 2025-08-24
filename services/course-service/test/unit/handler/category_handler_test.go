package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/config"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockCategoryService 是CategoryService的模拟实现
type MockCategoryService struct {
	mock.Mock
}

// CreateCategory 模拟创建分类方法
func (m *MockCategoryService) CreateCategory(ctx context.Context, category *model.Category) error {
	args := m.Called(ctx, category)
	if args.Get(0) != nil {
		return args.Error(0)
	}
	// 设置模拟的ID
	category.ID = 1
	return nil
}

// GetCategoryList 模拟获取分类列表方法
func (m *MockCategoryService) GetCategoryList(ctx context.Context, page, pageSize int, parentID int64) ([]*model.Category, int64, error) {
	args := m.Called(ctx, page, pageSize, parentID)
	return args.Get(0).([]*model.Category), args.Get(1).(int64), args.Error(2)
}

// GetCategoryByID 模拟获取分类详情方法
func (m *MockCategoryService) GetCategoryByID(ctx context.Context, id int64) (*model.Category, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.Category), args.Error(1)
}

// UpdateCategory 模拟更新分类方法
func (m *MockCategoryService) UpdateCategory(ctx context.Context, category *model.Category) error {
	args := m.Called(ctx, category)
	return args.Error(0)
}

// DeleteCategory 模拟删除分类方法
func (m *MockCategoryService) DeleteCategory(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// GetAllCategories 模拟获取所有分类方法
func (m *MockCategoryService) GetAllCategories(ctx context.Context) ([]*model.Category, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*model.Category), args.Error(1)
}

// TestCreateCategory 测试创建分类接口
func TestCreateCategory(t *testing.T) {
	// 初始化模拟服务
	// 创建模拟服务
	mockService := new(MockCategoryService)
	// 使用构造函数创建处理器
	handler := handler.NewCategoryHandler(mockService)

	// 设置测试数据
	category := model.Category{
		Name:        "测试分类",
		Description: "这是一个测试分类",
	}

	// 配置模拟服务的期望行为
	mockService.On("CreateCategory", mock.Anything, &category).Return(nil)

	// 创建测试上下文和请求
	router := gin.Default()
	// 创建一个简单的配置用于测试
	jwtConfig := &config.JWTConfig{Secret: "test-secret"}
	authMiddleware := middleware.NewAuthMiddleware(jwtConfig)
	handler.RegisterRoutes(router.Group("/api"), authMiddleware)

	// 创建请求体
	jsonData, _ := json.Marshal(category)
	req, _ := http.NewRequest("POST", "/api/categories", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	// 设置JWT令牌
	token := "test-token"
	req.Header.Set("Authorization", "Bearer "+token)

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

// TestGetCategoryList 测试获取分类列表接口
func TestGetCategoryList(t *testing.T) {
	// 初始化模拟服务
	// 创建模拟服务
	mockService := new(MockCategoryService)
	// 使用构造函数创建处理器
	handler := handler.NewCategoryHandler(mockService)

	// 设置测试数据
	categories := []*model.Category{
		{
			ID:          1,
			Name:        "测试分类1",
			Description: "这是测试分类1",
		},
		{
			ID:          2,
			Name:        "测试分类2",
			Description: "这是测试分类2",
		},
	}
	total := int64(2)

	// 配置模拟服务的期望行为
	mockService.On("GetCategoryList", mock.Anything, 1, 10, int64(0)).Return(categories, total, nil)

	// 创建测试上下文和请求
	router := gin.Default()
	// 创建一个简单的配置用于测试
	jwtConfig := &config.JWTConfig{Secret: "test-secret"}
	authMiddleware := middleware.NewAuthMiddleware(jwtConfig)
	handler.RegisterRoutes(router.Group("/api"), authMiddleware)

	// 创建请求
	req, _ := http.NewRequest("GET", "/api/courses/categories?page=1&pageSize=10", nil)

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

// TestGetCategoryByID 测试获取分类详情接口
func TestGetCategoryByID(t *testing.T) {
	// 初始化模拟服务
	// 创建模拟服务
	mockService := new(MockCategoryService)
	// 使用构造函数创建处理器
	handler := handler.NewCategoryHandler(mockService)

	// 设置测试数据
	categoryID := int64(1)
	category := &model.Category{
		ID:          categoryID,
		Name:        "测试分类",
		Description: "这是一个测试分类",
	}

	// 配置模拟服务的期望行为
	mockService.On("GetCategoryByID", mock.Anything, categoryID).Return(category, nil)

	// 创建测试上下文和请求
	router := gin.Default()
	// 创建一个简单的配置用于测试
	jwtConfig := &config.JWTConfig{Secret: "test-secret"}
	authMiddleware := middleware.NewAuthMiddleware(jwtConfig)
	handler.RegisterRoutes(router.Group("/api"), authMiddleware)

	// 创建请求
	req, _ := http.NewRequest("GET", "/api/courses/categories/"+strconv.FormatInt(categoryID, 10), nil)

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

	// 验证数据内容
	if data, ok := resp.Data.(map[string]interface{}); ok {
		assert.Equal(t, float64(categoryID), data["id"])
		assert.Equal(t, category.Name, data["name"])
	} else {
		t.Errorf("resp.Data is not a map[string]interface{}")
	}

	// 验证模拟服务的方法是否被调用
	mockService.AssertExpectations(t)
}

// 更多测试方法...
