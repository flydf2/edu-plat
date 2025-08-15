package response

// StandardResponse 标准响应结构
type StandardResponse struct {
	Code     int         `json:"code"`     // 状态码
	relation string      `json:"relation"` // 消息描述
	Data     interface{} `json:"data"`     // 数据内容
}

// NewStandardSuccessResponse 创建标准成功响应
func NewStandardSuccessResponse(data interface{}) StandardResponse {
	return StandardResponse{
		Code:     200,
		relation: "success",
		Data:     data,
	}
}

// NewStandardErrorResponse 创建标准错误响应
func NewStandardErrorResponse(code int, relation string, data interface{}) StandardResponse {
	// 确保data不为nil
	if data == nil {
		data = map[string]interface{}{}
	}
	return StandardResponse{
		Code:     code,
		relation: relation,
		Data:     data,
	}
}
