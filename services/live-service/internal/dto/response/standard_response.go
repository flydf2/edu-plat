package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// StandardResponse 标准响应结构
type StandardResponse struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp string      `json:"timestamp"`
}

// NewSuccessResponse 创建成功响应
func NewSuccessResponse(data interface{}) *StandardResponse {
	return &StandardResponse{
		Code:      200,
		Message:   "success",
		Data:      data,
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(code int, message string) *StandardResponse {
	return &StandardResponse{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

// BadRequest 发送400错误响应
func BadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, NewErrorResponse(http.StatusBadRequest, message))
}

// Unauthorized 发送401错误响应
func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, NewErrorResponse(http.StatusUnauthorized, message))
}

// NotFound 发送404错误响应
func NotFound(c *gin.Context, message string) {
	c.JSON(http.StatusNotFound, NewErrorResponse(http.StatusNotFound, message))
}

// InternalServerError 发送500错误响应
func InternalServerError(c *gin.Context, message string) {
	c.JSON(http.StatusInternalServerError, NewErrorResponse(http.StatusInternalServerError, message))
}

// Success 发送成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, NewSuccessResponse(data))
}

// PaginationResponse 分页响应结构
type PaginationResponse struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

// NewPaginationResponse 创建分页响应
func NewPaginationResponse(items interface{}, total int64, page, pageSize int) *PaginationResponse {
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	return &PaginationResponse{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
}
