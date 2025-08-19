# 评论服务多级评论功能实现

## 功能概述
实现了支持多级评论的功能，包括主评论、子评论和回复功能。

## 技术变更

### 1. 数据模型修改
- 在`Comment`模型中添加了`ParentID`字段，用于标识父评论ID（0表示主评论）
- 添加了`Replies`字段，用于关联子评论

### 2. 仓库层变更
- 添加了`GetRepliesByCommentID`方法：根据评论ID获取子评论
- 添加了`GetCommentsWithRepliesByCourseID`方法：获取带回复的评论列表
- 修改了`Delete`方法：删除主评论时同时删除其子评论

### 3. 服务层变更
- 添加了`GetRepliesByCommentID`方法：获取子评论
- 添加了`GetCommentsWithRepliesByCourseID`方法：获取带回复的评论列表
- 添加了`CreateReply`方法：创建回复
- 修改了`DeleteComment`方法：只有主评论才更新评分汇总

### 4. API接口变更
- 新增公开接口：
  - `GET /comments/course-with-replies/:course_id`：获取带回复的课程评论
  - `GET /comments/:id/replies`：获取评论的回复
- 新增受保护接口：
  - `POST /comments/replies`：创建回复

## 数据结构

### Comment模型
```go
type Comment struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	CourseID  int64          `gorm:"index:idx_course_id" json:"course_id"`
	UserID    int64          `gorm:"index:idx_user_id" json:"user_id"`
	ParentID  int64          `gorm:"index:idx_parent_id" json:"parent_id"` // 父评论ID，0表示主评论
	Content   string         `gorm:"type:text;not null" json:"content"`
	Rating    float64        `gorm:"type:decimal(3,2);not null;check:rating >= 0 AND rating <= 5" json:"rating"` // 0-5分
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// 子评论
	Replies []*Comment `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
}
```

## API使用说明

### 1. 获取带回复的课程评论
```
GET /comments/course-with-replies/:course_id?page=1&pageSize=10
```

### 2. 获取评论的回复
```
GET /comments/:id/replies?page=1&pageSize=10
```

### 3. 创建回复
```
POST /comments/replies
{
  "parent_id": 1,  // 父评论ID
  "content": "这是一条回复"
}
```

## 实现注意事项
1. 回复不需要评分，系统会自动将回复的评分设为0
2. 删除主评论时会同时删除其所有子评论
3. 只有主评论（parent_id=0）才会影响课程评分汇总
4. 获取带回复的评论列表时，系统会自动预加载子评论