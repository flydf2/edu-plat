# 用户服务 (User Service)

用户服务是家教平台的核心服务之一，负责处理用户相关的所有操作，包括用户注册、登录、信息管理等功能。

## 服务概述

- **功能**：用户注册、登录、信息管理、角色管理等
- **技术栈**：Go、Gin、GORM、MySQL、Redis、gRPC
- **架构**：遵循清洁架构设计原则

## 目录结构

```
user-service/
├── cmd/
│   ├── http/           # HTTP服务器入口
│   └── grpc/           # gRPC服务器入口
├── configs/            # 配置文件
├── go.mod              # Go模块定义
├── internal/
│   ├── config/         # 配置加载
│   ├── dto/            # 数据传输对象
│   │   ├── request/    # 请求DTO
│   │   └── response/   # 响应DTO
│   ├── grpc/           # gRPC相关代码
│   │   └── server/     # gRPC服务实现
│   ├── handler/        # HTTP处理器
│   ├── middleware/     # 中间件
│   ├── model/          # 数据模型
│   ├── repository/     # 数据访问层
│   ├── router/         # 路由配置
│   └── service/        # 业务逻辑层
├── migrations/         # 数据库迁移
├── pkg/
│   ├── database/       # 数据库连接
│   ├── logger/         # 日志功能
│   ├── redis/          # Redis连接
│   └── utils/          # 工具函数
├── scripts/            # 脚本文件
└── test/               # 测试代码
```

## 依赖项

主要依赖项：
- Go 1.21
- Gin Web框架
- GORM ORM框架
- MySQL数据库
- Redis缓存
- JWT认证
- gRPC

具体依赖请查看 `go.mod` 文件。

## 配置说明

配置文件位于 `configs/config.yaml`，包含以下主要配置项：

- **server**：HTTP和gRPC服务器配置
- **grpc**：gRPC相关配置
- **database**：MySQL数据库配置
- **redis**：Redis配置
- **jwt**：JWT认证配置
- **log**：日志配置

## 构建和运行

### 构建

```bash
# 进入服务目录
cd services/user-service

# 构建HTTP服务器
go build -o bin/http ./cmd/http

# 构建gRPC服务器
go build -o bin/grpc ./cmd/grpc
```

### 运行

```bash
# 运行HTTP服务器
./bin/http

# 运行gRPC服务器
./bin/grpc
```

## API文档

### HTTP API

- **注册**：POST `/users/register`
- **登录**：POST `/users/login`
- **获取用户信息**：GET `/users/:id`
- **更新用户信息**：PUT `/users/:id`
- **上传头像**：POST `/users/:id/avatar`
- **删除用户**：DELETE `/users/:id`
- **用户列表**：GET `/users`

### gRPC API

- **GetUser**：获取用户信息
- **BatchGetUsers**：批量获取用户信息
- **CheckUserStatus**：检查用户状态

## 测试

```bash
# 运行单元测试
go test ./test/...

# 运行集成测试
# 注意：需要先启动数据库和Redis
go test -tags=integration ./test/...
```

## 部署

建议使用Docker容器化部署。Dockerfile和docker-compose.yml将在后续添加。

## 注意事项

1. 确保配置文件中的数据库和Redis连接信息正确
2. 首次运行前需要执行数据库迁移
3. 开发环境下可以设置 `server.mode` 为 `dev` 以启用跨域中间件

## 联系我们

如有问题或建议，请联系开发团队。