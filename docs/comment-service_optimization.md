# 评论服务优化记录

## 功能优化概述
本次优化对评论服务进行了增强，主要实现了两个核心功能：
1. 支持三级评论系统
2. 提供批量获取评论（包含所有下级评论）的API

## 技术实现详情

### 1. 数据模型扩展
在评论模型中添加了`depth`字段，用于跟踪评论的层级：
```go
// Comment 评论模型
type Comment struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	CourseID  int64          `gorm:"index:idx_course_id" json:"course_id"`
	UserID    int64          `gorm:"index:idx_user_id" json:"user_id"`
	ParentID  int64          `gorm:"index:idx_parent_id" json:"parent_id"` // 父评论ID，0表示主评论
	Depth     int            `gorm:"not null;default:0" json:"depth"`       // 评论深度，0表示主评论，最大为2（三级评论）
	Content   string         `gorm:"type:text;not null" json:"content"`
	Rating    float64        `gorm:"type:decimal(3,2);not null;check:rating >= 0 AND rating <= 5" json:"rating"` // 0-5分
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// 子评论
	Replies []*Comment `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
}
```

### 2. 服务层实现
- 在创建评论时，确保主评论的深度为0
- 在创建回复时，检查父评论深度，确保不超过最大深度2，并设置回复深度为父评论深度+1
- 添加了获取带所有层级回复的评论列表的方法

```go
// CreateReply 创建回复
func (s *CommentServiceImpl) CreateReply(ctx context.Context, reply *model.Comment) error {
	// 1. 验证父评论是否存在
	parentComment, err := s.commentRepo.GetByID(ctx, reply.ParentID)
	if err != nil {
		return err
	}

	// 2. 检查评论深度，确保不超过最大深度2（三级评论）
	if parentComment.Depth >= 2 {
		return errors.New("comment depth exceeds maximum limit of 2")
	}

	// 3. 设置回复的课程ID与父评论相同
	reply.CourseID = parentComment.CourseID
	// 回复不需要评分
	reply.Rating = 0
	// 设置回复的深度为父评论深度+1
	reply.Depth = parentComment.Depth + 1

	// 4. 创建回复
	return s.commentRepo.Create(ctx, reply)
}
```

### 3. 仓库层实现
添加了新方法，使用GORM的嵌套预加载功能获取所有层级的评论：

```go
// GetCommentsWithAllRepliesByCourseID 根据课程ID获取带所有层级回复的评论列表
func (r *CommentRepositoryImpl) GetCommentsWithAllRepliesByCourseID(ctx context.Context, courseID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	var comments []*model.Comment
	var total int64

	// 计算偏移量
	offset := max(0, (page-1)*pageSize)

	// 查询主评论总数
	if err := r.db.WithContext(ctx).Model(&model.Comment{}).Where("course_id = ? AND parent_id = 0", courseID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询主评论列表，并预加载所有层级的子评论
	if err := r.db.WithContext(ctx).Where("course_id = ? AND parent_id = 0", courseID).Offset(offset).Limit(pageSize).Order("created_at DESC").Preload("Replies", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at DESC").Preload("Replies", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		})
	}).Find(&comments).Error; err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}
```

### 4. API端点扩展
添加了新的API端点，用于获取带所有层级回复的评论列表：
```go
// 公开路由
comments := router.Group("/comments")
{
	comments.GET("/course/:course_id", h.GetCommentsByCourseID)
	comments.GET("/course-with-replies/:course_id", h.GetCommentsWithRepliesByCourseID)
	comments.GET("/course-with-all-replies/:course_id", h.GetCommentsWithAllRepliesByCourseID)
	// 其他路由...
}
```

### 5. 数据库迁移
创建了迁移文件，为评论表添加深度字段：
```go
package migrations

import (
	"gorm.io/gorm"
)

// AddDepthToCommentsTable 为评论表添加深度字段
func AddDepthToCommentsTable(tx *gorm.DB) error {
	// 添加depth字段，默认值为0
	return tx.Exec("ALTER TABLE comments ADD COLUMN depth INT NOT NULL DEFAULT 0").Error
}
```

## 使用说明

### 创建评论
- 主评论自动设置`depth=0`
- 回复评论时，系统会自动设置深度为父评论深度+1
- 当父评论深度为2时，无法再创建回复（三级评论限制）

### 获取评论
- 使用`/comments/course-with-all-replies/:course_id`端点获取某课程的所有评论，包含所有层级的回复
- 支持分页参数`page`和`pageSize`

## 注意事项
1. 执行数据库迁移以添加`depth`字段
2. 三级评论限制是指：主评论(0) -> 一级回复(1) -> 二级回复(2)，不能再创建更深层次的评论
3. 批量获取评论API会一次性返回所有层级的评论，请注意性能优化