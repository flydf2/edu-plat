package unit

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/payment-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockPaymentRepository 实现了repository.PaymentRepository接口
// 用于测试目的
type MockPaymentRepository struct {
	mock.Mock
}

// Create 模拟创建支付记录
func (m *MockPaymentRepository) Create(ctx context.Context, payment *model.Payment) error {
	args := m.Called(ctx, payment)
	return args.Error(0)
}

// GetByTransactionID 模拟根据交易ID获取支付记录
func (m *MockPaymentRepository) GetByTransactionID(ctx context.Context, transactionID string) (*model.Payment, error) {
	args := m.Called(ctx, transactionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Payment), args.Error(1)
}

// GetByID 模拟根据ID获取支付记录
func (m *MockPaymentRepository) GetByID(ctx context.Context, paymentID int64) (*model.Payment, error) {
	args := m.Called(ctx, paymentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Payment), args.Error(1)
}

// GetByOrderID 模拟根据订单ID获取支付记录
func (m *MockPaymentRepository) GetByOrderID(ctx context.Context, orderID int64) ([]*model.Payment, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).([]*model.Payment), args.Error(1)
}

// GetByUserID 模拟根据用户ID获取支付记录
func (m *MockPaymentRepository) GetByUserID(ctx context.Context, userID int64) ([]*model.Payment, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]*model.Payment), args.Error(1)
}

// Update 模拟更新支付记录
func (m *MockPaymentRepository) Update(ctx context.Context, payment *model.Payment) error {
	args := m.Called(ctx, payment)
	return args.Error(0)
}

// UpdateRefundAmount 模拟更新退款金额
func (m *MockPaymentRepository) UpdateRefundAmount(ctx context.Context, paymentID int64, refundAmount float64) error {
	args := m.Called(ctx, paymentID, refundAmount)
	return args.Error(0)
}

// UpdateStatus 模拟更新支付状态
func (m *MockPaymentRepository) UpdateStatus(ctx context.Context, paymentID int64, status model.PaymentStatus) error {
	args := m.Called(ctx, paymentID, status)
	return args.Error(0)
}

// TestCreatePayment 测试CreatePayment方法
func TestCreatePayment(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepository)

	// 设置测试数据
	payment := &model.Payment{
		OrderID:   123,
		UserID:    456,
		Amount:    100.00,
		Status:    model.PaymentStatusUnpaid,
		Channel:   model.PaymentChannelWechat,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 设置模拟行为
	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.Payment")).Return(nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	newPayment, err := paymentService.CreatePayment(context.Background(), payment.OrderID, payment.UserID, payment.Amount, payment.Channel)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, newPayment)
	assert.Equal(t, int64(payment.UserID), newPayment.UserID)
	assert.Equal(t, int64(payment.OrderID), newPayment.OrderID)
	assert.Equal(t, payment.Amount, newPayment.Amount)
	assert.Equal(t, model.PaymentStatusUnpaid, newPayment.Status)
	assert.Equal(t, model.PaymentChannelWechat, newPayment.Channel)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestCreatePaymentInvalidParams 测试CreatePayment方法的无效参数
func TestCreatePaymentInvalidParams(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepository)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 测试用例：无效的orderID
	payment, err := paymentService.CreatePayment(context.Background(), 0, 456, 100.00, model.PaymentChannelWechat)
	assert.Error(t, err)
	assert.Nil(t, payment)
	assert.Equal(t, "无效的支付参数", err.Error())

	// 测试用例：无效的userID
	payment, err = paymentService.CreatePayment(context.Background(), 123, 0, 100.00, model.PaymentChannelWechat)
	assert.Error(t, err)
	assert.Nil(t, payment)
	assert.Equal(t, "无效的支付参数", err.Error())

	// 测试用例：无效的amount
	payment, err = paymentService.CreatePayment(context.Background(), 123, 456, 0, model.PaymentChannelWechat)
	assert.Error(t, err)
	assert.Nil(t, payment)
	assert.Equal(t, "无效的支付参数", err.Error())
}

// TestGetPayment 测试GetPayment方法
func TestGetPayment(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepository)

	// 设置测试数据
	payment := &model.Payment{
		ID:        1,
		OrderID:   123,
		UserID:    456,
		Amount:    100.00,
		Status:    model.PaymentStatusUnpaid,
		Channel:   model.PaymentChannelWechat,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, int64(1)).Return(payment, nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	retrievedPayment, err := paymentService.GetPayment(context.Background(), 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, retrievedPayment)
	assert.Equal(t, int64(1), retrievedPayment.ID)
	assert.Equal(t, int64(123), retrievedPayment.OrderID)
	assert.Equal(t, int64(456), retrievedPayment.UserID)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestGetPaymentNotFound 测试GetPayment方法查询不存在的支付
func TestGetPaymentNotFound(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepository)

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, int64(999)).Return(nil, errors.New("支付记录不存在"))

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	payment, err := paymentService.GetPayment(context.Background(), 999)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, payment)
	assert.Equal(t, "支付记录不存在", err.Error())

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}
