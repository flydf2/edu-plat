package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/edt-platform/service-edt-plat/services/file-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/file-service/internal/repository"
	"github.com/google/uuid"
)

// FileService 定义文件服务接口
type FileService interface {
	// UploadFile 单点文件上传
	UploadFile(ctx context.Context, userID uint, fileName string, fileSize int64, fileType string, fileContent io.Reader) (*model.File, error)
	
	// BatchUploadFiles 批量文件上传
	BatchUploadFiles(ctx context.Context, userID uint, files []FileUploadRequest) ([]*model.File, error)
	
	// GetFileByID 根据ID获取文件
	GetFileByID(ctx context.Context, userID uint, fileID uint) (*model.File, error)
	
	// GetUserFiles 获取用户文件列表
	GetUserFiles(ctx context.Context, userID uint, page, pageSize int) ([]*model.File, int64, error)
	
	// UpdateFile 更新文件信息
	UpdateFile(ctx context.Context, userID uint, file *model.File) error
	
	// DeleteFile 删除文件
	DeleteFile(ctx context.Context, userID uint, fileID uint) error
	
	// GenerateFileURL 生成文件的可访问URL
	GenerateFileURL(filePath string) string
}

// FileUploadRequest 定义文件上传请求结构
type FileUploadRequest struct {
	FileName    string
	FileSize    int64
	FileType    string
	FileContent io.Reader
}

// fileService 实现FileService接口
type fileService struct {
	repo       repository.FileRepository
	storageDir string
	domain     string // 服务器域名，用于生成可访问的URL
}

// NewFileService 创建文件服务实例
func NewFileService(repo repository.FileRepository, storageDir string, domain string) FileService {
	return &fileService{
		repo:       repo,
		storageDir: storageDir,
		domain:     domain,
	}
}

// UploadFile 单点文件上传
func (s *fileService) UploadFile(ctx context.Context, userID uint, fileName string, fileSize int64, fileType string, fileContent io.Reader) (*model.File, error) {
	// 生成唯一文件路径
	fileID := uuid.New().String()
	fileExt := filepath.Ext(fileName)
	storageFileName := fmt.Sprintf("%s%s", fileID, fileExt)
	storagePath := filepath.Join(s.storageDir, storageFileName)

	// 创建存储目录（如果不存在）
	if err := os.MkdirAll(s.storageDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	// 保存文件到本地存储
	file, err := os.Create(storagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(file, fileContent)
	if err != nil {
		return nil, fmt.Errorf("failed to save file content: %w", err)
	}

	// 创建文件记录
	fileModel := &model.File{
		UserID:    userID,
		FileName:  fileName,
		FilePath:  storagePath,
		FileSize:  fileSize,
		FileType:  fileType,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 保存文件记录到数据库
	if err := s.repo.Create(ctx, fileModel); err != nil {
		// 如果数据库保存失败，删除已保存的文件
		os.Remove(storagePath)
		return nil, fmt.Errorf("failed to save file record: %w", err)
	}

	return fileModel, nil
}

// BatchUploadFiles 批量文件上传
func (s *fileService) BatchUploadFiles(ctx context.Context, userID uint, files []FileUploadRequest) ([]*model.File, error) {
	var results []*model.File
	var fileModels []*model.File

	// 为每个文件创建记录并保存文件内容
	for _, file := range files {
		// 生成唯一文件路径
		fileID := uuid.New().String()
		fileExt := filepath.Ext(file.FileName)
		storageFileName := fmt.Sprintf("%s%s", fileID, fileExt)
		storagePath := filepath.Join(s.storageDir, storageFileName)

		// 创建存储目录（如果不存在）
		if err := os.MkdirAll(s.storageDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create storage directory: %w", err)
		}

		// 保存文件到本地存储
		localFile, err := os.Create(storagePath)
		if err != nil {
			return nil, fmt.Errorf("failed to create file %s: %w", file.FileName, err)
		}
		defer localFile.Close()

		_, err = io.Copy(localFile, file.FileContent)
		if err != nil {
			return nil, fmt.Errorf("failed to save file content %s: %w", file.FileName, err)
		}

		// 创建文件记录
		fileModel := &model.File{
			UserID:    userID,
			FileName:  file.FileName,
			FilePath:  storagePath,
			FileSize:  file.FileSize,
			FileType:  file.FileType,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		fileModels = append(fileModels, fileModel)
		results = append(results, fileModel)
	}

	// 批量保存文件记录到数据库
	if err := s.repo.CreateBatch(ctx, fileModels); err != nil {
		// 如果数据库保存失败，删除已保存的文件
		for _, fileModel := range fileModels {
			os.Remove(fileModel.FilePath)
		}
		return nil, fmt.Errorf("failed to save file records: %w", err)
	}

	return results, nil
}

// GetFileByID 根据ID获取文件
func (s *fileService) GetFileByID(ctx context.Context, userID uint, fileID uint) (*model.File, error) {
	file, err := s.repo.GetByID(ctx, fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to get file by ID: %w", err)
	}

	// 检查文件是否属于当前用户
	if file.UserID != userID {
		return nil, errors.New("file not found or access denied")
	}

	return file, nil
}

// GetUserFiles 获取用户文件列表
func (s *fileService) GetUserFiles(ctx context.Context, userID uint, page, pageSize int) ([]*model.File, int64, error) {
	files, total, err := s.repo.GetByUserID(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user files: %w", err)
	}

	return files, total, nil
}

// UpdateFile 更新文件信息
func (s *fileService) UpdateFile(ctx context.Context, userID uint, file *model.File) error {
	// 检查文件是否存在且属于当前用户
	existingFile, err := s.repo.GetByID(ctx, file.ID)
	if err != nil {
		return fmt.Errorf("failed to get file: %w", err)
	}

	if existingFile.UserID != userID {
		return errors.New("file not found or access denied")
	}

	// 更新文件信息
	existingFile.FileName = file.FileName
	existingFile.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, existingFile); err != nil {
		return fmt.Errorf("failed to update file: %w", err)
	}

	return nil
}

// DeleteFile 删除文件
func (s *fileService) DeleteFile(ctx context.Context, userID uint, fileID uint) error {
	// 检查文件是否存在且属于当前用户
	file, err := s.repo.GetByID(ctx, fileID)
	if err != nil {
		return fmt.Errorf("failed to get file: %w", err)
	}

	if file.UserID != userID {
		return errors.New("file not found or access denied")
	}

	// 删除本地文件
	if err := os.Remove(file.FilePath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	// 删除数据库记录
	if err := s.repo.Delete(ctx, fileID); err != nil {
		return fmt.Errorf("failed to delete file record: %w", err)
	}

	return nil
}

// GenerateFileURL 生成文件的可访问URL
func (s *fileService) GenerateFileURL(filePath string) string {
	// 从文件路径中提取相对路径
	// 假设存储目录为 /data/upload，我们需要提取相对路径并映射到 /uploads
	relPath := strings.TrimPrefix(filePath, s.storageDir)
	relPath = strings.TrimPrefix(relPath, "/")
	
	// 如果domain以/结尾，移除多余的/
	domain := strings.TrimSuffix(s.domain, "/")
	
	// 拼接完整的URL，使用 /uploads 作为静态文件服务路径
	return fmt.Sprintf("%s/uploads/%s", domain, relPath)
}