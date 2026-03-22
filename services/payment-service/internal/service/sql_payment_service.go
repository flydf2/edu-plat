package service

import (
	"context"
	"errors"
	"time"

	"github.com/flydf2/edu-plat/services/payment-service/internal/config"
	"github.com/flydf2/edu-plat/services/payment-service/internal/model"
	"github.com/flydf2/edu-plat/services/payment-service/internal/repository"
	"github.com/flydf2/edu-plat/services/payment-service/pkg/utils"
)

// sqlPaymentService 实现PaymentService接口
type sqlPaymentService struct {
	paymentRepo repository.PaymentRepository
	cfg         *config.Config
}

// NewSQLPaymentService 创建sqlPaymentService实例
func NewSQLPaymentService(paymentRepo repository.PaymentRepository, cfg *config.Config) PaymentService {
	return &sqlPaymentService{
		paymentRepo: paymentRepo,
		cfg:         cfg,
	}
}

// CreatePayment 创建支付
func (s *sqlPaymentService) CreatePayment(ctx context.Context, orderID, userID int64, amount float64, channel model.PaymentChannel) (*model.Payment, error) {
	// 验证参数
	if orderID <= 0 || userID <= 0 || amount <= 0 {
		return nil, errors.New("无效的支付参数")
	}

	// 创建支付记录
	payment := &model.Payment{
		OrderID:       orderID,
		UserID:        userID,
		Amount:        amount,
		Status:        model.PaymentStatusUnpaid,
		Channel:       channel,
		TransactionID: utils.GenerateTransactionID(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	err := s.paymentRepo.Create(ctx, payment)
	if err != nil {
		// TODO: Add logging

		return nil, err
	}

	// TODO: Add logging

	return payment, nil
}

// GetPayment 获取支付详情
func (s *sqlPaymentService) GetPayment(ctx context.Context, paymentID int64) (*model.Payment, error) {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		// TODO: Add logging

		return nil, errors.New("支付记录不存在")
	}
	return payment, nil
}

// GetPaymentsByOrderID 获取订单的支付记录
func (s *sqlPaymentService) GetPaymentsByOrderID(ctx context.Context, orderID int64) ([]*model.Payment, error) {
	payments, err := s.paymentRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		// TODO: Add logging

		return nil, err
	}
	return payments, nil
}

// GetPaymentsByUserID 获取用户的支付记录
func (s *sqlPaymentService) GetPaymentsByUserID(ctx context.Context, userID int64) ([]*model.Payment, error) {
	payments, err := s.paymentRepo.GetByUserID(ctx, userID)
	if err != nil {
		// TODO: Add logging

		return nil, err
	}
	return payments, nil
}

// HandlePaymentResult 处理支付结果
func (s *sqlPaymentService) HandlePaymentResult(ctx context.Context, paymentID int64, transactionID, channelTradeNo string, success bool, paymentTime time.Time) error {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		// TODO: Add logging

		return errors.New("支付记录不存在")
	}

	if success {
		// 更新支付为已支付
		payment.Status = model.PaymentStatusPaid
		payment.TransactionID = transactionID
		payment.ChannelTradeNo = channelTradeNo
		payment.PaymentTime = &paymentTime
		// TODO: Add logging

	} else {
		// 支付失败
		payment.Status = model.PaymentStatusFailed
		// TODO: Add logging

	}

	payment.UpdatedAt = time.Now()
	err = s.paymentRepo.Update(ctx, payment)
	if err != nil {
		// TODO: Add logging

		return err
	}

	// TODO: 通知订单服务支付结果
	return nil
}

// InitiateRefund 发起退款
func (s *sqlPaymentService) InitiateRefund(ctx context.Context, paymentID int64, refundAmount float64, reason string) error {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		// TODO: Add logging

		return errors.New("支付记录不存在")
	}

	// 检查支付状态
	if payment.Status != model.PaymentStatusPaid {
		return errors.New("支付状态不允许退款")
	}

	// 检查退款金额
	if refundAmount <= 0 || refundAmount > payment.Amount {
		return errors.New("无效的退款金额")
	}

	// 检查是否已经退款
	if payment.RefundAmount+refundAmount > payment.Amount {
		return errors.New("退款金额已超过支付金额")
	}

	// 更新支付状态为退款中
	payment.Status = model.PaymentStatusRefunding
	payment.UpdatedAt = time.Now()
	err = s.paymentRepo.Update(ctx, payment)
	if err != nil {
		// TODO: Add logging

		return err
	}

	// TODO: 调用支付渠道API发起退款
	// TODO: Add logging

	return nil
}

// HandleRefundResult 处理退款结果
func (s *sqlPaymentService) HandleRefundResult(ctx context.Context, paymentID int64, success bool, refundAmount float64) error {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		// TODO: Add logging

		return errors.New("支付记录不存在")
	}

	if success {
		// 更新退款金额
		newRefundAmount := payment.RefundAmount + refundAmount
		err = s.paymentRepo.UpdateRefundAmount(ctx, paymentID, newRefundAmount)
		if err != nil {
			// TODO: Add logging

			return err
		}

		// 如果全部退款，更新支付状态
		if newRefundAmount >= payment.Amount {
			payment.Status = model.PaymentStatusRefunded
			payment.UpdatedAt = time.Now()
			err = s.paymentRepo.Update(ctx, payment)
			if err != nil {
				// TODO: Add logging

				return err
			}
		}

		// TODO: Add logging

	} else {
		// 退款失败，恢复支付状态
		payment.Status = model.PaymentStatusPaid
		payment.UpdatedAt = time.Now()
		err = s.paymentRepo.Update(ctx, payment)
		if err != nil {
			// TODO: Add logging

			return err
		}
		// TODO: Add logging

	}

	// TODO: 通知订单服务退款结果
	return nil
}

// GetPaymentStatus 获取支付状态
func (s *sqlPaymentService) GetPaymentStatus(ctx context.Context, paymentID int64) (model.PaymentStatus, error) {
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		// TODO: Add logging

		return "", errors.New("支付记录不存在")
	}
	return payment.Status, nil
}
func (s *sqlPaymentService) ConfirmOfflinePaymentByPaymentID(ctx context.Context, paymentID, userID int64) (*model.Payment, error) {
	// 验证参数
	if paymentID <= 0 || userID <= 0 {
		return nil, errors.New("无效的支付ID或用户ID")
	}

	// 查找支付记录
	payment, err := s.paymentRepo.GetByID(ctx, paymentID)
	if err != nil {
		// TODO: Add logging
		return nil, errors.New("支付记录不存在")
	}

	// 检查支付渠道
	if payment.Channel != model.PaymentChannelOffline {
		return nil, errors.New("支付渠道不是线下支付")
	}
	// 检查支付状态
	if payment.Status != model.PaymentStatusUnpaid {
		return nil, errors.New("支付状态不是未支付")
	}
	// 检查用户是否是订单的创建者
	if payment.UserID != userID {
		return nil, errors.New("用户不是订单的创建者")
	}
	// 更新支付状态为已支付
	payment.Status = model.PaymentStatusPaid
	payment.TransactionID = utils.GenerateTransactionID()
	payment.ChannelTradeNo = "OFFLINE_" + utils.GenerateTransactionID()
	now := time.Now()
	payment.PaymentTime = &now
	payment.UpdatedAt = now

	// 保存更新
	err = s.paymentRepo.Update(ctx, payment)
	if err != nil {
		// TODO: Add logging
		return nil, errors.New("更新支付记录失败")
	}

	// TODO: 通知订单服务支付结果
	return payment, nil
}

// ConfirmOfflinePayment 确认线下支付
func (s *sqlPaymentService) ConfirmOfflinePayment(ctx context.Context, orderID, userID int64) (*model.Payment, error) {
	// 验证参数
	if orderID <= 0 || userID <= 0 {
		return nil, errors.New("无效的订单ID或用户ID")
	}

	// 查找订单的未支付线下支付记录
	payments, err := s.paymentRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		// TODO: Add logging
		return nil, errors.New("获取支付记录失败")
	}

	if len(payments) == 0 {
		return nil, errors.New("未找到对应的支付记录")
	}

	// 查找用户对应的线下支付未支付记录
	var targetPayment *model.Payment
	for _, p := range payments {
		if p.UserID == userID && p.Channel == model.PaymentChannelOffline && p.Status == model.PaymentStatusUnpaid {
			targetPayment = p
			break
		}
		if p.UserID == userID && p.Channel == model.PaymentChannelOffline && p.Status == model.PaymentStatusPaid {
			return nil, errors.New("用户已支付线下订单")
		}
	}

	if targetPayment == nil {
		return nil, errors.New("未找到对应的未支付线下支付记录")
	}

	// 更新支付状态为已支付
	targetPayment.Status = model.PaymentStatusPaid
	targetPayment.TransactionID = utils.GenerateTransactionID()
	targetPayment.ChannelTradeNo = "OFFLINE_" + utils.GenerateTransactionID()
	now := time.Now()
	targetPayment.PaymentTime = &now
	targetPayment.UpdatedAt = now

	// 保存更新
	err = s.paymentRepo.Update(ctx, targetPayment)
	if err != nil {
		// TODO: Add logging
		return nil, errors.New("更新支付记录失败")
	}

	// TODO: 通知订单服务支付结果
	return targetPayment, nil
}

// GetAllPayments 获取所有支付记录，支持分页
func (s *sqlPaymentService) GetAllPayments(ctx context.Context, page, pageSize int) ([]*model.Payment, int64, error) {
	// 验证参数
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 调用存储层获取数据
	payments, total, err := s.paymentRepo.GetAll(ctx, page, pageSize)
	if err != nil {
		// TODO: Add logging
		return nil, 0, err
	}

	return payments, total, nil
}
