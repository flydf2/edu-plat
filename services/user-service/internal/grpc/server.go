package grpc

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// UserServiceServerImpl 实现了生成的UserServiceServer接口
type UserServiceServerImpl struct {
	UnimplementedUserServiceServer
	// 这里可以添加服务依赖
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

// NewServer 创建一个新的gRPC服务器实例
func NewServer() *grpc.Server {
	// 创建gRPC服务器
	s := grpc.NewServer()

	// 注册用户服务
	RegisterUserServiceServer(s, &UserServiceServerImpl{})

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