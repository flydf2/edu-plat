package repository

import (
	"context"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/model"

	"gorm.io/gorm"
)

// PaymentRepository 支付数据访问接口
type PaymentRepository interface {
	Create(ctx context.Context, payment *model.Payment) error
	GetByID(ctx context.Context, id uint) (*model.Payment, error)
	GetByTransactionID(ctx context.Context, transactionID uint) (*model.Payment, error)
	GetList(ctx context.Context, userID uint, status string, page, pageSize int) ([]model.Payment, int64, error)
	Update(ctx context.Context, payment *model.Payment) error
	UpdateStatus(ctx context.Context, id uint, status string) error
	GetPendingPayments(ctx context.Context, userID uint) ([]model.Payment, error)
	GetTotalAmount(ctx context.Context, userID uint, status string) (float64, error)
	GetPaymentStats(ctx context.Context, userID uint) (map[string]interface{}, error)
}

// paymentRepository 支付数据访问实现
type paymentRepository struct {
	db *gorm.DB
}

// NewPaymentRepository 创建支付数据访问实例
func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

// Create 创建支付记录
func (r *paymentRepository) Create(ctx context.Context, payment *model.Payment) error {
	return r.db.WithContext(ctx).Create(payment).Error
}

// GetByID 根据ID获取支付详情
func (r *paymentRepository) GetByID(ctx context.Context, id uint) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.WithContext(ctx).Preload("Transaction").First(&payment, id).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

// GetByTransactionID 根据交易ID获取支付记录
func (r *paymentRepository) GetByTransactionID(ctx context.Context, transactionID uint) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.WithContext(ctx).
		Where("transaction_id = ?", transactionID).
		First(&payment).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

// GetList 获取支付列表
func (r *paymentRepository) GetList(ctx context.Context, userID uint, status string, page, pageSize int) ([]model.Payment, int64, error) {
	var payments []model.Payment
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Payment{}).
		Joins("JOIN transactions t ON payments.transaction_id = t.id").
		Where("t.student_id = ? OR t.teacher_id = ?", userID, userID)

	if status != "" {
		query = query.Where("payments.status = ?", status)
	}

	// 计算总数
	query.Count(&total)

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.
		Select("payments.*, t.task_id, t.student_id, t.teacher_id, t.amount as transaction_amount").
		Order("payments.created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&payments).Error

	return payments, total, err
}

// Update 更新支付信息
func (r *paymentRepository) Update(ctx context.Context, payment *model.Payment) error {
	return r.db.WithContext(ctx).Save(payment).Error
}

// UpdateStatus 更新支付状态
func (r *paymentRepository) UpdateStatus(ctx context.Context, id uint, status string) error {
	return r.db.WithContext(ctx).Model(&model.Payment{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// GetPendingPayments 获取待支付记录
func (r *paymentRepository) GetPendingPayments(ctx context.Context, userID uint) ([]model.Payment, error) {
	var payments []model.Payment
	err := r.db.WithContext(ctx).
		Joins("JOIN transactions t ON payments.transaction_id = t.id").
		Where("(t.student_id = ? OR t.teacher_id = ?) AND payments.status = ?", userID, userID, "pending").
		Order("payments.created_at ASC").
		Find(&payments).Error

	return payments, err
}

// GetTotalAmount 获取总金额
func (r *paymentRepository) GetTotalAmount(ctx context.Context, userID uint, status string) (float64, error) {
	var total float64
	query := r.db.WithContext(ctx).
		Model(&model.Payment{}).
		Joins("JOIN transactions t ON payments.transaction_id = t.id").
		Where("t.student_id = ? OR t.teacher_id = ?", userID, userID)

	if status != "" {
		query = query.Where("payments.status = ?", status)
	}

	err := query.Select("COALESCE(SUM(payments.amount), 0)").Scan(&total).Error
	return total, err
}

// GetPaymentStats 获取支付统计
func (r *paymentRepository) GetPaymentStats(ctx context.Context, userID uint) (map[string]interface{}, error) {
	var stats struct {
		TotalPayments     int64   `gorm:"column:total_payments"`
		PendingPayments   int64   `gorm:"column:pending_payments"`
		CompletedPayments int64   `gorm:"column:completed_payments"`
		TotalAmount       float64 `gorm:"column:total_amount"`
	}

	err := r.db.WithContext(ctx).
		Model(&model.Payment{}).
		Joins("JOIN transactions t ON payments.transaction_id = t.id").
		Where("t.student_id = ? OR t.teacher_id = ?", userID, userID).
		Select(`
			COUNT(*) as total_payments,
			COUNT(CASE WHEN payments.status = 'pending' THEN 1 END) as pending_payments,
			COUNT(CASE WHEN payments.status = 'completed' THEN 1 END) as completed_payments,
			COALESCE(SUM(CASE WHEN payments.status = 'completed' THEN payments.amount ELSE 0 END), 0) as total_amount
		`).Scan(&stats).Error

	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_payments":     stats.TotalPayments,
		"pending_payments":   stats.PendingPayments,
		"completed_payments": stats.CompletedPayments,
		"total_amount":       stats.TotalAmount,
	}, nil
}
