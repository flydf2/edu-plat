package service

import (
	"context"

	"github.com/flydf2/edu-plat/services/course-service/internal/model"
	"github.com/flydf2/edu-plat/services/course-service/internal/repository"
)

// CategoryService 课程分类服务接口
type CategoryService interface {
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
	// 获取所有分类
	GetAllCategories(ctx context.Context) ([]*model.Category, error)
	// 获取分类树
	GetCategoryTree(ctx context.Context) ([]*model.Category, error)
}

// categoryService 课程分类服务实现
type categoryService struct {
	repo repository.CategoryRepository
}

// NewCategoryService 创建课程分类服务实例
func NewCategoryService(repo repository.CategoryRepository) CategoryService {
	return &categoryService{
		repo: repo,
	}
}
