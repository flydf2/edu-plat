# gRPC微服务通信集成指南

## 🚀 gRPC简介

gRPC是Google开发的高性能、跨语言的RPC框架，特别适合微服务架构。相比REST API，gRPC具有以下优势：

- **高性能：** 使用HTTP/2协议，支持多路复用和流式传输
- **强类型：** 使用Protocol Buffers定义接口，编译时类型检查
- **跨语言：** 支持多种编程语言
- **代码生成：** 自动生成客户端和服务端代码
- **流式支持：** 支持客户端流、服务端流、双向流

## 🏗️ 架构设计

### 服务通信模式

```
┌─────────────────┐    HTTP/JSON    ┌─────────────────┐
│   前端应用      │ ──────────────→ │   API网关       │
│  (React/Vue)    │                 │   (Kong/Nginx)  │
└─────────────────┘                 └─────────────────┘
                                            │
                                            │ HTTP REST
                                            ▼
┌─────────────────┐                 ┌─────────────────┐
│   Gateway       │                 │   HTTP服务层    │
│   Service       │                 │   (Gin/Echo)    │
└─────────────────┘                 └─────────────────┘
        │                                   │
        │ gRPC                              │ gRPC
        ▼                                   ▼
┌─────────────────┐    gRPC     ┌─────────────────┐
│   User Service  │ ◄─────────► │ Course Service  │
└─────────────────┘             └─────────────────┘
        │                               │
        │ gRPC                          │ gRPC
        ▼                               ▼
┌─────────────────┐             ┌─────────────────┐
│  Order Service  │             │ Payment Service │
└─────────────────┘             └─────────────────┘
```

### 双协议支持

每个微服务同时提供：
- **HTTP REST API：** 对外暴露给前端和第三方
- **gRPC接口：** 微服务间内部通信

## 📋 Protocol Buffers定义

### 用户服务Proto定义

**proto/user/user.proto**
```protobuf
syntax = "proto3";

package user.v1;

option go_package = "github.com/edt-platform/service-edt-plat/api/user/v1";

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";

// 用户服务定义
service UserService {
  // 创建用户
  rpc CreateUser(CreateUserRequest) returns (CreateUserResponse);
  // 获取用户信息
  rpc GetUser(GetUserRequest) returns (GetUserResponse);
  // 更新用户信息
  rpc UpdateUser(UpdateUserRequest) returns (UpdateUserResponse);
  // 删除用户
  rpc DeleteUser(DeleteUserRequest) returns (google.protobuf.Empty);
  // 用户列表
  rpc ListUsers(ListUsersRequest) returns (ListUsersResponse);
  // 验证用户
  rpc VerifyUser(VerifyUserRequest) returns (VerifyUserResponse);
}

// 教师服务定义
service TeacherService {
  // 获取教师信息
  rpc GetTeacher(GetTeacherRequest) returns (GetTeacherResponse);
  // 更新教师信息
  rpc UpdateTeacher(UpdateTeacherRequest) returns (UpdateTeacherResponse);
  // 教师认证
  rpc CertifyTeacher(CertifyTeacherRequest) returns (CertifyTeacherResponse);
  // 教师列表
  rpc ListTeachers(ListTeachersRequest) returns (ListTeachersResponse);
}

// 消息定义
message User {
  int64 id = 1;
  string username = 2;
  string email = 3;
  string phone = 4;
  string real_name = 5;
  string avatar_url = 6;
  Gender gender = 7;
  string birth_date = 8;
  UserRole role = 9;
  UserStatus status = 10;
  google.protobuf.Timestamp created_at = 11;
  google.protobuf.Timestamp updated_at = 12;
}

message TeacherProfile {
  int64 id = 1;
  int64 user_id = 2;
  string education = 3;
  string major = 4;
  string university = 5;
  int32 experience_years = 6;
  repeated string subjects = 7;
  repeated string certificate_urls = 8;
  string introduction = 9;
  double hourly_rate = 10;
  string location = 11;
  VerificationStatus verification_status = 12;
  double rating = 13;
  int32 total_students = 14;
  int32 total_hours = 15;
  google.protobuf.Timestamp created_at = 16;
  google.protobuf.Timestamp updated_at = 17;
}

// 枚举定义
enum Gender {
  GENDER_UNSPECIFIED = 0;
  GENDER_MALE = 1;
  GENDER_FEMALE = 2;
}

enum UserRole {
  USER_ROLE_UNSPECIFIED = 0;
  USER_ROLE_STUDENT = 1;
  USER_ROLE_TEACHER = 2;
  USER_ROLE_ADMIN = 3;
}

enum UserStatus {
  USER_STATUS_UNSPECIFIED = 0;
  USER_STATUS_ACTIVE = 1;
  USER_STATUS_INACTIVE = 2;
  USER_STATUS_BANNED = 3;
}

enum VerificationStatus {
  VERIFICATION_STATUS_UNSPECIFIED = 0;
  VERIFICATION_STATUS_PENDING = 1;
  VERIFICATION_STATUS_APPROVED = 2;
  VERIFICATION_STATUS_REJECTED = 3;
}

// 请求/响应消息
message CreateUserRequest {
  string username = 1;
  string email = 2;
  string password = 3;
  string phone = 4;
  UserRole role = 5;
}

message CreateUserResponse {
  User user = 1;
}

message GetUserRequest {
  int64 id = 1;
}

message GetUserResponse {
  User user = 1;
}

message UpdateUserRequest {
  int64 id = 1;
  string real_name = 2;
  string avatar_url = 3;
  Gender gender = 4;
  string birth_date = 5;
}

message UpdateUserResponse {
  User user = 1;
}

message DeleteUserRequest {
  int64 id = 1;
}

message ListUsersRequest {
  int32 page = 1;
  int32 page_size = 2;
  UserRole role = 3;
  UserStatus status = 4;
}

message ListUsersResponse {
  repeated User users = 1;
  int64 total = 2;
  int32 page = 3;
  int32 page_size = 4;
}

message VerifyUserRequest {
  int64 user_id = 1;
  string password = 2;
}

message VerifyUserResponse {
  bool valid = 1;
  User user = 2;
}

// 教师相关消息
message GetTeacherRequest {
  int64 user_id = 1;
}

message GetTeacherResponse {
  User user = 1;
  TeacherProfile teacher_profile = 2;
}

message UpdateTeacherRequest {
  int64 user_id = 1;
  string education = 2;
  string major = 3;
  string university = 4;
  int32 experience_years = 5;
  repeated string subjects = 6;
  string introduction = 7;
  double hourly_rate = 8;
  string location = 9;
}

message UpdateTeacherResponse {
  TeacherProfile teacher_profile = 1;
}

message CertifyTeacherRequest {
  int64 user_id = 1;
  repeated string certificate_urls = 2;
}

message CertifyTeacherResponse {
  TeacherProfile teacher_profile = 1;
}

message ListTeachersRequest {
  int32 page = 1;
  int32 page_size = 2;
  repeated string subjects = 3;
  string location = 4;
  double min_rating = 5;
  double max_hourly_rate = 6;
}

message ListTeachersResponse {
  repeated TeacherInfo teachers = 1;
  int64 total = 2;
  int32 page = 3;
  int32 page_size = 4;
}

message TeacherInfo {
  User user = 1;
  TeacherProfile teacher_profile = 2;
}
```

### 课程服务Proto定义

**proto/course/course.proto**
```protobuf
syntax = "proto3";

package course.v1;

option go_package = "github.com/edt-platform/service-edt-plat/api/course/v1";

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";

// 课程服务定义
service CourseService {
  // 创建课程
  rpc CreateCourse(CreateCourseRequest) returns (CreateCourseResponse);
  // 获取课程
  rpc GetCourse(GetCourseRequest) returns (GetCourseResponse);
  // 更新课程
  rpc UpdateCourse(UpdateCourseRequest) returns (UpdateCourseResponse);
  // 删除课程
  rpc DeleteCourse(DeleteCourseRequest) returns (google.protobuf.Empty);
  // 课程列表
  rpc ListCourses(ListCoursesRequest) returns (ListCoursesResponse);
  // 搜索课程
  rpc SearchCourses(SearchCoursesRequest) returns (SearchCoursesResponse);
  // 获取教师课程
  rpc GetTeacherCourses(GetTeacherCoursesRequest) returns (GetTeacherCoursesResponse);
}

// 课程消息定义
message Course {
  int64 id = 1;
  int64 teacher_id = 2;
  int64 category_id = 3;
  string title = 4;
  string description = 5;
  string cover_image = 6;
  double price = 7;
  int32 duration = 8;
  DifficultyLevel difficulty_level = 9;
  int32 max_students = 10;
  TeachingMode teaching_mode = 11;
  CourseType course_type = 12;
  repeated string tags = 13;
  CourseStatus status = 14;
  int32 view_count = 15;
  int32 enrollment_count = 16;
  double rating = 17;
  int32 review_count = 18;
  google.protobuf.Timestamp created_at = 19;
  google.protobuf.Timestamp updated_at = 20;
}

// 枚举定义
enum DifficultyLevel {
  DIFFICULTY_LEVEL_UNSPECIFIED = 0;
  DIFFICULTY_LEVEL_BEGINNER = 1;
  DIFFICULTY_LEVEL_INTERMEDIATE = 2;
  DIFFICULTY_LEVEL_ADVANCED = 3;
}

enum TeachingMode {
  TEACHING_MODE_UNSPECIFIED = 0;
  TEACHING_MODE_ONLINE = 1;
  TEACHING_MODE_OFFLINE = 2;
  TEACHING_MODE_BOTH = 3;
}

enum CourseType {
  COURSE_TYPE_UNSPECIFIED = 0;
  COURSE_TYPE_ONE_ON_ONE = 1;
  COURSE_TYPE_SMALL_GROUP = 2;
  COURSE_TYPE_LARGE_CLASS = 3;
}

enum CourseStatus {
  COURSE_STATUS_UNSPECIFIED = 0;
  COURSE_STATUS_DRAFT = 1;
  COURSE_STATUS_PUBLISHED = 2;
  COURSE_STATUS_SUSPENDED = 3;
}

// 请求/响应消息（省略具体定义...）
```

## 🔧 代码实现

### gRPC服务端实现

**internal/grpc/user_grpc.go**
```go
package grpc

import (
    "context"
    "errors"

    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
    "google.golang.org/protobuf/types/known/emptypb"

    userv1 "github.com/edt-platform/service-edt-plat/api/user/v1"
    "github.com/edt-platform/service-edt-plat/internal/service"
)

type UserGRPCServer struct {
    userv1.UnimplementedUserServiceServer
    userService service.UserService
}

func NewUserGRPCServer(userService service.UserService) *UserGRPCServer {
    return &UserGRPCServer{
        userService: userService,
    }
}

func (s *UserGRPCServer) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
    // 参数验证
    if req.Username == "" || req.Email == "" || req.Password == "" {
        return nil, status.Error(codes.InvalidArgument, "缺少必要参数")
    }

    // 调用业务逻辑
    user, err := s.userService.CreateUser(ctx, &service.CreateUserRequest{
        Username: req.Username,
        Email:    req.Email,
        Password: req.Password,
        Phone:    req.Phone,
        Role:     convertRole(req.Role),
    })
    if err != nil {
        return nil, status.Error(codes.Internal, err.Error())
    }

    // 转换响应
    return &userv1.CreateUserResponse{
        User: convertUserToProto(user),
    }, nil
}

func (s *UserGRPCServer) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
    if req.Id <= 0 {
        return nil, status.Error(codes.InvalidArgument, "无效的用户ID")
    }

    user, err := s.userService.GetUser(ctx, req.Id)
    if err != nil {
        if errors.Is(err, service.ErrUserNotFound) {
            return nil, status.Error(codes.NotFound, "用户不存在")
        }
        return nil, status.Error(codes.Internal, err.Error())
    }

    return &userv1.GetUserResponse{
        User: convertUserToProto(user),
    }, nil
}

func (s *UserGRPCServer) VerifyUser(ctx context.Context, req *userv1.VerifyUserRequest) (*userv1.VerifyUserResponse, error) {
    valid, user, err := s.userService.VerifyUser(ctx, req.UserId, req.Password)
    if err != nil {
        return nil, status.Error(codes.Internal, err.Error())
    }

    resp := &userv1.VerifyUserResponse{
        Valid: valid,
    }
    if valid && user != nil {
        resp.User = convertUserToProto(user)
    }

    return resp, nil
}

// 类型转换函数
func convertUserToProto(user *service.User) *userv1.User {
    return &userv1.User{
        Id:       user.ID,
        Username: user.Username,
        Email:    user.Email,
        Phone:    user.Phone,
        RealName: user.RealName,
        // ... 其他字段转换
    }
}

func convertRole(role userv1.UserRole) string {
    switch role {
    case userv1.UserRole_USER_ROLE_STUDENT:
        return "student"
    case userv1.UserRole_USER_ROLE_TEACHER:
        return "teacher"
    case userv1.UserRole_USER_ROLE_ADMIN:
        return "admin"
    default:
        return "student"
    }
}
```

### gRPC服务器启动

**cmd/grpc/main.go**
```go
package main

import (
    "log"
    "net"

    "google.golang.org/grpc"
    "google.golang.org/grpc/reflection"

    userv1 "github.com/edt-platform/service-edt-plat/api/user/v1"
    "github.com/edt-platform/service-edt-plat/internal/config"
    grpcserver "github.com/edt-platform/service-edt-plat/internal/grpc"
    "github.com/edt-platform/service-edt-plat/internal/service"
    "github.com/edt-platform/service-edt-plat/pkg/database"
)

func main() {
    // 加载配置
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }

    // 初始化数据库
    db, err := database.NewMySQLDB(cfg)
    if err != nil {
        log.Fatal("Failed to connect database:", err)
    }

    // 初始化服务
    userService := service.NewUserService(db)
    userGRPCServer := grpcserver.NewUserGRPCServer(userService)

    // 创建gRPC服务器
    s := grpc.NewServer(
        grpc.UnaryInterceptor(loggingInterceptor),
        grpc.StreamInterceptor(streamLoggingInterceptor),
    )

    // 注册服务
    userv1.RegisterUserServiceServer(s, userGRPCServer)

    // 启用反射（开发环境）
    if cfg.Server.Mode == "debug" {
        reflection.Register(s)
    }

    // 启动服务器
    lis, err := net.Listen("tcp", ":"+cfg.GRPC.Port)
    if err != nil {
        log.Fatal("Failed to listen:", err)
    }

    log.Printf("gRPC server listening on :%s", cfg.GRPC.Port)
    if err := s.Serve(lis); err != nil {
        log.Fatal("Failed to serve:", err)
    }
}

func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
    log.Printf("gRPC call: %s", info.FullMethod)
    return handler(ctx, req)
}

func streamLoggingInterceptor(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
    log.Printf("gRPC stream call: %s", info.FullMethod)
    return handler(srv, ss)
}
```

### gRPC客户端调用

**pkg/client/user_client.go**
```go
package client

import (
    "context"
    "time"

    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"

    userv1 "github.com/edt-platform/service-edt-plat/api/user/v1"
)

type UserClient struct {
    client userv1.UserServiceClient
    conn   *grpc.ClientConn
}

func NewUserClient(address string) (*UserClient, error) {
    conn, err := grpc.Dial(address, 
        grpc.WithTransportCredentials(insecure.NewCredentials()),
        grpc.WithTimeout(10*time.Second),
    )
    if err != nil {
        return nil, err
    }

    client := userv1.NewUserServiceClient(conn)
    return &UserClient{
        client: client,
        conn:   conn,
    }, nil
}

func (c *UserClient) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
    return c.client.CreateUser(ctx, req)
}

func (c *UserClient) GetUser(ctx context.Context, userID int64) (*userv1.GetUserResponse, error) {
    return c.client.GetUser(ctx, &userv1.GetUserRequest{Id: userID})
}

func (c *UserClient) VerifyUser(ctx context.Context, userID int64, password string) (*userv1.VerifyUserResponse, error) {
    return c.client.VerifyUser(ctx, &userv1.VerifyUserRequest{
        UserId:   userID,
        Password: password,
    })
}

func (c *UserClient) Close() error {
    return c.conn.Close()
}
```

## 🛠️ 开发工具

### Makefile配置

```makefile
# Proto文件编译
.PHONY: proto
proto:
	@echo "Generating proto files..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/**/*.proto

# 安装proto工具
.PHONY: install-proto
install-proto:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 构建服务
.PHONY: build-grpc
build-grpc:
	go build -o bin/user-grpc cmd/grpc/main.go

.PHONY: build-http
build-http:
	go build -o bin/user-http cmd/http/main.go

# 运行服务
.PHONY: run-grpc
run-grpc:
	./bin/user-grpc

.PHONY: run-http
run-http:
	./bin/user-http

# 测试
.PHONY: test-grpc
test-grpc:
	go test -v ./internal/grpc/...
```

### 配置文件扩展

**configs/config.yaml**
```yaml
server:
  http_port: 8080
  grpc_port: 9090
  mode: debug

grpc:
  port: 9090
  max_recv_msg_size: 4194304  # 4MB
  max_send_msg_size: 4194304  # 4MB
  connection_timeout: 10s
  keepalive:
    time: 30s
    timeout: 5s
```

## 🧪 测试策略

### gRPC单元测试

```go
func TestUserGRPCServer_CreateUser(t *testing.T) {
    // 设置测试环境
    mockService := &mocks.UserService{}
    server := grpc.NewUserGRPCServer(mockService)

    // 测试数据
    req := &userv1.CreateUserRequest{
        Username: "testuser",
        Email:    "test@example.com",
        Password: "password123",
        Role:     userv1.UserRole_USER_ROLE_STUDENT,
    }

    // 设置mock期望
    mockService.On("CreateUser", mock.Anything, mock.AnythingOfType("*service.CreateUserRequest")).
        Return(&service.User{
            ID:       1,
            Username: "testuser",
            Email:    "test@example.com",
        }, nil)

    // 执行测试
    resp, err := server.CreateUser(context.Background(), req)

    // 验证结果
    assert.NoError(t, err)
    assert.NotNil(t, resp)
    assert.Equal(t, "testuser", resp.User.Username)
}
```

### gRPC集成测试

```go
func TestUserGRPCIntegration(t *testing.T) {
    // 启动测试服务器
    lis, err := net.Listen("tcp", ":0")
    require.NoError(t, err)

    s := grpc.NewServer()
    userv1.RegisterUserServiceServer(s, userGRPCServer)

    go func() {
        s.Serve(lis)
    }()
    defer s.Stop()

    // 创建客户端连接
    conn, err := grpc.Dial(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
    require.NoError(t, err)
    defer conn.Close()

    client := userv1.NewUserServiceClient(conn)

    // 测试创建用户
    resp, err := client.CreateUser(context.Background(), &userv1.CreateUserRequest{
        Username: "testuser",
        Email:    "test@example.com",
        Password: "password123",
    })

    assert.NoError(t, err)
    assert.NotNil(t, resp.User)
}
```

## 📊 性能优化

### 连接池配置

```go
// gRPC客户端连接池
type ClientPool struct {
    conns map[string]*grpc.ClientConn
    mutex sync.RWMutex
}

func (p *ClientPool) GetConn(address string) (*grpc.ClientConn, error) {
    p.mutex.RLock()
    conn, exists := p.conns[address]
    p.mutex.RUnlock()

    if exists {
        return conn, nil
    }

    p.mutex.Lock()
    defer p.mutex.Unlock()

    // 双重检查
    if conn, exists := p.conns[address]; exists {
        return conn, nil
    }

    // 创建新连接
    conn, err := grpc.Dial(address,
        grpc.WithTransportCredentials(insecure.NewCredentials()),
        grpc.WithKeepaliveParams(keepalive.ClientParameters{
            Time:                10 * time.Second,
            Timeout:             time.Second,
            PermitWithoutStream: true,
        }),
    )
    if err != nil {
        return nil, err
    }

    p.conns[address] = conn
    return conn, nil
}
```

### 流式处理

```go
// 批量处理用户
func (s *UserGRPCServer) BatchCreateUsers(stream userv1.UserService_BatchCreateUsersServer) error {
    var users []*userv1.User
    
    for {
        req, err := stream.Recv()
        if err == io.EOF {
            // 批量处理完成
            return stream.SendAndClose(&userv1.BatchCreateUsersResponse{
                Users: users,
                Count: int32(len(users)),
            })
        }
        if err != nil {
            return err
        }

        // 处理单个用户
        user, err := s.userService.CreateUser(stream.Context(), convertCreateUserRequest(req))
        if err != nil {
            return status.Error(codes.Internal, err.Error())
        }

        users = append(users, convertUserToProto(user))
    }
}
```

gRPC的集成为家教平台提供了高性能的微服务间通信能力，特别适合处理高并发和低延迟的场景。结合HTTP REST API，可以构建一个既对外友好又内部高效的微服务架构。 