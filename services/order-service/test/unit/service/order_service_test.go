package service

import (
	"context"
	"testing"
	"time"

	"github.com/edt-platform/service-edt-plat/services/order-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/order-service/internal/service"
	"github.com/edt-platform/service-edt-plat/services/order-service/test/unit/mocks"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestCreateOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderRepo := mocks.NewMockOrderRepository(ctrl)
	mockOrderItemRepo := mocks.NewMockOrderItemRepository(ctrl)
	mockRefundRepo := mocks.NewMockRefundRepository(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	// 配置模拟行为
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any()).AnyTimes()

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
	mockOrderRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(expectedOrder, nil)

	// 创建服务
	s := service.NewOrderService(mockOrderRepo, mockOrderItemRepo, mockRefundRepo, mockLogger, nil)

	// 调用方法
	order, err := s.CreateOrder(context.Background(), int64(123), int64(456), 100.0, testTime, testTime.Add(24 * time.Hour))

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, int64(1), order.ID)
	assert.Equal(t, int64(123), order.UserID)
	assert.Equal(t, int64(456), order.CourseID)
	assert.Equal(t, 100.0, order.TotalAmount)
	assert.Equal(t, "pending", order.Status)
	assert.Equal(t, "unpaid", order.PaymentStatus)
}

func TestGetOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderRepo := mocks.NewMockOrderRepository(ctrl)
	mockOrderItemRepo := mocks.NewMockOrderItemRepository(ctrl)
	mockRefundRepo := mocks.NewMockRefundRepository(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	// 配置模拟行为
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any()).AnyTimes()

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
	mockOrderRepo.EXPECT().GetByID(gomock.Any(), int64(1)).Return(expectedOrder, nil)

	// 创建服务
	s := service.NewOrderService(mockOrderRepo, mockOrderItemRepo, mockRefundRepo, mockLogger, nil)

	// 调用方法
	order, err := s.GetOrder(context.Background(), int64(1))

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, int64(1), order.ID)
	assert.Equal(t, int64(123), order.UserID)
	assert.Equal(t, int64(456), order.CourseID)
	assert.Equal(t, 100.0, order.TotalAmount)
}

func TestCancelOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// 创建模拟对象
	mockOrderRepo := mocks.NewMockOrderRepository(ctrl)
	mockOrderItemRepo := mocks.NewMockOrderItemRepository(ctrl)
	mockRefundRepo := mocks.NewMockRefundRepository(ctrl)
	mockLogger := mocks.NewMockLogger(ctrl)

	// 配置模拟行为
	mockLogger.EXPECT().Error(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any()).AnyTimes()

	// 设置模拟期望
	mockOrderRepo.EXPECT().UpdateStatus(gomock.Any(), int64(1), "cancelled").Return(nil)

	// 创建服务
	s := service.NewOrderService(mockOrderRepo, mockOrderItemRepo, mockRefundRepo, mockLogger, nil)

	// 调用方法
	err := s.CancelOrder(context.Background(), int64(1))

	// 验证结果
	assert.NoError(t, err)
}