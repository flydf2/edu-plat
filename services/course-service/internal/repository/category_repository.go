package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"gorm.io/gorm"
)

// CategoryRepository 课程分类仓库接口
type CategoryRepository interface {
	// 创建分类
	CreateCategory(ctx context.Context, category *model.Category) error
	// 获取分类列表
	GetCategoryList(ctx context.Context, page, pageSize int, parentID int64) ([]*model.Category, int64, error)
	// 获取分类详情
	GetCategoryByID(ctx context.Context, id int64) (*model.Category, error)
	// 更新分类
	UpdateCategory(ctx context.Context, category *model.Category) error
	// 删除分类
	DeleteCategory(ctx context.Context, id int64) error
	// 获取所有分类(用于课程筛选)
	GetAllCategories(ctx context.Context) ([]*model.Category, error)
}

// categoryRepository 课程分类仓库实现
type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository 创建课程分类仓库实例
func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{
		db: db,
	}
}
