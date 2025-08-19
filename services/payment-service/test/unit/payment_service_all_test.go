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

// MockPaymentRepositoryAll 实现了repository.PaymentRepository接口
// 用于测试目的
type MockPaymentRepositoryAll struct {
	mock.Mock
}

// Create 模拟创建支付记录
func (m *MockPaymentRepositoryAll) Create(ctx context.Context, payment *model.Payment) error {
	args := m.Called(ctx, payment)
	return args.Error(0)
}

// GetByTransactionID 模拟根据交易ID获取支付记录
func (m *MockPaymentRepositoryAll) GetByTransactionID(ctx context.Context, transactionID string) (*model.Payment, error) {
	args := m.Called(ctx, transactionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Payment), args.Error(1)
}

// GetByID 模拟根据ID获取支付记录
func (m *MockPaymentRepositoryAll) GetByID(ctx context.Context, paymentID int64) (*model.Payment, error) {
	args := m.Called(ctx, paymentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Payment), args.Error(1)
}

// GetByOrderID 模拟根据订单ID获取支付记录
func (m *MockPaymentRepositoryAll) GetByOrderID(ctx context.Context, orderID int64) ([]*model.Payment, error) {
	args := m.Called(ctx, orderID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Payment), args.Error(1)
}

// GetByUserID 模拟根据用户ID获取支付记录
func (m *MockPaymentRepositoryAll) GetByUserID(ctx context.Context, userID int64) ([]*model.Payment, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Payment), args.Error(1)
}

// Update 模拟更新支付记录
func (m *MockPaymentRepositoryAll) Update(ctx context.Context, payment *model.Payment) error {
	args := m.Called(ctx, payment)
	return args.Error(0)
}

// UpdateRefundAmount 模拟更新退款金额
func (m *MockPaymentRepositoryAll) UpdateRefundAmount(ctx context.Context, paymentID int64, refundAmount float64) error {
	args := m.Called(ctx, paymentID, refundAmount)
	return args.Error(0)
}

// UpdateStatus 模拟更新支付状态
func (m *MockPaymentRepositoryAll) UpdateStatus(ctx context.Context, paymentID int64, status model.PaymentStatus) error {
	args := m.Called(ctx, paymentID, status)
	return args.Error(0)
}

// TestGetPaymentsByOrderID 测试GetPaymentsByOrderID方法
func TestGetPaymentsByOrderID(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置测试数据
	now := time.Now()
	payments := []*model.Payment{
		{
			ID:        1,
			OrderID:   123,
			UserID:    456,
			Amount:    100.00,
			Status:    model.PaymentStatusPaid,
			Channel:   model.PaymentChannelWechat,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:        2,
			OrderID:   123,
			UserID:    456,
			Amount:    50.00,
			Status:    model.PaymentStatusUnpaid,
			Channel:   model.PaymentChannelAlipay,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	// 设置模拟行为
	mockRepo.On("GetByOrderID", mock.Anything, int64(123)).Return(payments, nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	retrievedPayments, err := paymentService.GetPaymentsByOrderID(context.Background(), 123)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, retrievedPayments)
	assert.Len(t, retrievedPayments, 2)
	assert.Equal(t, int64(123), retrievedPayments[0].OrderID)
	assert.Equal(t, int64(123), retrievedPayments[1].OrderID)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestGetPaymentsByUserID 测试GetPaymentsByUserID方法
func TestGetPaymentsByUserID(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置测试数据
	now := time.Now()
	payments := []*model.Payment{
		{
			ID:        1,
			OrderID:   123,
			UserID:    456,
			Amount:    100.00,
			Status:    model.PaymentStatusPaid,
			Channel:   model.PaymentChannelWechat,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			ID:        2,
			OrderID:   456,
			UserID:    456,
			Amount:    50.00,
			Status:    model.PaymentStatusUnpaid,
			Channel:   model.PaymentChannelAlipay,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	// 设置模拟行为
	mockRepo.On("GetByUserID", mock.Anything, int64(456)).Return(payments, nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	retrievedPayments, err := paymentService.GetPaymentsByUserID(context.Background(), 456)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, retrievedPayments)
	assert.Len(t, retrievedPayments, 2)
	assert.Equal(t, int64(456), retrievedPayments[0].UserID)
	assert.Equal(t, int64(456), retrievedPayments[1].UserID)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestHandlePaymentResult 测试HandlePaymentResult方法
func TestHandlePaymentResult(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置测试数据
	now := time.Now()
	paymentTime := now.Add(-time.Hour)
	payment := &model.Payment{
		ID:        1,
		OrderID:   123,
		UserID:    456,
		Amount:    100.00,
		Status:    model.PaymentStatusUnpaid,
		Channel:   model.PaymentChannelWechat,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 测试成功支付
	mockRepo.On("GetByID", mock.Anything, int64(1)).Return(payment, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.Payment")).Return(nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试 - 成功支付
	err := paymentService.HandlePaymentResult(context.Background(), 1, "txn123", "chnl456", true, paymentTime)

	// 验证结果
	assert.NoError(t, err)
	assert.Equal(t, model.PaymentStatusPaid, payment.Status)
	assert.Equal(t, "txn123", payment.TransactionID)
	assert.Equal(t, "chnl456", payment.ChannelTradeNo)
	assert.NotNil(t, payment.PaymentTime)
	assert.Equal(t, paymentTime, *payment.PaymentTime)

	// 测试失败支付
	payment.Status = model.PaymentStatusUnpaid
	err = paymentService.HandlePaymentResult(context.Background(), 1, "txn123", "chnl456", false, paymentTime)

	// 验证结果
	assert.NoError(t, err)
	assert.Equal(t, model.PaymentStatusFailed, payment.Status)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestHandlePaymentResultNotFound 测试HandlePaymentResult方法处理不存在的支付
func TestHandlePaymentResultNotFound(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, int64(999)).Return(nil, errors.New("支付记录不存在"))

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	now := time.Now()
	err := paymentService.HandlePaymentResult(context.Background(), 999, "txn123", "chnl456", true, now)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, "支付记录不存在", err.Error())

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestInitiateRefund 测试InitiateRefund方法
func TestInitiateRefund(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置测试数据
	now := time.Now()
	payment := &model.Payment{
		ID:          1,
		OrderID:     123,
		UserID:      456,
		Amount:      100.00,
		Status:      model.PaymentStatusPaid,
		Channel:     model.PaymentChannelWechat,
		RefundAmount: 0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, int64(1)).Return(payment, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.Payment")).Return(nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	err := paymentService.InitiateRefund(context.Background(), 1, 50.00, "退款测试")

	// 验证结果
	assert.NoError(t, err)
	assert.Equal(t, model.PaymentStatusRefunding, payment.Status)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestInitiateRefundInvalidStatus 测试InitiateRefund方法处理无效状态
func TestInitiateRefundInvalidStatus(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置测试数据
	now := time.Now()
	payment := &model.Payment{
		ID:          1,
		OrderID:     123,
		UserID:      456,
		Amount:      100.00,
		Status:      model.PaymentStatusUnpaid,
		Channel:     model.PaymentChannelWechat,
		RefundAmount: 0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, int64(1)).Return(payment, nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	err := paymentService.InitiateRefund(context.Background(), 1, 50.00, "退款测试")

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, "支付状态不允许退款", err.Error())

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestInitiateRefundInvalidAmount 测试InitiateRefund方法处理无效金额
func TestInitiateRefundInvalidAmount(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置测试数据
	now := time.Now()
	payment := &model.Payment{
		ID:          1,
		OrderID:     123,
		UserID:      456,
		Amount:      100.00,
		Status:      model.PaymentStatusPaid,
		Channel:     model.PaymentChannelWechat,
		RefundAmount: 0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, int64(1)).Return(payment, nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试 - 退款金额为0
	err := paymentService.InitiateRefund(context.Background(), 1, 0, "退款测试")
	assert.Error(t, err)
	assert.Equal(t, "无效的退款金额", err.Error())

	// 执行测试 - 退款金额超过支付金额
	err = paymentService.InitiateRefund(context.Background(), 1, 150.00, "退款测试")
	assert.Error(t, err)
	assert.Equal(t, "无效的退款金额", err.Error())

	// 执行测试 - 退款金额超过剩余可退金额
	payment.RefundAmount = 60.00
	err = paymentService.InitiateRefund(context.Background(), 1, 50.00, "退款测试")
	assert.Error(t, err)
	assert.Equal(t, "退款金额已超过支付金额", err.Error())

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestHandleRefundResult 测试HandleRefundResult方法
func TestHandleRefundResult(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置测试数据
	now := time.Now()
	payment := &model.Payment{
		ID:          1,
		OrderID:     123,
		UserID:      456,
		Amount:      100.00,
		Status:      model.PaymentStatusRefunding,
		Channel:     model.PaymentChannelWechat,
		RefundAmount: 0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// 设置模拟行为 - 部分退款
	mockRepo.On("GetByID", mock.Anything, int64(1)).Return(payment, nil)
	mockRepo.On("UpdateRefundAmount", mock.Anything, int64(1), 50.00).Run(func(args mock.Arguments) {
		payment.RefundAmount = 50.00
	}).Return(nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.Payment")).Run(func(args mock.Arguments) {
		updatedPayment := args.Get(1).(*model.Payment)
		payment.Status = updatedPayment.Status
		payment.UpdatedAt = updatedPayment.UpdatedAt
	}).Return(nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试 - 部分退款成功
	err := paymentService.HandleRefundResult(context.Background(), 1, true, 50.00)

	// 验证结果
	assert.NoError(t, err)
	assert.Equal(t, 50.00, payment.RefundAmount)
	assert.Equal(t, model.PaymentStatusRefunding, payment.Status)

	// 设置模拟行为 - 全额退款
	mockRepo.On("UpdateRefundAmount", mock.Anything, int64(1), 100.00).Run(func(args mock.Arguments) {
		payment.RefundAmount = 100.00
	}).Return(nil)

	// 执行测试 - 全额退款成功
	err = paymentService.HandleRefundResult(context.Background(), 1, true, 50.00)

	// 验证结果
	assert.NoError(t, err)
	assert.Equal(t, 100.00, payment.RefundAmount)
	assert.Equal(t, model.PaymentStatusRefunded, payment.Status)

	// 测试退款失败
	payment = &model.Payment{
		ID:          1,
		OrderID:     123,
		UserID:      456,
		Amount:      100.00,
		Status:      model.PaymentStatusRefunding,
		Channel:     model.PaymentChannelWechat,
		RefundAmount: 50.00,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	mockRepo.On("GetByID", mock.Anything, int64(1)).Return(payment, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.Payment")).Run(func(args mock.Arguments) {
		updatedPayment := args.Get(1).(*model.Payment)
		payment.Status = updatedPayment.Status
		payment.UpdatedAt = updatedPayment.UpdatedAt
	}).Return(nil)

	err = paymentService.HandleRefundResult(context.Background(), 1, false, 50.00)

	// 验证结果
	assert.NoError(t, err)
	assert.Equal(t, model.PaymentStatusPaid, payment.Status)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestGetPaymentStatus 测试GetPaymentStatus方法
func TestGetPaymentStatus(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置测试数据
	now := time.Now()
	payment := &model.Payment{
		ID:        1,
		OrderID:   123,
		UserID:    456,
		Amount:    100.00,
		Status:    model.PaymentStatusPaid,
		Channel:   model.PaymentChannelWechat,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, int64(1)).Return(payment, nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	status, err := paymentService.GetPaymentStatus(context.Background(), 1)

	// 验证结果
	assert.NoError(t, err)
	assert.Equal(t, model.PaymentStatusPaid, status)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestGetPaymentStatusNotFound 测试GetPaymentStatus方法查询不存在的支付
func TestGetPaymentStatusNotFound(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, int64(999)).Return(nil, errors.New("支付记录不存在"))

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	status, err := paymentService.GetPaymentStatus(context.Background(), 999)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, "支付记录不存在", err.Error())
	assert.Equal(t, model.PaymentStatus(""), status)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestConfirmOfflinePayment 测试ConfirmOfflinePayment方法
func TestConfirmOfflinePayment(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置测试数据
	now := time.Now()
	payments := []*model.Payment{
		{
			ID:        1,
			OrderID:   123,
			UserID:    456,
			Amount:    100.00,
			Status:    model.PaymentStatusUnpaid,
			Channel:   model.PaymentChannelOffline,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	// 设置模拟行为
	mockRepo.On("GetByOrderID", mock.Anything, int64(123)).Return(payments, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.Payment")).Return(nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	confirmedPayment, err := paymentService.ConfirmOfflinePayment(context.Background(), 123, 456)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, confirmedPayment)
	assert.Equal(t, model.PaymentStatusPaid, confirmedPayment.Status)
	assert.NotEmpty(t, confirmedPayment.TransactionID)
	assert.NotEmpty(t, confirmedPayment.ChannelTradeNo)
	assert.NotNil(t, confirmedPayment.PaymentTime)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}

// TestConfirmOfflinePaymentByPaymentID 测试ConfirmOfflinePaymentByPaymentID方法
func TestConfirmOfflinePaymentByPaymentID(t *testing.T) {
	// 创建模拟仓储
	mockRepo := new(MockPaymentRepositoryAll)

	// 设置测试数据
	now := time.Now()
	payment := &model.Payment{
		ID:        1,
		OrderID:   123,
		UserID:    456,
		Amount:    100.00,
		Status:    model.PaymentStatusUnpaid,
		Channel:   model.PaymentChannelOffline,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 设置模拟行为
	mockRepo.On("GetByID", mock.Anything, int64(1)).Return(payment, nil)
	mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.Payment")).Return(nil)

	// 创建服务实例
	paymentService := service.NewSQLPaymentService(mockRepo, nil)

	// 执行测试
	confirmedPayment, err := paymentService.ConfirmOfflinePaymentByPaymentID(context.Background(), 1, 456)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, confirmedPayment)
	assert.Equal(t, model.PaymentStatusPaid, confirmedPayment.Status)
	assert.NotEmpty(t, confirmedPayment.TransactionID)
	assert.NotEmpty(t, confirmedPayment.ChannelTradeNo)
	assert.NotNil(t, confirmedPayment.PaymentTime)

	// 验证模拟方法被调用
	mockRepo.AssertExpectations(t)
}