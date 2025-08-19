package response

import (
	"time"
)

// BaseResponse 基础响应结构
type BaseResponse struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Errors    interface{} `json:"errors,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// NewSuccessResponse 创建成功响应
func NewSuccessResponse(data interface{}) BaseResponse {
	return BaseResponse{
		Code:      200,
		Message:   "success",
		Data:      data,
		Timestamp: time.Now(),
	}
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(code int, message string, errors interface{}) BaseResponse {
	return BaseResponse{
		Code:      code,
		Message:   message,
		Errors:    errors,
		Timestamp: time.Now(),
	}
}