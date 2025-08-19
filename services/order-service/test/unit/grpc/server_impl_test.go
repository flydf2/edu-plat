package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/grpc"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/grpc/server"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/order-service/test/unit/mocks"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestCreateOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderService := mocks.NewMockOrderService(ctrl)
	mockLogger, _ := zap.NewDevelopment()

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

	// 设置模拟期望
	mockOrderService.EXPECT().CreateOrder(gomock.Any(), int64(123), int64(456), 100.0, gomock.Any(), gomock.Any()).Return(expectedOrder, nil)

	// 创建gRPC服务
	s := grpc.NewOrderServer(mockOrderService, mockLogger)

	// 准备请求
	req := &server.CreateOrderRequest{
		UserId:      123,
		CourseId:    456,
		TotalAmount: 100.0,
		StartTime:   timestamppb.New(testTime),
		EndTime:     timestamppb.New(testTime.Add(24 * time.Hour)),
	}

	// 调用方法
	resp, err := s.CreateOrder(context.Background(), req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), resp.OrderId)
	assert.Equal(t, float64(100.0), resp.TotalAmount)
	assert.Equal(t, "pending", resp.Status)
	assert.Equal(t, "unpaid", resp.PaymentStatus)
}

func TestGetOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderService := mocks.NewMockOrderService(ctrl)
	mockLogger, _ := zap.NewDevelopment()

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

	// 设置模拟期望
	mockOrderService.EXPECT().GetOrder(gomock.Any(), int64(1)).Return(expectedOrder, nil)

	// 创建订单项数据
	expectedItems := []*model.OrderItem{
		{
			ID:          1,
			OrderID:     1,
			CourseID:    456,
			CourseName:  "Test Course",
			TeacherID:   789,
			TeacherName: "Test Teacher",
			Price:       100.0,
			Quantity:    1,
		},
	}
	mockOrderService.EXPECT().GetOrderItemsByOrderID(gomock.Any(), int64(1)).Return(expectedItems, nil)

	// 创建gRPC服务
	s := grpc.NewOrderServer(mockOrderService, mockLogger)

	// 准备请求
	req := &server.GetOrderRequest{
		OrderId: 1,
	}

	// 调用方法
	resp, err := s.GetOrder(context.Background(), req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), resp.Order.Id)
	assert.Equal(t, int64(123), resp.Order.UserId)
	assert.Equal(t, int64(456), resp.Order.CourseId)
	assert.Equal(t, float64(100.0), resp.Order.TotalAmount)
	assert.Equal(t, "pending", resp.Order.Status)
	assert.Equal(t, "unpaid", resp.Order.PaymentStatus)

	// 验证订单项
	assert.Len(t, resp.OrderItems, len(expectedItems))
	assert.Equal(t, int64(1), resp.OrderItems[0].Id)
	assert.Equal(t, int64(456), resp.OrderItems[0].CourseId)
	assert.Equal(t, "Test Course", resp.OrderItems[0].CourseName)
	assert.Equal(t, float64(100.0), resp.OrderItems[0].Price)
}

func TestCancelOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderService := mocks.NewMockOrderService(ctrl)
	mockLogger, _ := zap.NewDevelopment()

	// 设置模拟期望
	mockOrderService.EXPECT().CancelOrder(gomock.Any(), int64(1)).Return(nil)

	// 创建gRPC服务
	s := grpc.NewOrderServer(mockOrderService, mockLogger)

	// 准备请求
	req := &server.CancelOrderRequest{
		OrderId: 1,
	}

	// 调用方法
	resp, err := s.CancelOrder(context.Background(), req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.IsType(t, &emptypb.Empty{}, resp)
}

func TestCancelOrder_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderService := mocks.NewMockOrderService(ctrl)
	mockLogger, _ := zap.NewDevelopment()

	// 设置模拟期望
	mockOrderService.EXPECT().CancelOrder(gomock.Any(), int64(1)).Return(status.Errorf(codes.NotFound, "order not found"))

	// 创建gRPC服务
	s := grpc.NewOrderServer(mockOrderService, mockLogger)

	// 准备请求
	req := &server.CancelOrderRequest{
		OrderId: 1,
	}

	// 调用方法
	resp, err := s.CancelOrder(context.Background(), req)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, resp)
	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())
	assert.Equal(t, "order not found", st.Message())
}