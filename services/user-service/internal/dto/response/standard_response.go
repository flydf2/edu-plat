package response

// StandardResponse 标准响应结构
type StandardResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// NewStandardSuccessResponse 创建标准成功响应
func NewStandardSuccessResponse(data interface{}) StandardResponse {
	return StandardResponse{
		Code:    200,
		Message: "success",
		Data:    data,
	}
}

// NewStandardErrorResponse 创建标准错误响应
func NewStandardErrorResponse(code int, message string, data interface{}) StandardResponse {
	// 确保data不为nil
	if data == nil {
		data = map[string]interface{}{}
	}
	return StandardResponse{
		Code:    code,
		Message: message,
		Data:    data,
	}
}