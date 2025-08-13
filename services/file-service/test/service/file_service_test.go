package service_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/edt-platform/service-edt-plat/services/file-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/file-service/internal/service"
)

// MockFileRepository 是文件存储库的模拟实现
type MockFileRepository struct {
	mock.Mock
}

// Create 模拟创建文件记录方法
func (m *MockFileRepository) Create(ctx context.Context, file *model.File) error {
	args := m.Called(ctx, file)
	return args.Error(0)
}

// CreateBatch 模拟批量创建文件记录方法
func (m *MockFileRepository) CreateBatch(ctx context.Context, files []*model.File) error {
	args := m.Called(ctx, files)
	return args.Error(0)
}

// GetByID 模拟根据ID获取文件记录方法
func (m *MockFileRepository) GetByID(ctx context.Context, id uint) (*model.File, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.File), args.Error(1)
}

// GetByUserID 模拟根据用户ID获取文件记录方法
func (m *MockFileRepository) GetByUserID(ctx context.Context, userID uint, page, pageSize int) ([]*model.File, int64, error) {
	args := m.Called(ctx, userID, page, pageSize)
	return args.Get(0).([]*model.File), args.Get(1).(int64), args.Error(2)
}

// Update 模拟更新文件记录方法
func (m *MockFileRepository) Update(ctx context.Context, file *model.File) error {
	args := m.Called(ctx, file)
	return args.Error(0)
}

// Delete 模拟删除文件记录方法
func (m *MockFileRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// TestFileService_UploadFile 测试上传文件服务
func TestFileService_UploadFile(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockFileRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	fileService := service.NewFileService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	fileName := "test.txt"
	fileSize := int64(12)
	fileType := "text/plain"
	fileContent := bytes.NewReader([]byte("test content"))

	// 设置模拟行为
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.File")).Return(nil)

	// 调用服务方法
	file, err := fileService.UploadFile(context.Background(), userID, fileName, fileSize, fileType, fileContent)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, file)
	assert.Equal(t, userID, file.UserID)
	assert.Equal(t, fileName, file.FileName)
	assert.Equal(t, fileSize, file.FileSize)
	assert.Equal(t, fileType, file.FileType)
	assert.FileExists(t, file.FilePath)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}

// TestFileService_UploadFile_Failure 测试上传文件失败场景
func TestFileService_UploadFile_Failure(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockFileRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	fileService := service.NewFileService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	fileName := "test.txt"
	fileSize := int64(12)
	fileType := "text/plain"
	fileContent := bytes.NewReader([]byte("test content"))

	// 设置模拟行为（数据库保存失败）
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.File")).Return(errors.New("database error"))

	// 调用服务方法
	file, err := fileService.UploadFile(context.Background(), userID, fileName, fileSize, fileType, fileContent)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, file)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}

// TestFileService_BatchUploadFiles 测试批量上传文件服务
func TestFileService_BatchUploadFiles(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockFileRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	fileService := service.NewFileService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	uploadRequests := []service.FileUploadRequest{
		{
			FileName:    "test1.txt",
			FileSize:    int64(12),
			FileType:    "text/plain",
			FileContent: bytes.NewReader([]byte("test content 1")),
		},
		{
			FileName:    "test2.txt",
			FileSize:    int64(13),
			FileType:    "text/plain",
			FileContent: bytes.NewReader([]byte("test content 2")),
		},
	}

	// 设置模拟行为
	mockRepo.On("CreateBatch", mock.Anything, mock.AnythingOfType("[]*model.File")).Return(nil)

	// 调用服务方法
	files, err := fileService.BatchUploadFiles(context.Background(), userID, uploadRequests)

	// 验证结果
	assert.NoError(t, err)
	assert.Len(t, files, 2)
	assert.Equal(t, userID, files[0].UserID)
	assert.Equal(t, uploadRequests[0].FileName, files[0].FileName)
	assert.Equal(t, userID, files[1].UserID)
	assert.Equal(t, uploadRequests[1].FileName, files[1].FileName)
	assert.FileExists(t, files[0].FilePath)
	assert.FileExists(t, files[1].FilePath)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}

// TestFileService_GetFileByID 测试根据ID获取文件服务
func TestFileService_GetFileByID(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockFileRepository)
	// 创建文件服务
	fileService := service.NewFileService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	fileID := uint(1)
	testFile := &model.File{
		ID:     fileID,
		UserID: userID,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, fileID).Return(testFile, nil)

	// 调用服务方法
	file, err := fileService.GetFileByID(context.Background(), userID, fileID)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, file)
	assert.Equal(t, fileID, file.ID)
	assert.Equal(t, userID, file.UserID)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestFileService_GetFileByID_AccessDenied 测试获取他人文件场景
func TestFileService_GetFileByID_AccessDenied(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockFileRepository)
	// 创建文件服务
	fileService := service.NewFileService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	anotherUserID := uint(2)
	fileID := uint(1)
	testFile := &model.File{
		ID:     fileID,
		UserID: anotherUserID,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, fileID).Return(testFile, nil)

	// 调用服务方法
	file, err := fileService.GetFileByID(context.Background(), userID, fileID)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, file)
	assert.Equal(t, "file not found or access denied", err.Error())

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestFileService_GetUserFiles 测试获取用户文件列表服务
func TestFileService_GetUserFiles(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockFileRepository)
	// 创建文件服务
	fileService := service.NewFileService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	page := 1
	pageSize := 10
	testFiles := []*model.File{
		{
			ID:     1,
			UserID: userID,
		},
	}
	total := int64(1)

	// 设置模拟行为
	mockRepo.On("GetByUserID", mock.Anything, userID, page, pageSize).Return(testFiles, total, nil)

	// 调用服务方法
	files, totalCount, err := fileService.GetUserFiles(context.Background(), userID, page, pageSize)

	// 验证结果
	assert.NoError(t, err)
	assert.Len(t, files, 1)
	assert.Equal(t, total, totalCount)
	assert.Equal(t, userID, files[0].UserID)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestFileService_UpdateFile 测试更新文件服务
func TestFileService_UpdateFile(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockFileRepository)
	// 创建文件服务
	fileService := service.NewFileService(mockRepo, "/tmp")

	// 设置测试数据
	userID := uint(1)
	fileID := uint(1)
	existingFile := &model.File{
		ID:       fileID,
		UserID:   userID,
		FileName: "old.txt",
	}
	updatedFile := &model.File{
		ID:       fileID,
		FileName: "new.txt",
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, fileID).Return(existingFile, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.File")).Return(nil)

	// 调用服务方法
	err := fileService.UpdateFile(context.Background(), userID, updatedFile)

	// 验证结果
	assert.NoError(t, err)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)
}

// TestFileService_DeleteFile 测试删除文件服务
func TestFileService_DeleteFile(t *testing.T) {
	// 初始化模拟存储库
	mockRepo := new(MockFileRepository)
	// 创建临时存储目录
	storageDir := t.TempDir()
	// 创建文件服务
	fileService := service.NewFileService(mockRepo, storageDir)

	// 设置测试数据
	userID := uint(1)
	fileID := uint(1)
	testFile := &model.File{
		ID:       fileID,
		UserID:   userID,
		FileName: "test.txt",
		FilePath: filepath.Join(storageDir, "test.txt"),
	}

	// 创建测试文件
	os.Create(testFile.FilePath)

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, fileID).Return(testFile, nil)
	mockRepo.On("Delete", mock.Anything, fileID).Return(nil)

	// 调用服务方法
	err := fileService.DeleteFile(context.Background(), userID, fileID)

	// 验证结果
	assert.NoError(t, err)
	assert.NoFileExists(t, testFile.FilePath)

	// 验证模拟方法是否被调用
	mockRepo.AssertExpectations(t)

	// 清理临时文件
	t.Cleanup(func() {
		os.RemoveAll(storageDir)
	})
}