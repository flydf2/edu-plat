package repository

import (
	"context"

	"gorm.io/gorm"
	"github.com/edt-platform/service-edt-plat/services/file-service/internal/model"
)

// FileRepository 定义文件存储库接口
type FileRepository interface {
	// Create 创建单个文件记录
	Create(ctx context.Context, file *model.File) error
	
	// CreateBatch 批量创建文件记录
	CreateBatch(ctx context.Context, files []*model.File) error
	
	// GetByID 根据ID获取文件
	GetByID(ctx context.Context, id uint) (*model.File, error)
	
	// GetByUserID 根据用户ID获取文件列表
	GetByUserID(ctx context.Context, userID uint, page, pageSize int) ([]*model.File, int64, error)
	
	// Update 更新文件信息
	Update(ctx context.Context, file *model.File) error
	
	// Delete 删除文件
	Delete(ctx context.Context, id uint) error
}

// fileRepository 实现FileRepository接口
type fileRepository struct {
	db *gorm.DB
}

// NewFileRepository 创建文件存储库实例
func NewFileRepository(db *gorm.DB) FileRepository {
	return &fileRepository{db: db}
}

// Create 创建单个文件记录
func (r *fileRepository) Create(ctx context.Context, file *model.File) error {
	return r.db.WithContext(ctx).Create(file).Error
}

// CreateBatch 批量创建文件记录
func (r *fileRepository) CreateBatch(ctx context.Context, files []*model.File) error {
	return r.db.WithContext(ctx).CreateInBatches(files, len(files)).Error
}

// GetByID 根据ID获取文件
func (r *fileRepository) GetByID(ctx context.Context, id uint) (*model.File, error) {
	var file model.File
	err := r.db.WithContext(ctx).First(&file, id).Error
	return &file, err
}

// GetByUserID 根据用户ID获取文件列表
func (r *fileRepository) GetByUserID(ctx context.Context, userID uint, page, pageSize int) ([]*model.File, int64, error) {
	var files []*model.File
	var total int64

	// 获取总数
	err := r.db.WithContext(ctx).Model(&model.File{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	err = r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&files).Error

	return files, total, err
}

// Update 更新文件信息
func (r *fileRepository) Update(ctx context.Context, file *model.File) error {
	return r.db.WithContext(ctx).Save(file).Error
}

// Delete 删除文件
func (r *fileRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.File{}, id).Error
}