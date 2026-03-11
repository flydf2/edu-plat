package response

import (
	"time"
)

// StandardResponse 标准响应结构
type StandardResponse struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

// PagedResponse 分页响应结构
type PagedResponse struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data"`
	Total     int64       `json:"total"`
	Page      int         `json:"page"`
	PageSize  int         `json:"pageSize"`
	TotalPage int         `json:"totalPage"`
	Timestamp int64       `json:"timestamp"`
}

// ErrorResponse 错误响应结构
type ErrorResponse struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Error     string `json:"error,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

// Success 成功响应
func Success(data interface{}) *StandardResponse {
	return &StandardResponse{
		Code:      200,
		Message:   "success",
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
}

// SuccessWithMessage 带消息的成功响应
func SuccessWithMessage(message string, data interface{}) *StandardResponse {
	return &StandardResponse{
		Code:      200,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
}

// Error 错误响应
func Error(code int, message string) *ErrorResponse {
	return &ErrorResponse{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().Unix(),
	}
}

// ErrorWithDetail 带详细错误信息的响应
func ErrorWithDetail(code int, message string, err error) *ErrorResponse {
	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}
	return &ErrorResponse{
		Code:      code,
		Message:   message,
		Error:     errMsg,
		Timestamp: time.Now().Unix(),
	}
}

// PagedSuccess 分页成功响应
func PagedSuccess(data interface{}, total int64, page, pageSize int) *PagedResponse {
	totalPage := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPage++
	}

	return &PagedResponse{
		Code:      200,
		Message:   "success",
		Data:      data,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
		TotalPage: totalPage,
		Timestamp: time.Now().Unix(),
	}
}

// 常用状态码
const (
	StatusOK                  = 200
	StatusCreated             = 201
	StatusBadRequest          = 400
	StatusUnauthorized        = 401
	StatusForbidden           = 403
	StatusNotFound            = 404
	StatusMethodNotAllowed    = 405
	StatusConflict            = 409
	StatusUnprocessableEntity = 422
	StatusInternalServerError = 500
	StatusBadGateway          = 502
	StatusServiceUnavailable  = 503
	StatusGatewayTimeout      = 504
)

// 常用错误消息
const (
	MsgSuccess               = "操作成功"
	MsgBadRequest            = "请求参数错误"
	MsgUnauthorized          = "未授权访问"
	MsgForbidden             = "禁止访问"
	MsgNotFound              = "资源不存在"
	MsgMethodNotAllowed      = "请求方法不允许"
	MsgConflict              = "资源冲突"
	MsgUnprocessableEntity   = "请求参数验证失败"
	MsgInternalServerError   = "服务器内部错误"
	MsgServiceUnavailable    = "服务暂时不可用"
	MsgTraceNotFound         = "追踪记录不存在"
	MsgSpanNotFound          = "跨度记录不存在"
	MsgInvalidTraceID        = "无效的追踪ID"
	MsgInvalidSpanID         = "无效的跨度ID"
	MsgTraceAlreadyCompleted = "追踪已完成"
	MsgSpanAlreadyCompleted  = "跨度已完成"
)
