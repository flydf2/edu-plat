package service

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/course-service/pkg/logger"
	"go.uber.org/zap"
)

// CreateCategory 创建分类
func (s *categoryService) CreateCategory(ctx context.Context, category *model.Category) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.CreateCategory(ctx, category); err != nil {
		log.Error("Failed to create category", zap.Error(err), zap.Any("category", category))
		return err
	}

	log.Info("Category created successfully", zap.Int64("categoryID", category.ID))
	return nil
}

// GetCategoryList 获取分类列表
func (s *categoryService) GetCategoryList(ctx context.Context, page, pageSize int, parentID int64) ([]*model.Category, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	categories, total, err := s.repo.GetCategoryList(ctx, page, pageSize, parentID)
	if err != nil {
		log.Error("Failed to get category list", zap.Error(err), zap.Int("page", page), zap.Int("pageSize", pageSize))
		return nil, 0, err
	}

	log.Info("Get category list successfully", zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return categories, total, nil
}

// GetCategoryByID 获取分类详情
func (s *categoryService) GetCategoryByID(ctx context.Context, id int64) (*model.Category, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	category, err := s.repo.GetCategoryByID(ctx, id)
	if err != nil {
		log.Error("Failed to get category by ID", zap.Error(err), zap.Int64("categoryID", id))
		return nil, err
	}

	log.Info("Get category by ID successfully", zap.Int64("categoryID", category.ID))
	return category, nil
}

// UpdateCategory 更新分类
func (s *categoryService) UpdateCategory(ctx context.Context, category *model.Category) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.UpdateCategory(ctx, category); err != nil {
		log.Error("Failed to update category", zap.Error(err), zap.Int64("categoryID", category.ID))
		return err
	}

	log.Info("Category updated successfully", zap.Int64("categoryID", category.ID))
	return nil
}

// DeleteCategory 删除分类
func (s *categoryService) DeleteCategory(ctx context.Context, id int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := s.repo.DeleteCategory(ctx, id); err != nil {
		log.Error("Failed to delete category", zap.Error(err), zap.Int64("categoryID", id))
		return err
	}

	log.Info("Category deleted successfully", zap.Int64("categoryID", id))
	return nil
}

// GetAllCategories 获取所有分类
func (s *categoryService) GetAllCategories(ctx context.Context) ([]*model.Category, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	categories, err := s.repo.GetAllCategories(ctx)
	if err != nil {
		log.Error("Failed to get all categories", zap.Error(err))
		return nil, err
	}

	log.Info("Get all categories successfully", zap.Int("categoryCount", len(categories)))
	return categories, nil
}
