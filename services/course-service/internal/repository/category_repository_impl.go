package repository

import (
	"context"
	"errors"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/course-service/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CreateCategory 创建分类
func (r *categoryRepository) CreateCategory(ctx context.Context, category *model.Category) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := r.db.WithContext(ctx).Create(category).Error; err != nil {
		log.Error("Failed to create category", zap.Error(err), zap.Any("category", category))
		return err
	}

	log.Info("Category created successfully", zap.Int64("categoryID", category.ID))
	return nil
}

// GetCategoryList 获取分类列表
func (r *categoryRepository) GetCategoryList(ctx context.Context, page, pageSize int, parentID int64) ([]*model.Category, int64, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var categories []*model.Category
	var total int64

	// 构建查询
	query := r.db.WithContext(ctx).Model(&model.Category{})

	// 如果指定了父分类ID，则只查询该父分类下的子分类
	if parentID > 0 {
		query = query.Where("parent_id = ?", parentID)
	} else {
		// 否则只查询顶级分类
		query = query.Where("parent_id = 0")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("Failed to count categories", zap.Error(err))
		return nil, 0, err
	}

	// 分页查询
	offset := max(0, (page-1)*pageSize)
	if err := query.Offset(offset).Limit(pageSize).Order("sort_order").Find(&categories).Error; err != nil {
		log.Error("Failed to get category list", zap.Error(err))
		return nil, 0, err
	}

	log.Info("Get category list successfully", zap.Int("page", page), zap.Int("pageSize", pageSize), zap.Int64("total", total))
	return categories, total, nil
}

// GetCategoryByID 获取分类详情
func (r *categoryRepository) GetCategoryByID(ctx context.Context, id int64) (*model.Category, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var category model.Category
	result := r.db.WithContext(ctx).Preload("Children").First(&category, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Warn("Category not found", zap.Int64("categoryID", id))
			return nil, errors.New("category not found")
		}
		log.Error("Failed to get category by ID", zap.Error(result.Error), zap.Int64("categoryID", id))
		return nil, result.Error
	}

	log.Info("Get category by ID successfully", zap.Int64("categoryID", category.ID))
	return &category, nil
}

// UpdateCategory 更新分类
func (r *categoryRepository) UpdateCategory(ctx context.Context, category *model.Category) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	if err := r.db.WithContext(ctx).Clauses(clause.Returning{}).Save(category).Error; err != nil {
		log.Error("Failed to update category", zap.Error(err), zap.Int64("categoryID", category.ID))
		return err
	}

	log.Info("Category updated successfully", zap.Int64("categoryID", category.ID))
	return nil
}

// DeleteCategory 删除分类
func (r *categoryRepository) DeleteCategory(ctx context.Context, id int64) error {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	// 检查是否有子分类
	var childCount int64
	if err := r.db.WithContext(ctx).Model(&model.Category{}).Where("parent_id = ?", id).Count(&childCount).Error; err != nil {
		log.Error("Failed to check child categories", zap.Error(err), zap.Int64("categoryID", id))
		return err
	}

	if childCount > 0 {
		log.Warn("Cannot delete category with child categories", zap.Int64("categoryID", id))
		return errors.New("cannot delete category with child categories")
	}

	// 检查是否有课程使用该分类
	var courseCount int64
	if err := r.db.WithContext(ctx).Model(&model.Course{}).Where("category_id = ?", id).Count(&courseCount).Error; err != nil {
		log.Error("Failed to check courses in category", zap.Error(err), zap.Int64("categoryID", id))
		return err
	}

	if courseCount > 0 {
		log.Warn("Cannot delete category with courses", zap.Int64("categoryID", id))
		return errors.New("cannot delete category with courses")
	}

	if err := r.db.WithContext(ctx).Delete(&model.Category{}, id).Error; err != nil {
		log.Error("Failed to delete category", zap.Error(err), zap.Int64("categoryID", id))
		return err
	}

	log.Info("Category deleted successfully", zap.Int64("categoryID", id))
	return nil
}

// GetAllCategories 获取所有分类
func (r *categoryRepository) GetAllCategories(ctx context.Context) ([]*model.Category, error) {
	log := logger.NewLogger("info", "stdout").WithContext(ctx)

	var categories []*model.Category
	if err := r.db.WithContext(ctx).Model(&model.Category{}).Find(&categories).Error; err != nil {
		log.Error("Failed to get all categories", zap.Error(err))
		return nil, err
	}

	log.Info("Get all categories successfully", zap.Int("categoryCount", len(categories)))
	return categories, nil
}
