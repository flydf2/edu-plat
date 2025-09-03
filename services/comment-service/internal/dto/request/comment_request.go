package request

// CreateCommentRequest 创建评论请求
type CreateCommentRequest struct {
	ObjectType string  `json:"object_type" binding:"required"`        // 对象类型：course, news, article等
	ObjectID   int64   `json:"object_id" binding:"required"`          // 对象ID
	CourseID   *int64  `json:"course_id,omitempty"`                   // 课程ID（可选，向后兼容）
	ParentID   *int64  `json:"parent_id,omitempty"`                   // 父评论ID，0表示主评论
	Content    string  `json:"content" binding:"required"`            // 评论内容
	Rating     float64 `json:"rating" binding:"required,min=0,max=5"` // 评分 0-5分
}

// UpdateCommentRequest 更新评论请求
type UpdateCommentRequest struct {
	Content string  `json:"content" binding:"required"`            // 评论内容
	Rating  float64 `json:"rating" binding:"required,min=0,max=5"` // 评分 0-5分
}

// GetCommentsRequest 获取评论列表请求
type GetCommentsRequest struct {
	ObjectType string `form:"object_type" binding:"required"`    // 对象类型
	ObjectID   int64  `form:"object_id" binding:"required"`      // 对象ID
	Page       int    `form:"page" binding:"min=1"`              // 页码
	PageSize   int    `form:"page_size" binding:"min=1,max=100"` // 每页大小
}

// GetRatingRequest 获取评分请求
type GetRatingRequest struct {
	ObjectType string `form:"object_type" binding:"required"` // 对象类型
	ObjectID   int64  `form:"object_id" binding:"required"`   // 对象ID
}
