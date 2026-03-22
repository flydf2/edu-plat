package dto

// APIResponse 通用API响应结构
// @Description 系统统一的API响应格式
type APIResponse struct {
	Code    int         `json:"code"`    // 响应码
	Message string      `json:"message"` // 响应消息
	Data    interface{} `json:"data"`    // 响应数据
}

// NewAPIResponse 创建新的API响应
// @Description 创建一个统一格式的API响应
// @Param code 响应状态码
// @Param message 响应消息
// @Param data 响应数据
// @Return APIResponse 统一响应结构
func NewAPIResponse(code int, message string, data interface{}) APIResponse {
	return APIResponse{
		Code:    code,
		Message: message,
		Data:    data,
	}
}
