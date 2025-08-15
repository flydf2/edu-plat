package service_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/collectpath"
	"testing"

	"github.com/edt-platform/service-edt-plat/services/collect-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockcollectRepository 是文件存储库的模拟实现
type MockcollectRepository struct {
	mock.Mock
}

// Create 模拟创建文件记录方法
func (m *MockcollectRepository) Create(ctx context.Context, collect *model.collect) error {
	args := m.Called(ctx, collect)
	return args.Error(0)
}

// CreateBatch 模拟批量创建文件记录方法
func (m *MockcollectRepository) CreateBatch(ctx context.Context, collects []*model.collect) error {
	args := m.Called(ctx, collects)
	return args.Error(0)
}

// GetByID 模拟根据ID获取文件记录方法
func (m *MockcollectRepository) GetByID(ctx context.Context, id uint) (*model.collect, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.collect), args.Error(1)
}

// GetByUserID 模拟根据用户ID获取文件记录方法
func (m *MockcollectRepository) GetByUserID(ctx context.Context, userID uint, page, pageSize int) ([]*model.collect, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	return args.Get(0).([]*model.collect), args.Get(1).(int64), args.Error(2)
}

// Update 模拟更新文件记录方法
func (m *MockcollectRepository) Update(ctx context.Context, collect *model.collect) error {
	args := m.Called(ctx, collect)
	return args.Error(0)
}

// Delete 模拟删除文件记录方法
func (m *MockcollectRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// TestcollectService_Uploadcollect 测试上传文件服务
func TestcollectService_Uploadcollect(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockcollectRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	collectService := service.NewcollectService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	collectName := "test.txt"
	collectSize := int64(12)
	collectType := "text/plain"
	collectContent := bytes.NewReader([]byte("test content"))

	// 设置模拟行为
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.collect")).Return(nil)

	// 调用服务方法
	collect, err := collectService.Uploadcollect(context.Background(), userID, collectName, collectSize, collectType, collectContent)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, collect)
	assert.Equal(t, userID, collect.UserID)
	assert.Equal(t, collectName, collect.collectName)
	assert.Equal(t, collectSize, collect.collectSize)
	assert.Equal(t, collectType, collect.collectType)
	assert.collectExists(t, collect.collectPath)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}

// TestcollectService_Uploadcollect_Failure 测试上传文件失败场景
func TestcollectService_Uploadcollect_Failure(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockcollectRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	collectService := service.NewcollectService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	collectName := "test.txt"
	collectSize := int64(12)
	collectType := "text/plain"
	collectContent := bytes.NewReader([]byte("test content"))

	// 设置模拟行为（数据库保存失败）
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.collect")).Return(errors.New("database error"))

	// 调用服务方法
	collect, err := collectService.Uploadcollect(context.Background(), userID, collectName, collectSize, collectType, collectContent)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, collect)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}

// TestcollectService_BatchUploadcollects 测试批量上传文件服务
func TestcollectService_BatchUploadcollects(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockcollectRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	collectService := service.NewcollectService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	uploadRequests := []service.collectUploadRequest{
		{
			collectName:    "test1.txt",
			collectSize:    int64(12),
			collectType:    "text/plain",
			collectContent: bytes.NewReader([]byte("test content 1")),
		},
		{
			collectName:    "test2.txt",
			collectSize:    int64(13),
			collectType:    "text/plain",
			collectContent: bytes.NewReader([]byte("test content 2")),
		},
	}

	// 设置模拟行为
	mockRepo.On("CreateBatch", mock.Anything, mock.AnythingOfType("[]*model.collect")).Return(nil)

	// 调用服务方法
	collects, err := collectService.BatchUploadcollects(context.Background(), userID, uploadRequests)

	// 验证结果
	assert.NoError(t, err)
	assert.Len(t, collects, 2)
	assert.Equal(t, userID, collects[0].UserID)
	assert.Equal(t, uploadRequests[0].collectName, collects[0].collectName)
	assert.Equal(t, userID, collects[1].UserID)
	assert.Equal(t, uploadRequests[1].collectName, collects[1].collectName)
	assert.collectExists(t, collects[0].collectPath)
	assert.collectExists(t, collects[1].collectPath)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}

// TestcollectService_GetcollectByID 测试根据ID获取文件服务
func TestcollectService_GetcollectByID(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockcollectRepository)
	// 创建文件服务
	collectService := service.NewcollectService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	collectID := uint(1)
	testcollect := &model.collect{
		ID:     collectID,
		UserID: userID,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, collectID).Return(testcollect, nil)

	// 调用服务方法
	collect, err := collectService.GetcollectByID(context.Background(), userID, collectID)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, collect)
	assert.Equal(t, collectID, collect.ID)
	assert.Equal(t, userID, collect.UserID)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestcollectService_GetcollectByID_AccessDenied 测试获取他人文件场景
func TestcollectService_GetcollectByID_AccessDenied(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockcollectRepository)
	// 创建文件服务
	collectService := service.NewcollectService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	anotherUserID := uint(2)
	collectID := uint(1)
	testcollect := &model.collect{
		ID:     collectID,
		UserID: anotherUserID,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, collectID).Return(testcollect, nil)

	// 调用服务方法
	collect, err := collectService.GetcollectByID(context.Background(), userID, collectID)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, collect)
	assert.Equal(t, "collect not found or access denied", err.Error())

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestcollectService_GetUsercollects 测试获取用户文件列表服务
func TestcollectService_GetUsercollects(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockcollectRepository)
	// 创建文件服务
	collectService := service.NewcollectService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	page := 1
	pageSize := 10
	testcollects := []*model.collect{
		{
			ID:     1,
			UserID: userID,
		},
	}
	total := int64(1)

	// 设置模拟行为
	mockRepo.On("GetByUserID", mock.Anything, userID, page, pageSize).Return(testcollects, total, nil)

	// 调用服务方法
	collects, totalCount, err := collectService.GetUsercollects(context.Background(), userID, page, pageSize)

	// 验证结果
	assert.NoError(t, err)
	assert.Len(t, collects, 1)
	assert.Equal(t, total, totalCount)
	assert.Equal(t, userID, collects[0].UserID)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestcollectService_Updatecollect 测试更新文件服务
func TestcollectService_Updatecollect(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockcollectRepository)
	// 创建文件服务
	collectService := service.NewcollectService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	collectID := uint(1)
	existingcollect := &model.collect{
		ID:          collectID,
		UserID:      userID,
		collectName: "old.txt",
	}
	updatedcollect := &model.collect{
		ID:          collectID,
		collectName: "new.txt",
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, collectID).Return(existingcollect, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.collect")).Return(nil)

	// 调用服务方法
	err := collectService.Updatecollect(context.Background(), userID, updatedcollect)

	// 验证结果
	assert.NoError(t, err)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestcollectService_Deletecollect 测试删除文件服务
func TestcollectService_Deletecollect(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockcollectRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	collectService := service.NewcollectService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	collectID := uint(1)
	testcollect := &model.collect{
		ID:          collectID,
		UserID:      userID,
		collectName: "test.txt",
		collectPath: collectpath.Join(storageDir, "test.txt"),
	}

	// 创建测试文件
	os.Create(testcollect.collectPath)

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, collectID).Return(testcollect, nil)
	mockRepo.On("Delete", mock.Anything, collectID).Return(nil)

	// 调用服务方法
	err := collectService.Deletecollect(context.Background(), userID, collectID)

	// 验证结果
	assert.NoError(t, err)
	assert.NocollectExists(t, testcollect.collectPath)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}
