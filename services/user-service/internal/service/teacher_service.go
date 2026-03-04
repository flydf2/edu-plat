package service

import (
	"context"
	"errors"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/dto/request"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/user-service/internal/repository"
)

// TeacherService 教师服务接口
type TeacherService interface {
	// 教师认证申请
	CertifyTeacher(ctx context.Context, userID int64, req request.TeacherCertificationRequest) (*model.TeacherProfile, error)
	// 获取教师详情
	GetTeacherProfile(ctx context.Context, userID int64) (*model.TeacherProfile, error)
	// 通过ID获取教师信息
	GetTeacherByID(ctx context.Context, teacherID int64) (*model.TeacherProfile, error)
	// 更新教师信息
	UpdateTeacherProfile(ctx context.Context, userID int64, req request.UpdateTeacherRequest) (*model.TeacherProfile, error)
	// 教师列表
	ListTeachers(ctx context.Context, page, pageSize int, subjects []string, location string, minRating, maxHourlyRate float64) ([]*model.TeacherProfile, int64, error)
	// 更新教师认证状态
	UpdateTeacherVerificationStatus(ctx context.Context, userID int64, status string) error
	// 获取待审核教师认证申请列表
	GetPendingTeacherCertifications(ctx context.Context, page, pageSize int, query string) ([]*model.TeacherProfile, int64, error)
	// 添加学生到老师
	AddStudent(ctx context.Context, teacherUserID, studentUserID int64) error
	// 从老师移除学生
	RemoveStudent(ctx context.Context, teacherUserID, studentUserID int64) error
	// 更新关联状态
	UpdateStudentRelationStatus(ctx context.Context, teacherUserID, studentUserID int64, status string) error
}

// teacherService 实现TeacherService接口
type teacherService struct {
	teacherRepo repository.TeacherRepository
	userRepo    repository.UserRepository
}

// convertEducationDetails 转换教育背景详情
func convertEducationDetails(reqDetails []request.EducationDetail) model.EducationDetails {
	var details model.EducationDetails
	for _, reqDetail := range reqDetails {
		detail := model.EducationDetail{
			Degree:         reqDetail.Degree,
			School:         reqDetail.School,
			Major:          reqDetail.Major,
			GraduationYear: reqDetail.GraduationYear,
			GPA:            reqDetail.GPA,
			Honors:         reqDetail.Honors,
		}
		details = append(details, detail)
	}
	return details
}

// convertCertificates 转换证书信息
func convertCertificates(reqCerts []request.Certificate) model.Certificates {
	var certs model.Certificates
	for _, reqCert := range reqCerts {
		cert := model.Certificate{
			Name:         reqCert.Name,
			Issuer:       reqCert.Issuer,
			IssueDate:    reqCert.IssueDate,
			ExpiryDate:   reqCert.ExpiryDate,
			CredentialID: reqCert.CredentialID,
		}
		certs = append(certs, cert)
	}
	return certs
}

// convertAwards 转换奖项信息
func convertAwards(reqAwards []request.Award) model.Awards {
	var awards model.Awards
	for _, reqAward := range reqAwards {
		award := model.Award{
			Name:        reqAward.Name,
			Issuer:      reqAward.Issuer,
			Year:        reqAward.Year,
			Description: reqAward.Description,
		}
		awards = append(awards, award)
	}
	return awards
}

// convertTeachingHistory 转换教学经历
func convertTeachingHistory(reqHistory []request.TeachingExperience) model.TeachingHistory {
	var history model.TeachingHistory
	for _, reqExp := range reqHistory {
		exp := model.TeachingExperience{
			Position:     reqExp.Position,
			Institution:  reqExp.Institution,
			Duration:     reqExp.Duration,
			Description:  reqExp.Description,
			Achievements: reqExp.Achievements,
		}
		history = append(history, exp)
	}
	return history
}

// NewTeacherService 创建教师服务实例
func NewTeacherService(teacherRepo repository.TeacherRepository, userRepo repository.UserRepository) TeacherService {
	return &teacherService{
		teacherRepo: teacherRepo,
		userRepo:    userRepo,
	}
}

// CertifyTeacher 教师认证申请
func (s *teacherService) CertifyTeacher(ctx context.Context, userID int64, req request.TeacherCertificationRequest) (*model.TeacherProfile, error) {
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
		UserID:             userID,
		RealName:           req.RealName,
		AvatarURL:          req.AvatarURL,
		Email:              req.Email,
		Phone:              req.Phone,
		Education:          req.Education,
		Major:              req.Major,
		University:         req.University,
		ExperienceYears:    req.ExperienceYears,
		Subjects:           req.Subjects,
		CertificateURLs:    req.CertificateURLs,
		Introduction:       req.Introduction,
		HourlyRate:         req.HourlyRate,
		Location:           req.Location,
		VerificationStatus: "pending",

		// 新增丰富信息
		EducationDetails:   convertEducationDetails(req.EducationDetails),
		Certificates:       convertCertificates(req.Certificates),
		Awards:             convertAwards(req.Awards),
		Skills:             model.JSONArray(req.Skills),
		Languages:          model.JSONArray(req.Languages),
		ResearchInterests:  model.JSONArray(req.ResearchInterests),
		Publications:       model.JSONArray(req.Publications),
		LinkedIn:           req.LinkedIn,
		Website:            req.Website,
		WeChat:             req.WeChat,
		TeachingPhilosophy: req.TeachingPhilosophy,
		TeachingStyle:      req.TeachingStyle,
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
func (s *teacherService) UpdateTeacherProfile(ctx context.Context, userID int64, req request.UpdateTeacherRequest) (*model.TeacherProfile, error) {
	profile, err := s.teacherRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("教师资料不存在")
	}

	// 更新基础字段
	if req.RealName != "" {
		profile.RealName = req.RealName
	}
	if req.AvatarURL != "" {
		profile.AvatarURL = req.AvatarURL
	}
	if req.Email != "" {
		profile.Email = req.Email
	}
	if req.Phone != "" {
		profile.Phone = req.Phone
	}
	if req.Education != "" {
		profile.Education = req.Education
	}
	if req.Major != "" {
		profile.Major = req.Major
	}
	if req.University != "" {
		profile.University = req.University
	}
	if req.ExperienceYears > 0 {
		profile.ExperienceYears = req.ExperienceYears
	}
	if len(req.Subjects) > 0 {
		profile.Subjects = model.JSONArray(req.Subjects)
	}
	if len(req.CertificateURLs) > 0 {
		profile.CertificateURLs = model.JSONArray(req.CertificateURLs)
	}
	if req.Introduction != "" {
		profile.Introduction = req.Introduction
	}
	if req.HourlyRate > 0 {
		profile.HourlyRate = req.HourlyRate
	}
	if req.Location != "" {
		profile.Location = req.Location
	}

	// 更新丰富信息
	if len(req.EducationDetails) > 0 {
		profile.EducationDetails = convertEducationDetails(req.EducationDetails)
	}
	if len(req.Certificates) > 0 {
		profile.Certificates = convertCertificates(req.Certificates)
	}
	if len(req.Awards) > 0 {
		profile.Awards = convertAwards(req.Awards)
	}
	if len(req.Skills) > 0 {
		profile.Skills = model.JSONArray(req.Skills)
	}
	if len(req.Languages) > 0 {
		profile.Languages = model.JSONArray(req.Languages)
	}
	if len(req.ResearchInterests) > 0 {
		profile.ResearchInterests = model.JSONArray(req.ResearchInterests)
	}
	if len(req.Publications) > 0 {
		profile.Publications = model.JSONArray(req.Publications)
	}
	if req.LinkedIn != "" {
		profile.LinkedIn = req.LinkedIn
	}
	if req.Website != "" {
		profile.Website = req.Website
	}
	if req.WeChat != "" {
		profile.WeChat = req.WeChat
	}
	if req.TeachingPhilosophy != "" {
		profile.TeachingPhilosophy = req.TeachingPhilosophy
	}
	if req.TeachingStyle != "" {
		profile.TeachingStyle = req.TeachingStyle
	}
	err = s.teacherRepo.Update(ctx, profile)
	if err != nil {
		return nil, err
	}
	// 同步更新user表信息
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user.RealName != profile.RealName && profile.RealName != "" {
		user.RealName = profile.RealName
	}
	if user.AvatarURL != profile.AvatarURL && profile.AvatarURL != "" {
		user.AvatarURL = profile.AvatarURL
	}
	if user.Email != profile.Email && profile.Email != "" {
		user.Email = profile.Email
	}
	if profile.Phone != "" {
		user.Phone = profile.Phone
	}
	err = s.userRepo.Update(ctx, user)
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

// GetPendingTeacherCertifications 获取待审核教师认证申请列表
func (s *teacherService) GetPendingTeacherCertifications(ctx context.Context, page, pageSize int, query string) ([]*model.TeacherProfile, int64, error) {
	// 参数校验
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100 // 限制最大页大小
	}

	// 调用仓库方法获取待审核列表
	return s.teacherRepo.ListPendingCertifications(ctx, page, pageSize, query)
}

// AddStudent 添加学生到老师
func (s *teacherService) AddStudent(ctx context.Context, teacherUserID, studentUserID int64) error {
	// 检查老师是否存在
	teacher, err := s.userRepo.GetByID(ctx, teacherUserID)
	if err != nil {
		return errors.New("老师用户不存在")
	}

	// 检查老师角色
	if teacher.Role != "teacher" {
		return errors.New("只有老师角色可以添加学生")
	}

	// 检查学生是否存在
	student, err := s.userRepo.GetByID(ctx, studentUserID)
	if err != nil {
		return errors.New("学生用户不存在")
	}

	// 检查学生角色
	if student.Role != "student" {
		return errors.New("只有学生角色可以被添加")
	}

	// 调用仓库方法添加学生
	return s.teacherRepo.AddStudent(ctx, teacherUserID, studentUserID)
}

// RemoveStudent 从老师移除学生
func (s *teacherService) RemoveStudent(ctx context.Context, teacherUserID, studentUserID int64) error {
	// 检查老师是否存在
	teacher, err := s.userRepo.GetByID(ctx, teacherUserID)
	if err != nil {
		return errors.New("老师用户不存在")
	}

	// 检查老师角色
	if teacher.Role != "teacher" {
		return errors.New("只有老师角色可以移除学生")
	}

	// 调用仓库方法移除学生
	return s.teacherRepo.RemoveStudent(ctx, teacherUserID, studentUserID)
}

// UpdateStudentRelationStatus 更新关联状态
func (s *teacherService) UpdateStudentRelationStatus(ctx context.Context, teacherUserID, studentUserID int64, status string) error {
	// 检查老师是否存在
	teacher, err := s.userRepo.GetByID(ctx, teacherUserID)
	if err != nil {
		return errors.New("老师用户不存在")
	}

	// 检查老师角色
	if teacher.Role != "teacher" {
		return errors.New("只有老师角色可以更新关联状态")
	}

	// 验证状态值
	if status != "active" && status != "inactive" {
		return errors.New("无效的状态值，只能是active或inactive")
	}

	// 调用仓库方法更新状态
	return s.teacherRepo.UpdateStudentRelationStatus(ctx, teacherUserID, studentUserID, status)
}
