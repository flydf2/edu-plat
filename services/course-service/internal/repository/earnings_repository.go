package repository

import (
	"context"
	"time"

	"github.com/edt-platform/service-edt-plat/services/course-service/internal/model"
)

// EarningsRepository 收入管理存储库接口
type EarningsRepository interface {
	// GetEarningsOverview 获取收入概览
	GetEarningsOverview(ctx context.Context, teacherID int64) (map[string]interface{}, error)

	// GetCourseRankings 获取课程收入排行
	GetCourseRankings(ctx context.Context, teacherID int64, page, pageSize int) ([]map[string]interface{}, int64, error)

	// GetEarningsDetails 获取收入明细
	GetEarningsDetails(ctx context.Context, teacherID int64, params map[string]interface{}, page, pageSize int) ([]*model.TeacherEarnings, int64, error)

	// GetEarningsTrend 获取收入趋势
	GetEarningsTrend(ctx context.Context, teacherID int64, startDate, endDate time.Time, period string) ([]map[string]interface{}, error)

	// GetBalance 获取当前余额
	GetBalance(ctx context.Context, teacherID int64) (float64, error)

	// GetWithdrawalHistory 获取提现记录
	GetWithdrawalHistory(ctx context.Context, teacherID int64, page, pageSize int) ([]*model.TeacherWithdrawals, int64, error)

	// SubmitWithdrawal 提交提现申请
	SubmitWithdrawal(ctx context.Context, withdrawal *model.TeacherWithdrawals) error

	// CancelWithdrawal 取消提现申请
	CancelWithdrawal(ctx context.Context, withdrawalID int64, teacherID int64) error

	// GetWithdrawalByID 根据ID获取提现记录
	GetWithdrawalByID(ctx context.Context, withdrawalID int64) (*model.TeacherWithdrawals, error)

	// UpdateWithdrawalStatus 更新提现状态
	UpdateWithdrawalStatus(ctx context.Context, withdrawalID int64, status model.WithdrawalStatus, failureReason string) error

	// GetEarningsReport 获取收入统计报表
	GetEarningsReport(ctx context.Context, teacherID int64, startDate, endDate time.Time) (map[string]interface{}, error)
}
