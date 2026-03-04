package grpc

import (
	"context"
	"log"
	"net"

	"github.com/edt-platform/service-edt-plat/services/user-service/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// UserServiceServerImpl 实现了生成的UserServiceServer接口
type UserServiceServerImpl struct {
	UnimplementedUserServiceServer
	studentService service.StudentService
}

// NewUserServiceServerImpl 创建UserServiceServerImpl实例
func NewUserServiceServerImpl(studentService service.StudentService) *UserServiceServerImpl {
	return &UserServiceServerImpl{
		studentService: studentService,
	}
}

// GetUser 实现GetUser接口方法
func (s *UserServiceServerImpl) GetUser(ctx context.Context, req *GetUserRequest) (*GetUserResponse, error) {
	// 实现获取用户逻辑
	log.Printf("Received GetUser request: %v", req)

	// 这里是示例实现，返回一个模拟用户
	return &GetUserResponse{
		Code:    200,
		Message: "Success",
		Data: &User{
			Id:       1,
			Username: "John Doe",
			Email:    "john.doe@example.com",
			Phone:    "1234567890",
		},
	}, nil
}

// UpdateUser 实现UpdateUser接口方法
func (s *UserServiceServerImpl) UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UpdateUserResponse, error) {
	// 实现更新用户逻辑
	log.Printf("Received UpdateUser request: %v", req)

	// 这里是示例实现，返回更新后的用户
	return &UpdateUserResponse{
		Code:    200,
		Message: "Success",
		Data: &User{
			Id:       req.UserId,
			Username: "Updated User",
			Email:    "updated@example.com",
			Phone:    req.Phone,
		},
	}, nil
}

// ListUsers 实现ListUsers接口方法
func (s *UserServiceServerImpl) ListUsers(ctx context.Context, req *ListUsersRequest) (*ListUsersResponse, error) {
	// 实现列出用户逻辑
	log.Printf("Received ListUsers request: %v", req)

	// 这里是示例实现，返回一些模拟用户
	return &ListUsersResponse{
		Code:    200,
		Message: "Success",
		Data: []*User{
			{
				Id:       1,
				Username: "John Doe",
				Email:    "john.doe@example.com",
				Phone:    "1234567890",
			},
			{
				Id:       2,
				Username: "Jane Smith",
				Email:    "jane.smith@example.com",
				Phone:    "0987654321",
			},
		},
		Total: 2,
	}, nil
}

// ListStudentsByTeacher 实现ListStudentsByTeacher接口方法
func (s *UserServiceServerImpl) ListStudentsByTeacher(ctx context.Context, req *ListStudentsByTeacherRequest) (*ListStudentsByTeacherResponse, error) {
	// 实现根据老师ID获取学生列表逻辑
	log.Printf("Received ListStudentsByTeacher request: %v", req)

	if s.studentService == nil {
		return &ListStudentsByTeacherResponse{
			Code:    500,
			Message: "Student service not initialized",
			Data:    []*Student{},
			Total:   0,
		}, nil
	}

	// 调用学生服务获取学生列表
	students, total, err := s.studentService.ListStudentsByTeacherID(
		ctx,
		req.TeacherUserId,
		int(req.Page),
		int(req.PageSize),
	)

	if err != nil {
		return &ListStudentsByTeacherResponse{
			Code:    500,
			Message: "Failed to get students: " + err.Error(),
			Data:    []*Student{},
			Total:   0,
		}, nil
	}

	// 转换为gRPC响应格式
	studentList := make([]*Student, len(students))
	for i, student := range students {
		studentList[i] = &Student{
			Id:                student.ID,
			UserId:            student.UserID,
			Grade:             student.Grade,
			School:            student.School,
			LearningSubjects:  student.LearningSubjects,
			LearningGoals:     student.LearningGoals,
			PreferredSchedule: student.PreferredSchedule,
			Location:          student.Location,
			ParentContact:     student.ParentContact,
			CreatedAt:         student.CreatedAt.Unix(),
			UpdatedAt:         student.UpdatedAt.Unix(),
		}
	}

	return &ListStudentsByTeacherResponse{
		Code:    200,
		Message: "Success",
		Data:    studentList,
		Total:   total,
	}, nil
}

// NewServer 创建一个新的gRPC服务器实例
func NewServer(studentService service.StudentService) *grpc.Server {
	// 创建gRPC服务器
	s := grpc.NewServer()

	// 注册用户服务
	RegisterUserServiceServer(s, NewUserServiceServerImpl(studentService))

	// 注册反射服务，以便可以使用grpcurl等工具进行测试
	reflection.Register(s)

	return s
}

// StartServer 启动gRPC服务器
func StartServer(server *grpc.Server, addr string) error {
	// 监听指定地址
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("gRPC server listening on %s", addr)

	// 启动服务
	if err := server.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}

	return nil
}