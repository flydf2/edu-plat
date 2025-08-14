package service

import (
	"context"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/repository"
)

// TeacherCourseStatsService 教师课程统计服务接口
type TeacherCourseStatsService interface {
	CreateCourseStats(ctx context.Context, teacherID int64, req request.CourseStatsRequest) (*model.TeacherCourseStats, error)
	UpdateCourseStats(ctx context.Context, statsID int64, req request.UpdateCourseStatsRequest) (*model.TeacherCourseStats, error)
	DeleteCourseStats(ctx context.Context, statsID int64) error
	GetCourseStatsByTeacher(ctx context.Context, teacherID int64) ([]*model.TeacherCourseStats, error)
	GetCourseStatsByID(ctx context.Context, statsID int64) (*model.TeacherCourseStats, error)
}

// teacherCourseStatsService 实现
type teacherCourseStatsService struct {
	repo repository.Repository
}

// NewTeacherCourseStatsService 创建课程统计服务
func NewTeacherCourseStatsService(repo repository.Repository) TeacherCourseStatsService {
	return &teacherCourseStatsService{repo: repo}
}

// CreateCourseStats 创建课程统计
func (s *teacherCourseStatsService) CreateCourseStats(ctx context.Context, teacherID int64, req request.CourseStatsRequest) (*model.TeacherCourseStats, error) {
	stats := &model.TeacherCourseStats{
		TeacherID:      teacherID,
		CourseName:     req.CourseName,
		Students:       req.Students,
		CompletionRate: req.CompletionRate,
		Rating:         req.Rating,
	}

	if err := s.repo.Create(ctx, stats); err != nil {
		return nil, err
	}

	return stats, nil
}

// UpdateCourseStats 更新课程统计
func (s *teacherCourseStatsService) UpdateCourseStats(ctx context.Context, statsID int64, req request.UpdateCourseStatsRequest) (*model.TeacherCourseStats, error) {
	stats, err := s.GetCourseStatsByID(ctx, statsID)
	if err != nil {
		return nil, err
	}

	if req.CourseName != "" {
		stats.CourseName = req.CourseName
	}
	if req.Students != 0 {
		stats.Students = req.Students
	}
	if req.CompletionRate != 0 {
		stats.CompletionRate = req.CompletionRate
	}
	if req.Rating != 0 {
		stats.Rating = req.Rating
	}

	if err := s.repo.Update(ctx, stats); err != nil {
		return nil, err
	}

	return stats, nil
}

// DeleteCourseStats 删除课程统计
func (s *teacherCourseStatsService) DeleteCourseStats(ctx context.Context, statsID int64) error {
	return s.repo.Delete(ctx, &model.TeacherCourseStats{}, statsID)
}

// GetCourseStatsByTeacher 获取教师的所有课程统计
func (s *teacherCourseStatsService) GetCourseStatsByTeacher(ctx context.Context, teacherID int64) ([]*model.TeacherCourseStats, error) {
	var stats []*model.TeacherCourseStats
	err := s.repo.GetDB().WithContext(ctx).
		Where("teacher_id = ?", teacherID).
		Find(&stats).Error

	return stats, err
}

// GetCourseStatsByID 根据ID获取课程统计
func (s *teacherCourseStatsService) GetCourseStatsByID(ctx context.Context, statsID int64) (*model.TeacherCourseStats, error) {
	var stats model.TeacherCourseStats
	err := s.repo.GetDB().WithContext(ctx).First(&stats, statsID).Error
	if err != nil {
		return nil, err
	}
	return &stats, nil
}