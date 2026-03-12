package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/edt-platform/service-edt-plat/services/task-service/internal/dto"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/model"
	"github.com/edt-platform/service-edt-plat/services/task-service/internal/repository"
	"gorm.io/gorm"
)

// ApplicationService 申请服务接口
type ApplicationService interface {
	CreateApplication(ctx context.Context, req *dto.CreateApplicationRequest, applicantID uint, applicantType string) (*dto.ApplicationResponse, error)
	GetMyApplications(ctx context.Context, userID uint, query *dto.ApplicationQuery) (*dto.ApplicationListResponse, error)
	GetTaskApplications(ctx context.Context, taskID uint, userID uint, query *dto.ApplicationQuery) (*dto.ApplicationListResponse, error)
	GetReceivedApplications(ctx context.Context, userID uint, query *dto.ApplicationQuery) (*dto.ApplicationListResponse, error)
	HandleApplication(ctx context.Context, id uint, req *dto.HandleApplicationRequest, userID uint) error
	CancelApplication(ctx context.Context, id uint, userID uint, reason string) error
	ContactApplicant(ctx context.Context, id uint, req *dto.ContactApplicationRequest, userID uint) error
	GetApplication(ctx context.Context, id uint, userID uint) (*dto.ApplicationResponse, error)
	CheckEligibility(ctx context.Context, taskID uint, userID uint) (bool, error)
	GetUserApplicationByTaskID(ctx context.Context, taskID uint, userID uint) (*model.Application, error)
}

// applicationService 申请服务实现
type applicationService struct {
	applicationRepo repository.ApplicationRepository
	taskRepo        repository.TaskRepository
}

// NewApplicationService 创建申请服务
func NewApplicationService(applicationRepo repository.ApplicationRepository, taskRepo repository.TaskRepository) ApplicationService {
	return &applicationService{
		applicationRepo: applicationRepo,
		taskRepo:        taskRepo,
	}
}

// CreateApplication 创建申请
func (s *applicationService) CreateApplication(ctx context.Context, req *dto.CreateApplicationRequest, applicantID uint, applicantType string) (*dto.ApplicationResponse, error) {
	// 检查任务是否存在
	task, err := s.taskRepo.GetByID(ctx, req.TaskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	// 检查任务状态
	if task.Status != "active" {
		return nil, errors.New("task is not active")
	}

	// 检查是否是自己的任务
	if task.UserID == applicantID {
		return nil, errors.New("cannot apply to your own task")
	}

	// 检查是否已经申请过
	exists, err := s.applicationRepo.HasExistingApplication(ctx, req.TaskID, applicantID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing application: %w", err)
	}
	if exists {
		return nil, errors.New("already applied to this task")
	}

	// 创建申请
	application := &model.Application{
		TaskID:        req.TaskID,
		ApplicantID:   applicantID,
		ApplicantType: applicantType,
		Message:       req.Message,
		Status:        "pending",
	}

	if req.PriceOffer != nil {
		application.PriceOffer = req.PriceOffer
	}

	// 保存申请
	if err := s.applicationRepo.Create(ctx, application); err != nil {
		return nil, fmt.Errorf("failed to create application: %w", err)
	}

	// 增加任务申请数量
	if err := s.taskRepo.IncrementApplicationsCount(ctx, req.TaskID); err != nil {
		// 记录错误但不影响主流程
		fmt.Printf("failed to increment applications count: %v", err)
	}

	return s.convertToApplicationResponse(application), nil
}

// GetMyApplications 获取我的申请列表
func (s *applicationService) GetMyApplications(ctx context.Context, userID uint, query *dto.ApplicationQuery) (*dto.ApplicationListResponse, error) {
	// 设置默认值
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	applications, total, err := s.applicationRepo.GetMyApplications(ctx, userID, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get my applications: %w", err)
	}

	// 转换响应
	responses := make([]dto.ApplicationResponse, len(applications))
	for i, app := range applications {
		responses[i] = *s.convertToApplicationResponse(&app)
	}

	return &dto.ApplicationListResponse{
		List:     responses,
		Total:    total,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

// GetTaskApplications 获取任务的申请列表
func (s *applicationService) GetTaskApplications(ctx context.Context, taskID uint, userID uint, query *dto.ApplicationQuery) (*dto.ApplicationListResponse, error) {
	// 设置默认值
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	// 检查任务权限
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	if task.UserID != userID {
		// 只能查询自己的申请记录
		query.ApplicantID = userID
		// return nil, errors.New("permission denied: not task owner")
	}

	applications, total, err := s.applicationRepo.GetTaskApplications(ctx, taskID, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get task applications: %w", err)
	}

	// 转换响应
	responses := make([]dto.ApplicationResponse, len(applications))
	for i, app := range applications {
		responses[i] = *s.convertToApplicationResponse(&app)
	}

	return &dto.ApplicationListResponse{
		List:     responses,
		Total:    total,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

// HandleApplication 处理申请
func (s *applicationService) HandleApplication(ctx context.Context, id uint, req *dto.HandleApplicationRequest, userID uint) error {
	// 获取申请
	application, err := s.applicationRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get application: %w", err)
	}

	// 检查任务权限
	task, err := s.taskRepo.GetByID(ctx, application.TaskID)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}
	if task.UserID != userID {
		return errors.New("permission denied: not task owner")
	}

	// 检查申请状态
	if application.Status != "pending" {
		return errors.New("application is not pending")
	}

	// 更新申请状态
	newStatus := "accepted"
	if req.Action == "reject" {
		newStatus = "rejected"
	}

	if err := s.applicationRepo.UpdateStatus(ctx, id, newStatus); err != nil {
		return fmt.Errorf("failed to update application status: %w", err)
	}

	// 如果接受申请，可以创建交易记录（这里简化处理）
	if newStatus == "accepted" {
		// TODO: 创建交易记录
		fmt.Printf("Application %d accepted, should create transaction", id)
	}

	return nil
}

// CancelApplication 取消申请
func (s *applicationService) CancelApplication(ctx context.Context, id uint, userID uint, reason string) error {
	// 获取申请
	application, err := s.applicationRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get application: %w", err)
	}

	// 检查权限
	if application.ApplicantID != userID {
		return errors.New("permission denied: not application owner")
	}

	// 检查申请状态
	if application.Status != "pending" {
		return errors.New("application is not pending")
	}

	// 更新申请状态
	if err := s.applicationRepo.UpdateStatus(ctx, id, "cancelled"); err != nil {
		return fmt.Errorf("failed to cancel application: %w", err)
	}

	// 减少任务申请数量
	if err := s.taskRepo.DecrementApplicationsCount(ctx, application.TaskID); err != nil {
		fmt.Printf("failed to decrement applications count: %v", err)
	}

	return nil
}

// ContactApplicant 联系申请人
func (s *applicationService) ContactApplicant(ctx context.Context, id uint, req *dto.ContactApplicationRequest, userID uint) error {
	// 获取申请
	application, err := s.applicationRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get application: %w", err)
	}

	// 检查任务权限
	task, err := s.taskRepo.GetByID(ctx, application.TaskID)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}
	if task.UserID != userID {
		return errors.New("permission denied: not task owner")
	}

	// 检查联系次数限制
	if application.ContactCount >= application.MaxContactCount {
		return errors.New("maximum contact attempts reached")
	}

	// 增加联系次数
	if err := s.applicationRepo.IncrementContactCount(ctx, id); err != nil {
		return fmt.Errorf("failed to increment contact count: %w", err)
	}

	// TODO: 发送消息通知
	fmt.Printf("Contact applicant %d: %s", application.ApplicantID, req.Message)

	return nil
}

// GetApplication 获取申请详情
func (s *applicationService) GetApplication(ctx context.Context, id uint, userID uint) (*dto.ApplicationResponse, error) {
	application, err := s.applicationRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	// 检查权限
	task, err := s.taskRepo.GetByID(ctx, application.TaskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	if application.ApplicantID != userID && task.UserID != userID {
		return nil, errors.New("permission denied")
	}

	return s.convertToApplicationResponse(application), nil
}

// CheckEligibility 检查接单资格
func (s *applicationService) CheckEligibility(ctx context.Context, taskID uint, userID uint) (bool, error) {
	// 检查任务是否存在
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return false, fmt.Errorf("failed to get task: %w", err)
	}

	// 检查任务状态
	if task.Status != "active" {
		return false, nil
	}

	// 检查是否是自己的任务
	if task.UserID == userID {
		return false, nil
	}

	// 检查是否已经申请过
	exists, err := s.applicationRepo.HasExistingApplication(ctx, taskID, userID)
	if err != nil {
		return false, fmt.Errorf("failed to check existing application: %w", err)
	}
	if exists {
		return false, nil
	}

	return true, nil
}

// convertToApplicationResponse 转换申请模型到响应
func (s *applicationService) convertToApplicationResponse(application *model.Application) *dto.ApplicationResponse {
	response := &dto.ApplicationResponse{
		ID:            application.ID,
		TaskID:        application.TaskID,
		ApplicantID:   application.ApplicantID,
		ApplicantType: application.ApplicantType,
		Message:       application.Message,
		PriceOffer:    application.PriceOffer,
		Status:        application.Status,
		ContactCount:  application.ContactCount,
		CreatedAt:     application.CreatedAt,
		UpdatedAt:     application.UpdatedAt,
	}

	// 添加任务信息
	if application.Task.ID > 0 {
		response.Task = &dto.TaskResponse{
			ID:          application.Task.ID,
			UserID:      application.Task.UserID,
			TaskType:    application.Task.TaskType,
			Title:       application.Task.Title,
			Description: application.Task.Description,
			Subject:     application.Task.Subject,
			Grade:       application.Task.Grade,
			Price: dto.PriceDTO{
				Amount: application.Task.Price.Amount,
				Unit:   application.Task.Price.Unit,
			},
			StudentCount: application.Task.StudentCount,
			Requirements: application.Task.Requirements,
			Status:       application.Task.Status,
			CreatedAt:    application.Task.CreatedAt,
		}
	}

	return response
}

// GetReceivedApplications 获取用户收到的申请列表
func (s *applicationService) GetReceivedApplications(ctx context.Context, userID uint, query *dto.ApplicationQuery) (*dto.ApplicationListResponse, error) {
	// 设置默认值
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	applications, total, err := s.applicationRepo.GetReceivedApplications(ctx, userID, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get received applications: %w", err)
	}

	// 转换响应
	responses := make([]dto.ApplicationResponse, len(applications))
	for i, app := range applications {
		responses[i] = *s.convertToApplicationResponse(&app)
	}

	return &dto.ApplicationListResponse{
		List:     responses,
		Total:    total,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

// GetUserApplicationByTaskID 根据任务ID和用户ID获取申请信息
func (s *applicationService) GetUserApplicationByTaskID(ctx context.Context, taskID uint, userID uint) (*model.Application, error) {
	// 查询用户在该任务的申请
	application, err := s.applicationRepo.GetByTaskAndApplicant(ctx, taskID, userID)
	if err != nil {
		// 如果记录不存在，返回nil，而不是错误
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	// 检查权限：只有申请人自己或任务所有者可以查询
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	if application.ApplicantID != userID && task.UserID != userID {
		return nil, errors.New("permission denied")
	}

	return application, nil
}

// ApplicationListResponse 申请列表响应
type ApplicationListResponse struct {
	List     []dto.ApplicationResponse `json:"list"`
	Total    int64                     `json:"total"`
	Page     int                       `json:"page"`
	PageSize int                       `json:"pageSize"`
}
