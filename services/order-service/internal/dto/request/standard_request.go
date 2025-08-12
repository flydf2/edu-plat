package request

// CreateOrderRequest 创建订单请求结构体
type CreateOrderRequest struct {
	CourseID    int64   `json:"course_id" binding:"required"`
	TeacherID   int64   `json:"teacher_id" binding:"required"`
	CourseName  string  `json:"course_name" binding:"required"`
	TeacherName string  `json:"teacher_name" binding:"required"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Quantity    int     `json:"quantity" binding:"required,gt=0"`
}

// PaymentCallbackRequest 支付回调请求结构体
type PaymentCallbackRequest struct {
	OrderID       int64   `json:"order_id" binding:"required"`
	PaymentMethod string  `json:"payment_method" binding:"required"`
	TransactionID string  `json:"transaction_id" binding:"required"`
	Success       bool    `json:"success" binding:"required"`
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	Timestamp     int64   `json:"timestamp" binding:"required"`
	Signature     string  `json:"signature" binding:"required"`
}
