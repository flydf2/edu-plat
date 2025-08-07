package service

import (
	"context"
	"errors"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/repository"
)

// TeacherService 教师服务接口
type TeacherService interface {
	// 教师认证申请
	CertifyTeacher(ctx context.Context, userID int64, education, major, university string, experienceYears int, subjects []string, certificateURLs []string, introduction string) (*model.TeacherProfile, error)
	// 获取教师详情
	GetTeacherProfile(ctx context.Context, userID int64) (*model.TeacherProfile, error)
	// 通过ID获取教师信息
	GetTeacherByID(ctx context.Context, teacherID int64) (*model.TeacherProfile, error)
	// 更新教师信息
	UpdateTeacherProfile(ctx context.Context, userID int64, education, major, university string, experienceYears int, subjects []string, introduction string, hourlyRate float64, location string) (*model.TeacherProfile, error)
	// 教师列表
	ListTeachers(ctx context.Context, page, pageSize int, subjects []string, location string, minRating, maxHourlyRate float64) ([]*model.TeacherProfile, int64, error)
	// 更新教师认证状态
	UpdateTeacherVerificationStatus(ctx context.Context, userID int64, status string) error
}

// teacherService 实现TeacherService接口
type teacherService struct {
	teacherRepo repository.TeacherRepository
	userRepo    repository.UserRepository
}

// NewTeacherService 创建教师服务实例
func NewTeacherService(teacherRepo repository.TeacherRepository, userRepo repository.UserRepository) TeacherService {
	return &teacherService{
		teacherRepo: teacherRepo,
		userRepo:    userRepo,
	}
}

// CertifyTeacher 教师认证申请
func (s *teacherService) CertifyTeacher(ctx context.Context, userID int64, education, major, university string, experienceYears int, subjects []string, certificateURLs []string, introduction string) (*model.TeacherProfile, error) {
	// 检查用户是否存在
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 检查用户是否已经是教师角色
	if user.Role != "teacher" {
		return nil, errors.New("只有教师角色可以申请认证")
	}

	// 检查是否已经提交过认证申请
	existingProfile, err := s.teacherRepo.GetByUserID(ctx, userID)
	if err == nil && existingProfile != nil {
		return nil, errors.New("已提交过认证申请，请等待审核")
	}

	// 创建教师认证资料
	profile := &model.TeacherProfile{
		UserID:           userID,
		Education:        education,
		Major:            major,
		University:       university,
		ExperienceYears:  experienceYears,
		Subjects:         subjects,
		CertificateURLs:  certificateURLs,
		Introduction:     introduction,
		VerificationStatus: "pending",
	}

	err = s.teacherRepo.Create(ctx, profile)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

// GetTeacherProfile 获取教师详情
func (s *teacherService) GetTeacherProfile(ctx context.Context, userID int64) (*model.TeacherProfile, error) {
	profile, err := s.teacherRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("教师资料不存在")
	}

	return profile, nil
}

// UpdateTeacherProfile 更新教师信息
func (s *teacherService) UpdateTeacherProfile(ctx context.Context, userID int64, education, major, university string, experienceYears int, subjects []string, introduction string, hourlyRate float64, location string) (*model.TeacherProfile, error) {
	profile, err := s.teacherRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("教师资料不存在")
	}

	// 更新字段
	if education != "" {
		profile.Education = education
	}
	if major != "" {
		profile.Major = major
	}
	if university != "" {
		profile.University = university
	}
	if experienceYears > 0 {
		profile.ExperienceYears = experienceYears
	}
	if len(subjects) > 0 {
		profile.Subjects = subjects
	}
	if introduction != "" {
		profile.Introduction = introduction
	}
	if hourlyRate > 0 {
		profile.HourlyRate = hourlyRate
	}
	if location != "" {
		profile.Location = location
	}

	err = s.teacherRepo.Update(ctx, profile)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

// ListTeachers 教师列表
func (s *teacherService) ListTeachers(ctx context.Context, page, pageSize int, subjects []string, location string, minRating, maxHourlyRate float64) ([]*model.TeacherProfile, int64, error) {
	return s.teacherRepo.List(ctx, page, pageSize, subjects, location, minRating, maxHourlyRate)
}

// GetTeacherByID 通过ID获取教师信息
func (s *teacherService) GetTeacherByID(ctx context.Context, teacherID int64) (*model.TeacherProfile, error) {
	profile, err := s.teacherRepo.GetByID(ctx, teacherID)
	if err != nil {
		return nil, errors.New("教师资料不存在")
	}

	return profile, nil
}

// UpdateTeacherVerificationStatus 更新教师认证状态
func (s *teacherService) UpdateTeacherVerificationStatus(ctx context.Context, userID int64, status string) error {
	// 检查用户是否存在
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return errors.New("用户不存在")
	}

	// 检查用户是否是教师角色
	if user.Role != "teacher" {
		return errors.New("只有教师角色可以更新认证状态")
	}

	// 检查教师资料是否存在
	_, err = s.teacherRepo.GetByUserID(ctx, userID)
	if err != nil {
		return errors.New("教师资料不存在")
	}

	// 更新认证状态
	return s.teacherRepo.UpdateVerificationStatus(ctx, userID, status)
}