package response

import "time"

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

// OrderItemResponse 订单项目响应结构体
type OrderItemResponse struct {
	ID          int64   `json:"id"`
	CourseID    int64   `json:"course_id"`
	CourseName  string  `json:"course_name"`
	TeacherID   int64   `json:"teacher_id"`
	TeacherName string  `json:"teacher_name"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	TotalPrice  float64 `json:"total_price"`
}

// OrderResponse 订单响应结构体
type OrderResponse struct {
	ID            int64                `json:"id"`
	UserID        int64                `json:"user_id"`
	TotalAmount   float64              `json:"total_amount"`
	Status        string               `json:"status"`
	PaymentStatus string               `json:"payment_status"`
	PaymentMethod string               `json:"payment_method"`
	TransactionID string               `json:"transaction_id"`
	StartTime     time.Time            `json:"start_time"`
	EndTime       time.Time            `json:"end_time"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
	OrderItems    []*OrderItemResponse `json:"order_items"`
}
