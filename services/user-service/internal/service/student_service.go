package service

import (
	"context"
	"errors"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/repository"
)

// StudentService 学生服务接口
type StudentService interface {
	// 获取学生详情
	GetStudentProfile(ctx context.Context, userID int64) (*model.StudentProfile, error)
	// 更新学生信息
	UpdateStudentProfile(ctx context.Context, userID int64, name string, age int, grade, school string, subjects []string, avatarURL, bio string) (*model.StudentProfile, error)
	// 学生列表
	ListStudents(ctx context.Context, page, pageSize int, name string, age int, grade, subject string) ([]*model.StudentProfile, int64, error)
	// 根据老师ID获取学生列表
	ListStudentsByTeacherID(ctx context.Context, teacherUserID int64, page, pageSize int) ([]*model.StudentProfile, int64, error)
}

// studentService 实现StudentService接口
type studentService struct {
	studentRepo repository.StudentRepository
	userRepo    repository.UserRepository
}

// NewStudentService 创建学生服务实例
func NewStudentService(studentRepo repository.StudentRepository, userRepo repository.UserRepository) StudentService {
	return &studentService{
		studentRepo: studentRepo,
		userRepo:    userRepo,
	}
}

// GetStudentProfile 获取学生详情
func (s *studentService) GetStudentProfile(ctx context.Context, userID int64) (*model.StudentProfile, error) {
	// 检查用户是否存在
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 检查用户是否是学生角色
	if user.Role != "student" {
		return nil, errors.New("只有学生角色可以查看学生详情")
	}

	profile, err := s.studentRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("学生资料不存在")
	}

	return profile, nil
}

// UpdateStudentProfile 更新学生信息
func (s *studentService) UpdateStudentProfile(ctx context.Context, userID int64, name string, age int, grade, school string, subjects []string, avatarURL, bio string) (*model.StudentProfile, error) {
	// 检查用户是否存在
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 检查用户是否是学生角色
	if user.Role != "student" {
		return nil, errors.New("只有学生角色可以更新学生信息")
	}

	profile, err := s.studentRepo.GetByUserID(ctx, userID)
	if err != nil {
		// 如果学生资料不存在，则创建新的
		profile = &model.StudentProfile{
			UserID: userID,
		}
		if err := s.studentRepo.Create(ctx, profile); err != nil {
			return nil, err
		}
	}

	// 更新字段
	if name != "" {
		user.RealName = name
		if err := s.userRepo.Update(ctx, user); err != nil {
			return nil, err
		}
	}
	if grade != "" {
		profile.Grade = grade
	}
	if school != "" {
		profile.School = school
	}
	if len(subjects) > 0 {
		profile.LearningSubjects = subjects
	}
	if avatarURL != "" {
		// 更新用户表中的头像
		user.AvatarURL = avatarURL
		if err := s.userRepo.Update(ctx, user); err != nil {
			return nil, err
		}
	}
	if bio != "" {
		profile.LearningGoals = bio
	}

	if err := s.studentRepo.Update(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}

// ListStudents 学生列表
func (s *studentService) ListStudents(ctx context.Context, page, pageSize int, name string, age int, grade, subject string) ([]*model.StudentProfile, int64, error) {
	// 调用仓库层方法获取学生列表
	return s.studentRepo.List(ctx, page, pageSize, grade, subject)
}

// ListStudentsByTeacherID 根据老师ID获取学生列表
func (s *studentService) ListStudentsByTeacherID(ctx context.Context, teacherUserID int64, page, pageSize int) ([]*model.StudentProfile, int64, error) {
	// 检查用户是否存在
	user, err := s.userRepo.GetByID(ctx, teacherUserID)
	if err != nil {
		return nil, 0, errors.New("老师用户不存在")
	}

	// 检查用户是否是老师角色
	if user.Role != "teacher" {
		return nil, 0, errors.New("只有老师角色可以查看关联学生")
	}

	// 调用仓库层方法获取学生列表
	return s.studentRepo.ListByTeacherID(ctx, teacherUserID, page, pageSize)
}
