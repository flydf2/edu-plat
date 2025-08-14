package service_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/messagepath"
	"testing"

	"github.com/edt-platform/service-edt-plat/services/message-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockmessageRepository 是文件存储库的模拟实现
type MockmessageRepository struct {
	mock.Mock
}

// Create 模拟创建文件记录方法
func (m *MockmessageRepository) Create(ctx context.Context, message *model.message) error {
	args := m.Called(ctx, message)
	return args.Error(0)
}

// CreateBatch 模拟批量创建文件记录方法
func (m *MockmessageRepository) CreateBatch(ctx context.Context, messages []*model.message) error {
	args := m.Called(ctx, messages)
	return args.Error(0)
}

// GetByID 模拟根据ID获取文件记录方法
func (m *MockmessageRepository) GetByID(ctx context.Context, id uint) (*model.message, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.message), args.Error(1)
}

// GetByUserID 模拟根据用户ID获取文件记录方法
func (m *MockmessageRepository) GetByUserID(ctx context.Context, userID uint, page, pageSize int) ([]*model.message, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	return args.Get(0).([]*model.message), args.Get(1).(int64), args.Error(2)
}

// Update 模拟更新文件记录方法
func (m *MockmessageRepository) Update(ctx context.Context, message *model.message) error {
	args := m.Called(ctx, message)
	return args.Error(0)
}

// Delete 模拟删除文件记录方法
func (m *MockmessageRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// TestmessageService_Uploadmessage 测试上传文件服务
func TestmessageService_Uploadmessage(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockmessageRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	messageService := service.NewmessageService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	messageName := "test.txt"
	messageSize := int64(12)
	messageType := "text/plain"
	messageContent := bytes.NewReader([]byte("test content"))

	// 设置模拟行为
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.message")).Return(nil)

	// 调用服务方法
	message, err := messageService.Uploadmessage(context.Background(), userID, messageName, messageSize, messageType, messageContent)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, message)
	assert.Equal(t, userID, message.UserID)
	assert.Equal(t, messageName, message.messageName)
	assert.Equal(t, messageSize, message.messageSize)
	assert.Equal(t, messageType, message.messageType)
	assert.messageExists(t, message.messagePath)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}

// TestmessageService_Uploadmessage_Failure 测试上传文件失败场景
func TestmessageService_Uploadmessage_Failure(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockmessageRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	messageService := service.NewmessageService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	messageName := "test.txt"
	messageSize := int64(12)
	messageType := "text/plain"
	messageContent := bytes.NewReader([]byte("test content"))

	// 设置模拟行为（数据库保存失败）
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.message")).Return(errors.New("database error"))

	// 调用服务方法
	message, err := messageService.Uploadmessage(context.Background(), userID, messageName, messageSize, messageType, messageContent)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, message)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}

// TestmessageService_BatchUploadmessages 测试批量上传文件服务
func TestmessageService_BatchUploadmessages(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockmessageRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	messageService := service.NewmessageService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	uploadRequests := []service.messageUploadRequest{
		{
			messageName:    "test1.txt",
			messageSize:    int64(12),
			messageType:    "text/plain",
			messageContent: bytes.NewReader([]byte("test content 1")),
		},
		{
			messageName:    "test2.txt",
			messageSize:    int64(13),
			messageType:    "text/plain",
			messageContent: bytes.NewReader([]byte("test content 2")),
		},
	}

	// 设置模拟行为
	mockRepo.On("CreateBatch", mock.Anything, mock.AnythingOfType("[]*model.message")).Return(nil)

	// 调用服务方法
	messages, err := messageService.BatchUploadmessages(context.Background(), userID, uploadRequests)

	// 验证结果
	assert.NoError(t, err)
	assert.Len(t, messages, 2)
	assert.Equal(t, userID, messages[0].UserID)
	assert.Equal(t, uploadRequests[0].messageName, messages[0].messageName)
	assert.Equal(t, userID, messages[1].UserID)
	assert.Equal(t, uploadRequests[1].messageName, messages[1].messageName)
	assert.messageExists(t, messages[0].messagePath)
	assert.messageExists(t, messages[1].messagePath)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}

// TestmessageService_GetmessageByID 测试根据ID获取文件服务
func TestmessageService_GetmessageByID(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockmessageRepository)
	// 创建文件服务
	messageService := service.NewmessageService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	messageID := uint(1)
	testmessage := &model.message{
		ID:     messageID,
		UserID: userID,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, messageID).Return(testmessage, nil)

	// 调用服务方法
	message, err := messageService.GetmessageByID(context.Background(), userID, messageID)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, message)
	assert.Equal(t, messageID, message.ID)
	assert.Equal(t, userID, message.UserID)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestmessageService_GetmessageByID_AccessDenied 测试获取他人文件场景
func TestmessageService_GetmessageByID_AccessDenied(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockmessageRepository)
	// 创建文件服务
	messageService := service.NewmessageService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	anotherUserID := uint(2)
	messageID := uint(1)
	testmessage := &model.message{
		ID:     messageID,
		UserID: anotherUserID,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, messageID).Return(testmessage, nil)

	// 调用服务方法
	message, err := messageService.GetmessageByID(context.Background(), userID, messageID)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, message)
	assert.Equal(t, "message not found or access denied", err.Error())

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestmessageService_GetUsermessages 测试获取用户文件列表服务
func TestmessageService_GetUsermessages(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockmessageRepository)
	// 创建文件服务
	messageService := service.NewmessageService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	page := 1
	pageSize := 10
	testmessages := []*model.message{
		{
			ID:     1,
			UserID: userID,
		},
	}
	total := int64(1)

	// 设置模拟行为
	mockRepo.On("GetByUserID", mock.Anything, userID, page, pageSize).Return(testmessages, total, nil)

	// 调用服务方法
	messages, totalCount, err := messageService.GetUsermessages(context.Background(), userID, page, pageSize)

	// 验证结果
	assert.NoError(t, err)
	assert.Len(t, messages, 1)
	assert.Equal(t, total, totalCount)
	assert.Equal(t, userID, messages[0].UserID)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestmessageService_Updatemessage 测试更新文件服务
func TestmessageService_Updatemessage(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockmessageRepository)
	// 创建文件服务
	messageService := service.NewmessageService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	messageID := uint(1)
	existingmessage := &model.message{
		ID:          messageID,
		UserID:      userID,
		messageName: "old.txt",
	}
	updatedmessage := &model.message{
		ID:          messageID,
		messageName: "new.txt",
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, messageID).Return(existingmessage, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.message")).Return(nil)

	// 调用服务方法
	err := messageService.Updatemessage(context.Background(), userID, updatedmessage)

	// 验证结果
	assert.NoError(t, err)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestmessageService_Deletemessage 测试删除文件服务
func TestmessageService_Deletemessage(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockmessageRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	messageService := service.NewmessageService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	messageID := uint(1)
	testmessage := &model.message{
		ID:          messageID,
		UserID:      userID,
		messageName: "test.txt",
		messagePath: messagepath.Join(storageDir, "test.txt"),
	}

	// 创建测试文件
	os.Create(testmessage.messagePath)

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, messageID).Return(testmessage, nil)
	mockRepo.On("Delete", mock.Anything, messageID).Return(nil)

	// 调用服务方法
	err := messageService.Deletemessage(context.Background(), userID, messageID)

	// 验证结果
	assert.NoError(t, err)
	assert.NomessageExists(t, testmessage.messagePath)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}
