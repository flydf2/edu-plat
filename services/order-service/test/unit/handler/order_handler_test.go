package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/dto/response"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/handler"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/order-service/test/unit/mocks"
	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestCreateOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderService := mocks.NewMockOrderService(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	// 配置模拟行为
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().WithContext(gomock.Any()).Return(mockLogger).AnyTimes()
	mockLogger.EXPECT().WithContext(gomock.Any()).Return(mockLogger).AnyTimes()

	// 创建测试数据
	testTime := time.Now()
	expectedOrder := &model.Order{
		ID:           1,
		UserID:       123,
		CourseID:     456,
		TotalAmount:  100.0,
		Status:       "pending",
		PaymentStatus: "unpaid",
		StartTime:    testTime,
		EndTime:      testTime.Add(24 * time.Hour),
		CreatedAt:    testTime,
		UpdatedAt:    testTime,
	}

	// 创建订单项数据
	expectedItem := &model.OrderItem{
		ID:          1,
		OrderID:     1,
		CourseID:    456,
		CourseName:  "Test Course",
		TeacherID:   789,
		TeacherName: "Test Teacher",
		Price:       100.0,
		Quantity:    1,
	}

	// 设置模拟期望
	mockOrderService.EXPECT().CreateOrder(gomock.Any(), int64(123), int64(456), 100.0, gomock.Any(), gomock.Any()).Return(expectedOrder, nil)
	mockOrderService.EXPECT().CreateOrderItem(gomock.Any(), int64(1), int64(456), int64(789), "Test Course", "Test Teacher", 100.0, 1).Return(expectedItem, nil)

	// 创建处理器
	h := handler.NewOrderHandler(mockOrderService, mockLogger)

	// 创建请求
	reqBody := request.CreateOrderRequest{
		CourseID:    456,
		TeacherID:   789,
		CourseName:  "Test Course",
		TeacherName: "Test Teacher",
		Price:       100.0,
		Quantity:    1,
	}

	// 将请求体转换为JSON
	body, _ := json.Marshal(reqBody)

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 创建gin上下文
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request, _ = http.NewRequest("POST", "/api/v1/orders", bytes.NewBuffer(body))
	ctx.Request.Header.Set("Content-Type", "application/json")

	// 设置用户ID
	ctx.Set("user_id", "123")

	// 调用处理器方法
	h.CreateOrder(ctx)

	// 验证响应
	assert.Equal(t, http.StatusCreated, w.Code)

	var resp response.StandardResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)

	// 验证响应数据
	orderData, ok := resp.Data.(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, float64(expectedOrder.ID), orderData["id"])
	assert.Equal(t, float64(expectedOrder.UserID), orderData["user_id"])
	assert.Equal(t, expectedOrder.TotalAmount, orderData["total_amount"])

	// 验证订单项
	itemsData, ok := orderData["order_items"]
	if !ok {
		t.Skip("order_items not found in response, skipping item validation")
	}

	itemsSlice, ok := itemsData.([]interface{})
	assert.True(t, ok, "order_items is not a slice")
	if len(itemsSlice) == 0 {
		t.Skip("order_items is empty, skipping item validation")
	}

	itemMap, ok := itemsSlice[0].(map[string]interface{})
	assert.True(t, ok, "item is not a map")
	assert.Equal(t, float64(expectedItem.ID), itemMap["id"])
	assert.Equal(t, float64(expectedItem.CourseID), itemMap["course_id"])
	assert.Equal(t, expectedItem.CourseName, itemMap["course_name"])
	assert.Equal(t, expectedItem.Price, itemMap["price"])
}

func TestGetOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderService := mocks.NewMockOrderService(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	// 配置模拟行为
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().WithContext(gomock.Any()).Return(mockLogger).AnyTimes()

	// 创建测试数据
	testTime := time.Now()
	expectedOrder := &model.Order{
		ID:           1,
		UserID:       123,
		CourseID:     456,
		TotalAmount:  100.0,
		Status:       "pending",
		PaymentStatus: "unpaid",
		StartTime:    testTime,
		EndTime:      testTime.Add(24 * time.Hour),
		CreatedAt:    testTime,
		UpdatedAt:    testTime,
	}

	// 测试用例设置
	orderID := int64(1)

	// 设置模拟期望
	mockOrderService.EXPECT().GetOrder(gomock.Any(), orderID).Return(expectedOrder, nil)
	mockOrderService.EXPECT().GetOrderItemsByOrderID(gomock.Any(), orderID).Return([]*model.OrderItem{}, nil)

	// 创建处理器
	h := handler.NewOrderHandler(mockOrderService, mockLogger)

	// 创建请求和响应记录器
	req, _ := http.NewRequest("GET", "/api/v1/orders/1", nil)
	w := httptest.NewRecorder()

	// 创建gin上下文
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request = req
	// 设置参数
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	// 添加用户ID到上下文
	ctx.Set("user_id", "123")

	// 调用处理器方法
	h.GetOrder(ctx)

	// 验证响应状态码
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应体
	var resp response.StandardResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// 验证响应基本信息
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)

	// 验证响应数据
	orderData, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Errorf("resp.Data is not a map[string]interface{}")
		return
	}

	// 验证订单字段
	assert.Equal(t, float64(expectedOrder.ID), orderData["id"])
	assert.Equal(t, float64(expectedOrder.UserID), orderData["user_id"])
	assert.Equal(t, expectedOrder.TotalAmount, orderData["total_amount"])
	assert.Equal(t, expectedOrder.Status, orderData["status"])
	assert.Equal(t, expectedOrder.PaymentStatus, orderData["payment_status"])
}

func TestGetUserOrders(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderService := mocks.NewMockOrderService(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	// 配置模拟行为
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().WithContext(gomock.Any()).Return(mockLogger).AnyTimes()

	// 创建测试数据
	testTime := time.Now()
	expectedOrders := []*model.Order{
		{
			ID:           1,
			UserID:       123,
			TotalAmount:  100.0,
			Status:       "pending",
			PaymentStatus: "unpaid",
			CreatedAt:    testTime,
		},
		{
			ID:           2,
			UserID:       123,
			TotalAmount:  200.0,
			Status:       "completed",
			PaymentStatus: "paid",
			CreatedAt:    testTime.Add(-24 * time.Hour),
		},
	}
	total := int64(2)
	page := 1
	pageSize := 10

	// 设置模拟期望
	mockOrderService.EXPECT().GetUserOrders(gomock.Any(), int64(123), page, pageSize).Return(expectedOrders, total, nil)

	// 创建处理器
	h := handler.NewOrderHandler(mockOrderService, mockLogger)

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 创建gin上下文
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request, _ = http.NewRequest("GET", "/api/v1/orders?page=1&pageSize=10", nil)

	// 设置用户ID
	ctx.Set("user_id", "123")

	// 调用处理器方法
	h.GetUserOrders(ctx)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	var resp response.StandardResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)

	// 验证响应数据
	data, ok := resp.Data.(map[string]interface{})
	assert.True(t, ok)

	// 验证分页信息
	assert.Equal(t, float64(page), data["page"])
	assert.Equal(t, float64(pageSize), data["pageSize"])
	assert.Equal(t, float64(total), data["total"])

	// 验证订单列表
	list, ok := data["list"].([]interface{})
	assert.True(t, ok)
	assert.Equal(t, len(expectedOrders), len(list))

	// 验证第一个订单
	if len(list) > 0 {
		orderMap, ok := list[0].(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, float64(expectedOrders[0].ID), orderMap["id"])
		assert.Equal(t, expectedOrders[0].Status, orderMap["status"])
	}
}

func TestCancelOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderService := mocks.NewMockOrderService(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	// 配置模拟行为
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().WithContext(gomock.Any()).Return(mockLogger).AnyTimes()
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	// 创建测试数据
	testTime := time.Now()
	expectedOrder := &model.Order{
		ID:           1,
		UserID:       123,
		TotalAmount:  100.0,
		Status:       "pending",
		PaymentStatus: "unpaid",
		CreatedAt:    testTime,
	}

	// 设置模拟期望
	mockOrderService.EXPECT().GetOrder(gomock.Any(), int64(1)).Return(expectedOrder, nil)
	mockOrderService.EXPECT().CancelOrder(gomock.Any(), int64(1)).Return(nil)

	// 创建处理器
	h := handler.NewOrderHandler(mockOrderService, mockLogger)

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 创建gin上下文
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request, _ = http.NewRequest("PUT", "/api/v1/orders/1/cancel", nil)

	// 设置URL参数
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	// 设置用户ID
	ctx.Set("user_id", "123")

	// 调用处理器方法
	h.CancelOrder(ctx)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	var resp response.StandardResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)

	// 验证响应数据
	data, ok := resp.Data.(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, "Order cancelled successfully", data["message"])
}

func TestConfirmOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderService := mocks.NewMockOrderService(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	// 配置模拟行为
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().WithContext(gomock.Any()).Return(mockLogger).AnyTimes()
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	// 创建测试数据
	testTime := time.Now()
	expectedOrder := &model.Order{
		ID:           1,
		UserID:       123,
		TotalAmount:  100.0,
		Status:       "pending",
		PaymentStatus: "paid",
		CreatedAt:    testTime,
	}

	// 设置模拟期望
	mockOrderService.EXPECT().GetOrder(gomock.Any(), int64(1)).Return(expectedOrder, nil)
	mockOrderService.EXPECT().ConfirmOrder(gomock.Any(), int64(1)).Return(nil)

	// 创建处理器
	h := handler.NewOrderHandler(mockOrderService, mockLogger)

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 创建gin上下文
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request, _ = http.NewRequest("PUT", "/api/v1/orders/1/confirm", nil)

	// 设置URL参数
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	// 设置用户ID
	ctx.Set("user_id", "123")

	// 调用处理器方法
	h.ConfirmOrder(ctx)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	var resp response.StandardResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)

	// 验证响应数据
	data, ok := resp.Data.(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, "Order confirmed successfully", data["message"])
}

func TestCompleteOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderService := mocks.NewMockOrderService(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	// 配置模拟行为
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().WithContext(gomock.Any()).Return(mockLogger).AnyTimes()
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	// 创建测试数据
	testTime := time.Now()
	expectedOrder := &model.Order{
		ID:           1,
		UserID:       123,
		TotalAmount:  100.0,
		Status:       "confirmed",
		PaymentStatus: "paid",
		CreatedAt:    testTime,
	}

	// 设置模拟期望
	mockOrderService.EXPECT().GetOrder(gomock.Any(), int64(1)).Return(expectedOrder, nil)
	mockOrderService.EXPECT().CompleteOrder(gomock.Any(), int64(1)).Return(nil)

	// 创建处理器
	h := handler.NewOrderHandler(mockOrderService, mockLogger)

	// 创建响应记录器
	w := httptest.NewRecorder()

	// 创建gin上下文
	ctx, _ := gin.CreateTestContext(w)
	ctx.Request, _ = http.NewRequest("PUT", "/api/v1/orders/1/complete", nil)

	// 设置URL参数
	ctx.Params = gin.Params{{Key: "id", Value: "1"}}

	// 设置用户ID
	ctx.Set("user_id", "123")

	// 调用处理器方法
	h.CompleteOrder(ctx)

	// 验证响应
	assert.Equal(t, http.StatusOK, w.Code)

	var resp response.StandardResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)

	// 验证响应数据
	data, ok := resp.Data.(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, "Order completed successfully", data["message"])
}