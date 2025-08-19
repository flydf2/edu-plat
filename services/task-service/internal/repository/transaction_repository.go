package repository

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/model"

	"gorm.io/gorm"
)

// TransactionRepository 交易数据访问接口
type TransactionRepository interface {
	Create(ctx context.Context, transaction *model.Transaction) error
	GetByID(ctx context.Context, id uint) (*model.Transaction, error)
	GetList(ctx context.Context, userID uint, role string, status string, page, pageSize int) ([]model.Transaction, int64, error)
	Update(ctx context.Context, transaction *model.Transaction) error
	UpdateStatus(ctx context.Context, id uint, status string) error
	GetStats(ctx context.Context, userID uint, role string, startDate, endDate *time.Time) (*TransactionStats, error)
	GetByTaskID(ctx context.Context, taskID uint) ([]model.Transaction, error)
	GetByUserID(ctx context.Context, userID uint, role string) ([]model.Transaction, error)
	GenerateVerificationCode(ctx context.Context, id uint, code string) error
	GetEarnings(ctx context.Context, userID uint, startDate, endDate *time.Time, page, pageSize int) ([]model.Transaction, int64, error)
}

// TransactionStats 交易统计
type TransactionStats struct {
	TotalTransactions     int64   `json:"total_transactions"`
	CompletedTransactions int64   `json:"completed_transactions"`
	CancelledTransactions int64   `json:"cancelled_transactions"`
	TotalIncome           float64 `json:"total_income"`
	SuccessRate           float64 `json:"success_rate"`
	AverageRating         float64 `json:"average_rating"`
}

// transactionRepository 交易数据访问实现
type transactionRepository struct {
	db *gorm.DB
}

// NewTransactionRepository 创建交易数据访问实例
func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

// Create 创建交易记录
func (r *transactionRepository) Create(ctx context.Context, transaction *model.Transaction) error {
	return r.db.WithContext(ctx).Create(transaction).Error
}

// GetByID 根据ID获取交易详情
func (r *transactionRepository) GetByID(ctx context.Context, id uint) (*model.Transaction, error) {
	var transaction model.Transaction
	err := r.db.WithContext(ctx).
		Preload("Task").
		Preload("Teacher").
		Preload("Student").
		Preload("Interview").
		Preload("Payments").
		Preload("Reviews").
		First(&transaction, id).Error

	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// GetList 获取交易列表
func (r *transactionRepository) GetList(ctx context.Context, userID uint, role string, status string, page, pageSize int) ([]model.Transaction, int64, error) {
	var transactions []model.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Transaction{})

	// 根据角色筛选
	if role == "teacher" {
		query = query.Where("teacher_id = ?", userID)
	} else if role == "student" {
		query = query.Where("student_id = ?", userID)
	}

	// 应用状态筛选
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 计算总数
	query.Count(&total)

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.
		Preload("Task").
		Preload("Teacher").
		Preload("Student").
		Preload("Payments").
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&transactions).Error

	return transactions, total, err
}

// Update 更新交易信息
func (r *transactionRepository) Update(ctx context.Context, transaction *model.Transaction) error {
	return r.db.WithContext(ctx).Save(transaction).Error
}

// UpdateStatus 更新交易状态
func (r *transactionRepository) UpdateStatus(ctx context.Context, id uint, status string) error {
	return r.db.WithContext(ctx).Model(&model.Transaction{}).Where("id = ?", id).Update("status", status).Error
}

// GetStats 获取交易统计
func (r *transactionRepository) GetStats(ctx context.Context, userID uint, role string, startDate, endDate *time.Time) (*TransactionStats, error) {
	var stats TransactionStats

	query := r.db.WithContext(ctx).Model(&model.Transaction{})

	if role == "teacher" {
		query = query.Where("teacher_id = ?", userID)
	} else {
		query = query.Where("student_id = ?", userID)
	}

	if startDate != nil {
		query = query.Where("created_at >= ?", startDate)
	}
	if endDate != nil {
		query = query.Where("created_at <= ?", endDate)
	}

	// 计算总数
	query.Count(&stats.TotalTransactions)

	// 计算已完成交易
	r.db.WithContext(ctx).Model(&model.Transaction{}).
		Where("teacher_id = ? AND status = ?", userID, "completed").
		Count(&stats.CompletedTransactions)

	// 计算已取消交易
	r.db.WithContext(ctx).Model(&model.Transaction{}).
		Where("teacher_id = ? AND status = ?", userID, "cancelled").
		Count(&stats.CancelledTransactions)

	// 计算总收入
	r.db.WithContext(ctx).Model(&model.Transaction{}).
		Where("teacher_id = ? AND status = ?", userID, "completed").
		Select("COALESCE(SUM(price_amount), 0)").
		Scan(&stats.TotalIncome)

	// 计算成功率
	if stats.TotalTransactions > 0 {
		stats.SuccessRate = float64(stats.CompletedTransactions) / float64(stats.TotalTransactions) * 100
	}

	return &stats, nil
}

// GetByTaskID 根据任务ID获取交易记录
func (r *transactionRepository) GetByTaskID(ctx context.Context, taskID uint) ([]model.Transaction, error) {
	var transactions []model.Transaction
	err := r.db.WithContext(ctx).
		Where("task_id = ?", taskID).
		Preload("Teacher").
		Preload("Student").
		Order("created_at DESC").
		Find(&transactions).Error
	return transactions, err
}

// GetByUserID 根据用户ID获取交易记录
func (r *transactionRepository) GetByUserID(ctx context.Context, userID uint, role string) ([]model.Transaction, error) {
	var transactions []model.Transaction

	query := r.db.WithContext(ctx)
	if role == "teacher" {
		query = query.Where("teacher_id = ?", userID)
	} else {
		query = query.Where("student_id = ?", userID)
	}

	err := query.
		Preload("Task").
		Preload("Teacher").
		Preload("Student").
		Order("created_at DESC").
		Find(&transactions).Error
	return transactions, err
}

// GenerateVerificationCode 生成验证码
func (r *transactionRepository) GenerateVerificationCode(ctx context.Context, id uint, code string) error {
	return r.db.WithContext(ctx).Model(&model.Transaction{}).Where("id = ?", id).Update("verification_code", code).Error
}

// GetEarnings 获取收入记录
func (r *transactionRepository) GetEarnings(ctx context.Context, userID uint, startDate, endDate *time.Time, page, pageSize int) ([]model.Transaction, int64, error) {
	var transactions []model.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Transaction{}).
		Where("teacher_id = ? AND status = ?", userID, "completed")

	if startDate != nil {
		query = query.Where("created_at >= ?", startDate)
	}
	if endDate != nil {
		query = query.Where("created_at <= ?", endDate)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.
		Preload("Task").
		Preload("Student").
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&transactions).Error

	return transactions, total, err
}
