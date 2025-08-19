# user-service 目录结构说明

## 概述
user-service 是家教平台的用户服务模块，负责用户的注册、登录、信息管理以及教师和学生相关的功能。本文件详细描述了该服务的目录结构及各目录的功能。

## 目录结构及功能说明

### 根目录文件
- `Dockerfile`: Docker 镜像构建配置文件，用于容器化部署服务
- `Makefile`: 包含常用命令的自动化构建脚本，如编译、测试、运行等
- `README.md`: 服务的说明文档，包含功能介绍、使用方法等
- `docker-compose.yml`: Docker Compose 配置文件，用于定义多容器应用
- `fix_dependencies.sh`: 依赖修复脚本，用于解决依赖问题
- `go.mod`: Go 模块定义文件，包含项目依赖信息
- `go.sum`: Go 依赖版本锁定文件

### cmd/
- `http/main.go`: HTTP 服务入口文件，负责初始化服务、配置路由和启动服务器

### configs/
- `config.yaml`: 应用配置文件，包含数据库连接、服务端口等配置信息

### internal/
内部包，包含服务的核心实现

- `config/config.go`: 配置加载和管理
- `dto/`: 数据传输对象，定义请求和响应的数据结构
  - `request/`: 请求数据结构
    - `auth_request.go`: 认证相关请求（注册、登录）
    - `student_request.go`: 学生相关请求
    - `teacher_request.go`: 教师相关请求
    - `user_request.go`: 用户相关请求
  - `response/`: 响应数据结构
    - `common_response.go`: 通用响应结构
- `handler/`: 请求处理器，处理HTTP请求并调用相应服务
  - `student_handler.go`: 学生相关请求处理
  - `teacher_handler.go`: 教师相关请求处理
  - `user_handler.go`: 用户相关请求处理
- `middleware/`: 中间件
  - `auth.go`: 认证中间件，验证请求中的token
- `model/`: 数据模型，对应数据库表结构
  - `student_profile.go`: 学生资料模型
  - `teacher_profile.go`: 教师资料模型
  - `user.go`: 用户基本信息模型
- `repository/`: 数据访问层，与数据库交互
  - `student_repository.go`: 学生数据访问
  - `teacher_repository.go`: 教师数据访问
  - `user_repository.go`: 用户数据访问
- `router/`: 路由定义
  - `router.go`: 定义API路由和绑定处理器
- `service/`: 业务逻辑层
  - `student_service.go`: 学生相关业务逻辑
  - `teacher_service.go`: 教师相关业务逻辑
  - `user_service.go`: 用户相关业务逻辑

### migrations/
- `20231120100000_init_schema.sql`: 数据库初始化迁移脚本，创建表结构

### pkg/
公共包，可被其他服务复用

- `database/mysql.go`: 数据库连接管理
- `errors/`: 错误定义和处理
- `logger/logger.go`: 日志工具
- `redis/redis.go`: Redis 客户端
- `utils/`: 工具函数

### scripts/
- `generate_grpc.sh`: gRPC 代码生成脚本

### test/
测试相关代码和脚本

- `handler/`: 处理器测试
- `integration/`: 集成测试
  - `user_test.go`: 用户相关集成测试
- `repository/`: 数据访问层测试
- `service/`: 业务逻辑层测试
- `verify_*.sh`: 各种验证脚本，用于测试服务功能

## 总结
user-service 采用了清晰的分层架构，包括API层（handler）、业务逻辑层（service）、数据访问层（repository）和数据模型层（model）。这种结构使得代码易于维护和扩展，同时也方便其他服务参考和复用。