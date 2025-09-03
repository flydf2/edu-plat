package handler

import (
	"net/http"
	"strconv"

	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/middleware"
	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/comment-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/comment-service/pkg/logger"
	"github.com/edt-platform/service-edt-plat/services/comment-service/pkg/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CommentHandler 评论处理器
type CommentHandler struct {
	service service.CommentService
}

// NewCommentHandler 创建评论处理器实例
func NewCommentHandler(service service.CommentService) *CommentHandler {
	return &CommentHandler{
		service: service,
	}
}

// RegisterRoutes 注册路由
func (h *CommentHandler) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// 公开路由
	comments := router.Group("/comments")
	{
		// 原有课程评论路由（向后兼容）
		comments.GET("/course/:course_id", h.GetCommentsByCourseID)
		comments.GET("/course-with-replies/:course_id", h.GetCommentsWithRepliesByCourseID)
		comments.GET("/course-with-all-replies/:course_id", h.GetCommentsWithAllRepliesByCourseID)
		comments.GET("/rating/:course_id", h.GetCourseRating)

		// 新增通用对象评论路由
		comments.GET("/object", h.GetCommentsByObject)
		comments.GET("/object-with-replies", h.GetCommentsWithRepliesByObject)
		comments.GET("/object-with-all-replies", h.GetCommentsWithAllRepliesByObject)
		comments.GET("/object-rating", h.GetObjectRating)

		// 通用评论查询
		comments.GET("/:id", h.GetCommentByID)
		comments.GET("/:id/replies", h.GetRepliesByCommentID)
	}

	// 受保护路由
	protected := router.Group("/comments")
	protected.Use(authMiddleware.JWTAuth())
	{
		protected.POST("", h.CreateComment)
		protected.POST("/replies", h.CreateReply)
		protected.PUT("/:id", h.UpdateComment)
		protected.DELETE("/:id", h.DeleteComment)
		protected.GET("/user", h.GetCommentsByUserID)
	}
}

// CreateComment 创建评论
func (h *CommentHandler) CreateComment(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 从上下文中获取用户ID（由中间件设置）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Warn("User ID not found in context")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(401, "Unauthorized", nil))
		return
	}

	// 尝试绑定到新的请求结构
	var createReq struct {
		ObjectType string  `json:"object_type"`
		ObjectID   int64   `json:"object_id"`
		CourseID   *int64  `json:"course_id,omitempty"`
		ParentID   *int64  `json:"parent_id,omitempty"`
		Content    string  `json:"content"`
		Rating     float64 `json:"rating"`
	}

	if err := c.ShouldBindJSON(&createReq); err != nil {
		log.Error("Invalid comment creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 验证必要字段
	if createReq.ObjectType == "" || createReq.ObjectID == 0 || createReq.Content == "" {
		log.Error("Missing required fields")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Missing required fields: object_type, object_id, content",
			nil,
		))
		return
	}

	// 创建评论对象
	comment := &model.Comment{
		ObjectType: createReq.ObjectType,
		ObjectID:   createReq.ObjectID,
		UserID:     userID,
		Content:    createReq.Content,
		Rating:     createReq.Rating,
		Depth:      0, // 主评论深度为0
		ParentID:   0, // 主评论父ID为0
	}

	// 向后兼容：如果提供了CourseID，则设置它
	if createReq.CourseID != nil {
		comment.CourseID = *createReq.CourseID
	}

	// 如果提供了ParentID，则设置为回复
	if createReq.ParentID != nil && *createReq.ParentID > 0 {
		comment.ParentID = *createReq.ParentID
		// 获取父评论来确定深度
		parentComment, err := h.service.GetCommentByID(c.Request.Context(), *createReq.ParentID)
		if err != nil {
			log.Error("Failed to get parent comment", zap.Error(err))
			c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
				http.StatusBadRequest,
				"Parent comment not found",
				map[string]interface{}{"error": err.Error()},
			))
			return
		}
		comment.Depth = parentComment.Depth + 1
		// 回复不需要评分
		comment.Rating = 0
	}

	if err := h.service.CreateComment(c.Request.Context(), comment); err != nil {
		log.Error("Failed to create comment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create comment",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(comment))
}

// GetCommentByID 根据ID获取评论
func (h *CommentHandler) GetCommentByID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid comment ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid comment ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	comment, err := h.service.GetCommentByID(c.Request.Context(), id)
	if err != nil {
		log.Error("Failed to get comment", zap.Error(err))
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(
			http.StatusNotFound,
			"Comment not found",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(comment))
}

// GetCommentsByCourseID 根据课程ID获取评论列表
func (h *CommentHandler) GetCommentsByCourseID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("course_id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	comments, total, err := h.service.GetCommentsByCourseID(c.Request.Context(), courseID, page, pageSize)
	if err != nil {
		log.Error("Failed to get comments", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get comments",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	ratingSummary, err := h.service.GetCourseRating(c.Request.Context(), courseID)
	if err != nil {
		log.Error("Failed to get course rating", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get course rating",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":   comments,
		"total":  total,
		"stat":   ratingSummary,
		"rating": int(ratingSummary.Average),
	}))
}

// GetCommentsByUserID 根据用户ID获取评论列表
func (h *CommentHandler) GetCommentsByUserID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	// 从上下文中获取用户ID（由中间件设置）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Warn("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Unauthorized", nil))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	comments, total, err := h.service.GetCommentsByUserID(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		log.Error("Failed to get comments", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get comments",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":  comments,
		"total": total,
	}))
}

// UpdateComment 更新评论
func (h *CommentHandler) UpdateComment(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid comment ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid comment ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 从上下文中获取用户ID（由中间件设置）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Warn("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Unauthorized", nil))
		return
	}

	// 检查评论是否存在且属于当前用户
	comment, err := h.service.GetCommentByID(c.Request.Context(), id)
	if err != nil {
		log.Error("Failed to get comment", zap.Error(err))
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(
			http.StatusNotFound,
			"Comment not found",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if comment.UserID != userID {
		log.Error("Unauthorized to update comment")
		c.JSON(http.StatusForbidden, response.NewStandardErrorResponse(
			http.StatusForbidden,
			"Unauthorized to update comment",
			map[string]interface{}{"error": "You are not allowed to update this comment"},
		))
		return
	}

	// 绑定更新的数据
	if err := c.ShouldBindJSON(&comment); err != nil {
		log.Error("Invalid comment update request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 确保ID不变
	comment.ID = id

	if err := h.service.UpdateComment(c.Request.Context(), comment); err != nil {
		log.Error("Failed to update comment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to update comment",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(comment))
}

// DeleteComment 删除评论
func (h *CommentHandler) DeleteComment(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid comment ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid comment ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 从上下文中获取用户ID（由中间件设置）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Warn("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Unauthorized", nil))
		return
	}

	// 检查评论是否存在且属于当前用户
	comment, err := h.service.GetCommentByID(c.Request.Context(), id)
	if err != nil {
		log.Error("Failed to get comment", zap.Error(err))
		c.JSON(http.StatusNotFound, response.NewStandardErrorResponse(
			http.StatusNotFound,
			"Comment not found",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	if comment.UserID != userID {
		log.Error("Unauthorized to delete comment")
		c.JSON(http.StatusForbidden, response.NewStandardErrorResponse(
			http.StatusForbidden,
			"Unauthorized to delete comment",
			map[string]interface{}{"error": "You are not allowed to delete this comment"},
		))
		return
	}

	if err := h.service.DeleteComment(c.Request.Context(), id); err != nil {
		log.Error("Failed to delete comment", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to delete comment",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{"message": "Comment deleted successfully"}))
}

// GetCourseRating 获取课程评分
func (h *CommentHandler) GetCourseRating(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("course_id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	rating, err := h.service.GetCourseRating(c.Request.Context(), courseID)
	if err != nil {
		log.Error("Failed to get course rating", zap.Error(err))
		// 如果不存在评分，返回空数据而不是错误
		c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
			"average":    0,
			"count":      0,
			"five_star":  0,
			"four_star":  0,
			"three_star": 0,
			"two_star":   0,
			"one_star":   0,
		}))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(rating))
}

// GetRepliesByCommentID 根据评论ID获取子评论
func (h *CommentHandler) GetRepliesByCommentID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	commentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		log.Error("Invalid comment ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid comment ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	replies, total, err := h.service.GetRepliesByCommentID(c.Request.Context(), commentID, page, pageSize)
	if err != nil {
		log.Error("Failed to get replies", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get replies",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":  replies,
		"total": total,
	}))
}

// GetCommentsWithRepliesByCourseID 根据课程ID获取带回复的评论列表（仅一级回复）
func (h *CommentHandler) GetCommentsWithRepliesByCourseID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("course_id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	comments, total, err := h.service.GetCommentsWithRepliesByCourseID(c.Request.Context(), courseID, page, pageSize)
	if err != nil {
		log.Error("Failed to get comments with replies", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get comments with replies",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	ratingSummary, err := h.service.GetCourseRating(c.Request.Context(), courseID)
	if err != nil {
		log.Error("Failed to get course rating", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get course rating",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":   comments,
		"total":  total,
		"stat":   ratingSummary,
		"rating": int(ratingSummary.Average),
	}))
}

// GetCommentsWithAllRepliesByCourseID 根据课程ID获取带所有层级回复的评论列表
func (h *CommentHandler) GetCommentsWithAllRepliesByCourseID(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	courseID, err := strconv.ParseInt(c.Param("course_id"), 10, 64)
	if err != nil {
		log.Error("Invalid course ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid course ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	comments, total, err := h.service.GetCommentsWithAllRepliesByCourseID(c.Request.Context(), courseID, page, pageSize)
	if err != nil {
		log.Error("Failed to get comments with all replies", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get comments with all replies",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	ratingSummary, err := h.service.GetCourseRating(c.Request.Context(), courseID)
	if err != nil {
		log.Error("Failed to get course rating", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get course rating",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}
	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":   comments,
		"total":  total,
		"stat":   ratingSummary,
		"rating": int(ratingSummary.Average),
	}))
}

// CreateReply 创建回复
func (h *CommentHandler) CreateReply(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	var reply *model.Comment
	if err := c.ShouldBindJSON(&reply); err != nil {
		log.Error("Invalid reply creation request", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid request body",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 从上下文中获取用户ID（由中间件设置）
	userID, exists := utils.GetUserIDFromContext(c)
	if !exists {
		log.Warn("User ID not found in context")
		c.JSON(http.StatusUnauthorized, response.NewStandardErrorResponse(401, "Unauthorized", nil))
		return
	}
	reply.UserID = userID

	if err := h.service.CreateReply(c.Request.Context(), reply); err != nil {
		log.Error("Failed to create reply", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to create reply",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	c.JSON(http.StatusCreated, response.NewStandardSuccessResponse(reply))
}

// 新增通用对象评论处理方法

// GetCommentsByObject 根据对象类型和ID获取评论列表
func (h *CommentHandler) GetCommentsByObject(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	objectType := c.Query("object_type")
	objectIDStr := c.Query("object_id")

	if objectType == "" || objectIDStr == "" {
		log.Error("Missing object_type or object_id parameter")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Missing object_type or object_id parameter",
			nil,
		))
		return
	}

	objectID, err := strconv.ParseInt(objectIDStr, 10, 64)
	if err != nil {
		log.Error("Invalid object ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid object ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	comments, total, err := h.service.GetCommentsByObject(c.Request.Context(), objectType, objectID, page, pageSize)
	if err != nil {
		log.Error("Failed to get comments by object", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get comments by object",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	ratingSummary, err := h.service.GetObjectRating(c.Request.Context(), objectType, objectID)
	if err != nil {
		log.Error("Failed to get object rating", zap.Error(err))
		// 如果不存在评分，使用空数据
		ratingSummary = &model.RatingSummary{
			Average:   0,
			Count:     0,
			FiveStar:  0,
			FourStar:  0,
			ThreeStar: 0,
			TwoStar:   0,
			OneStar:   0,
		}
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":   comments,
		"total":  total,
		"stat":   ratingSummary,
		"rating": int(ratingSummary.Average),
	}))
}

// GetCommentsWithRepliesByObject 根据对象类型和ID获取带回复的评论列表（仅一级回复）
func (h *CommentHandler) GetCommentsWithRepliesByObject(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	objectType := c.Query("object_type")
	objectIDStr := c.Query("object_id")

	if objectType == "" || objectIDStr == "" {
		log.Error("Missing object_type or object_id parameter")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Missing object_type or object_id parameter",
			nil,
		))
		return
	}

	objectID, err := strconv.ParseInt(objectIDStr, 10, 64)
	if err != nil {
		log.Error("Invalid object ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid object ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	comments, total, err := h.service.GetCommentsWithRepliesByObject(c.Request.Context(), objectType, objectID, page, pageSize)
	if err != nil {
		log.Error("Failed to get comments with replies by object", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get comments with replies by object",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	ratingSummary, err := h.service.GetObjectRating(c.Request.Context(), objectType, objectID)
	if err != nil {
		log.Error("Failed to get object rating", zap.Error(err))
		// 如果不存在评分，使用空数据
		ratingSummary = &model.RatingSummary{
			Average:   0,
			Count:     0,
			FiveStar:  0,
			FourStar:  0,
			ThreeStar: 0,
			TwoStar:   0,
			OneStar:   0,
		}
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":   comments,
		"total":  total,
		"stat":   ratingSummary,
		"rating": int(ratingSummary.Average),
	}))
}

// GetCommentsWithAllRepliesByObject 根据对象类型和ID获取带所有层级回复的评论列表
func (h *CommentHandler) GetCommentsWithAllRepliesByObject(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	objectType := c.Query("object_type")
	objectIDStr := c.Query("object_id")

	if objectType == "" || objectIDStr == "" {
		log.Error("Missing object_type or object_id parameter")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Missing object_type or object_id parameter",
			nil,
		))
		return
	}

	objectID, err := strconv.ParseInt(objectIDStr, 10, 64)
	if err != nil {
		log.Error("Invalid object ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid object ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	comments, total, err := h.service.GetCommentsWithAllRepliesByObject(c.Request.Context(), objectType, objectID, page, pageSize)
	if err != nil {
		log.Error("Failed to get comments with all replies by object", zap.Error(err))
		c.JSON(http.StatusInternalServerError, response.NewStandardErrorResponse(
			http.StatusInternalServerError,
			"Failed to get comments with all replies by object",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	ratingSummary, err := h.service.GetObjectRating(c.Request.Context(), objectType, objectID)
	if err != nil {
		log.Error("Failed to get object rating", zap.Error(err))
		// 如果不存在评分，使用空数据
		ratingSummary = &model.RatingSummary{
			Average:   0,
			Count:     0,
			FiveStar:  0,
			FourStar:  0,
			ThreeStar: 0,
			TwoStar:   0,
			OneStar:   0,
		}
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
		"list":   comments,
		"total":  total,
		"stat":   ratingSummary,
		"rating": int(ratingSummary.Average),
	}))
}

// GetObjectRating 获取对象评分
func (h *CommentHandler) GetObjectRating(c *gin.Context) {
	log := logger.NewLogger("info", "stdout").WithContext(c.Request.Context())

	objectType := c.Query("object_type")
	objectIDStr := c.Query("object_id")

	if objectType == "" || objectIDStr == "" {
		log.Error("Missing object_type or object_id parameter")
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Missing object_type or object_id parameter",
			nil,
		))
		return
	}

	objectID, err := strconv.ParseInt(objectIDStr, 10, 64)
	if err != nil {
		log.Error("Invalid object ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, response.NewStandardErrorResponse(
			http.StatusBadRequest,
			"Invalid object ID",
			map[string]interface{}{"error": err.Error()},
		))
		return
	}

	ratingSummary, err := h.service.GetObjectRating(c.Request.Context(), objectType, objectID)
	if err != nil {
		log.Error("Failed to get object rating", zap.Error(err))
		// 如果不存在评分，返回空数据而不是错误
		c.JSON(http.StatusOK, response.NewStandardSuccessResponse(map[string]interface{}{
			"average":    0,
			"count":      0,
			"five_star":  0,
			"four_star":  0,
			"three_star": 0,
			"two_star":   0,
			"one_star":   0,
		}))
		return
	}

	c.JSON(http.StatusOK, response.NewStandardSuccessResponse(ratingSummary))
}
