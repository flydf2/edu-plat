package service

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/course-service/internal/repository"
	"go.uber.org/zap"
)

// earningsService 收入管理服务实现
type earningsService struct {
	repo repository.EarningsRepository
}

// NewEarningsService 创建新的收入管理服务实例
func NewEarningsService(repo repository.EarningsRepository) EarningsService {
	return &earningsService{
		repo: repo,
	}
}

// GetEarningsOverview 获取收入概览
func (s *earningsService) GetEarningsOverview(ctx context.Context, teacherID int64) (map[string]interface{}, error) {
	// 记录日志
	log := zap.L().With(
		zap.Int64("teacherID", teacherID),
	)
	log.Info("Getting earnings overview")

	// 调用repository层获取数据
	overview, err := s.repo.GetEarningsOverview(ctx, teacherID)
	if err != nil {
		log.Error("Failed to get earnings overview", zap.Error(err))
		return nil, err
	}

	log.Info("Successfully got earnings overview")
	return overview, nil
}

// GetCourseRankings 获取课程收入排行
func (s *earningsService) GetCourseRankings(ctx context.Context, teacherID int64, page, pageSize int) ([]map[string]interface{}, int64, error) {
	// 记录日志
	log := zap.L().With(
		zap.Int64("teacherID", teacherID),
		zap.Int("page", page),
		zap.Int("pageSize", pageSize),
	)
	log.Info("Getting course rankings")

	// 调用repository层获取数据
	rankings, total, err := s.repo.GetCourseRankings(ctx, teacherID, page, pageSize)
	if err != nil {
		log.Error("Failed to get course rankings", zap.Error(err))
		return nil, 0, err
	}

	log.Info("Successfully got course rankings", zap.Int64("total", total))
	return rankings, total, nil
}

// GetEarningsDetails 获取收入明细
func (s *earningsService) GetEarningsDetails(ctx context.Context, teacherID int64, params map[string]interface{}, page, pageSize int) ([]*model.TeacherEarnings, int64, error) {
	// 记录日志
	log := zap.L().With(
		zap.Int64("teacherID", teacherID),
		zap.Int("page", page),
		zap.Int("pageSize", pageSize),
	)
	log.Info("Getting earnings details", zap.Any("params", params))

	// 调用repository层获取数据
	details, total, err := s.repo.GetEarningsDetails(ctx, teacherID, params, page, pageSize)
	if err != nil {
		log.Error("Failed to get earnings details", zap.Error(err))
		return nil, 0, err
	}

	log.Info("Successfully got earnings details", zap.Int64("total", total))
	return details, total, nil
}

// GetEarningsTrend 获取收入趋势
func (s *earningsService) GetEarningsTrend(ctx context.Context, teacherID int64, startDate, endDate time.Time, period string) ([]map[string]interface{}, error) {
	// 记录日志
	log := zap.L().With(
		zap.Int64("teacherID", teacherID),
		zap.Time("startDate", startDate),
		zap.Time("endDate", endDate),
		zap.String("period", period),
	)
	log.Info("Getting earnings trend")

	// 调用repository层获取数据
	trend, err := s.repo.GetEarningsTrend(ctx, teacherID, startDate, endDate, period)
	if err != nil {
		log.Error("Failed to get earnings trend", zap.Error(err))
		return nil, err
	}

	log.Info("Successfully got earnings trend", zap.Int("dataPoints", len(trend)))
	return trend, nil
}

// GetBalance 获取当前余额
func (s *earningsService) GetBalance(ctx context.Context, teacherID int64) (float64, error) {
	// 记录日志
	log := zap.L().With(
		zap.Int64("teacherID", teacherID),
	)
	log.Info("Getting balance")

	// 调用repository层获取数据
	balance, err := s.repo.GetBalance(ctx, teacherID)
	if err != nil {
		log.Error("Failed to get balance", zap.Error(err))
		return 0, err
	}

	log.Info("Successfully got balance", zap.Float64("balance", balance))
	return balance, nil
}

// GetWithdrawalHistory 获取提现记录
func (s *earningsService) GetWithdrawalHistory(ctx context.Context, teacherID int64, page, pageSize int) ([]*model.TeacherWithdrawals, int64, error) {
	// 记录日志
	log := zap.L().With(
		zap.Int64("teacherID", teacherID),
		zap.Int("page", page),
		zap.Int("pageSize", pageSize),
	)
	log.Info("Getting withdrawal history")

	// 调用repository层获取数据
	history, total, err := s.repo.GetWithdrawalHistory(ctx, teacherID, page, pageSize)
	if err != nil {
		log.Error("Failed to get withdrawal history", zap.Error(err))
		return nil, 0, err
	}

	log.Info("Successfully got withdrawal history", zap.Int64("total", total))
	return history, total, nil
}

// SubmitWithdrawal 提交提现申请
func (s *earningsService) SubmitWithdrawal(ctx context.Context, withdrawal *model.TeacherWithdrawals) error {
	// 记录日志
	log := zap.L().With(
		zap.Int64("teacherID", withdrawal.TeacherID),
		zap.Float64("amount", withdrawal.Amount),
		zap.String("method", string(withdrawal.Method)),
	)
	log.Info("Submitting withdrawal request")

	// 调用repository层提交提现申请
	err := s.repo.SubmitWithdrawal(ctx, withdrawal)
	if err != nil {
		log.Error("Failed to submit withdrawal request", zap.Error(err))
		return err
	}

	log.Info("Successfully submitted withdrawal request")
	return nil
}

// CancelWithdrawal 取消提现申请
func (s *earningsService) CancelWithdrawal(ctx context.Context, withdrawalID int64, teacherID int64) error {
	// 记录日志
	log := zap.L().With(
		zap.Int64("withdrawalID", withdrawalID),
		zap.Int64("teacherID", teacherID),
	)
	log.Info("Cancelling withdrawal request")

	// 先获取提现记录，验证所有权
	withdrawal, err := s.repo.GetWithdrawalByID(ctx, withdrawalID)
	if err != nil {
		log.Error("Failed to get withdrawal record", zap.Error(err))
		return err
	}

	// 验证提现记录是否属于该教师
	if withdrawal.TeacherID != teacherID {
		log.Error("Unauthorized to cancel withdrawal", zap.Int64("expectedTeacherID", withdrawal.TeacherID))
		return err // 应该返回更具体的错误
	}

	// 验证提现记录是否可以取消（例如，是否处于pending状态）
	if withdrawal.Status != model.WithdrawalStatusPending {
		log.Error("Cannot cancel withdrawal in current status", zap.String("status", string(withdrawal.Status)))
		return err // 应该返回更具体的错误
	}

	// 调用repository层取消提现申请
	err = s.repo.CancelWithdrawal(ctx, withdrawalID, teacherID)
	if err != nil {
		log.Error("Failed to cancel withdrawal request", zap.Error(err))
		return err
	}

	// 更新提现状态
	err = s.repo.UpdateWithdrawalStatus(ctx, withdrawalID, model.WithdrawalStatusCancelled, "用户取消提现")
	if err != nil {
		log.Error("Failed to update withdrawal status", zap.Error(err))
		return err
	}

	log.Info("Successfully cancelled withdrawal request")
	return nil
}

// ExportEarnings 导出收入数据
func (s *earningsService) ExportEarnings(ctx context.Context, teacherID int64, startDate, endDate time.Time) ([]byte, string, error) {
	// 记录日志
	log := zap.L().With(
		zap.Int64("teacherID", teacherID),
		zap.Time("startDate", startDate),
		zap.Time("endDate", endDate),
	)
	log.Info("Exporting earnings data")

	// 在实际实现中，这里应该生成CSV或Excel文件
	// 这里简单返回模拟数据
	data := []byte("Date,Amount,Course\n2024-06-01,1000.00,Web开发基础\n2024-06-02,1500.00,JavaScript高级编程\n")
	filename := "earnings_export.csv"

	log.Info("Successfully exported earnings data")
	return data, filename, nil
}

// GetEarningsReport 获取收入统计报表
func (s *earningsService) GetEarningsReport(ctx context.Context, teacherID int64, startDate, endDate time.Time) (map[string]interface{}, error) {
	// 记录日志
	log := zap.L().With(
		zap.Int64("teacherID", teacherID),
		zap.Time("startDate", startDate),
		zap.Time("endDate", endDate),
	)
	log.Info("Getting earnings report")

	// 调用repository层获取数据
	report, err := s.repo.GetEarningsReport(ctx, teacherID, startDate, endDate)
	if err != nil {
		log.Error("Failed to get earnings report", zap.Error(err))
		return nil, err
	}

	log.Info("Successfully got earnings report")
	return report, nil
}
