# 认证服务 (Auth Service)

## 概述
认证服务是EDT平台的核心服务之一，负责用户认证、授权和会话管理。该服务提供了基于JWT的身份验证机制，支持登录、登出、令牌刷新和验证等功能。

## 功能特性
- 用户登录认证
- 令牌生成与验证
- 令牌刷新
- 用户登出
- 验证码生成与验证
- 登录日志记录

## 技术栈
- Go 1.21
- Gin Web框架
- GORM ORM框架
- JWT令牌认证
- MySQL数据库
- Redis缓存
- Zap日志库
- Viper配置管理

## 目录结构
```
/auth-service
├── cmd/
│   └── http/
│       └── main.go       # HTTP服务入口
├── configs/
│   └── config.yaml       # 配置文件
├── go.mod                # 依赖管理
├── internal/
│   ├── config/
│   │   └── config.go     # 配置加载
│   ├── handler/
│   │   └── auth_handler.go # 认证处理器
│   ├── repository/
│   │   ├── auth_repository.go  # 认证仓库接口
│   │   ├── auth_repository_impl.go  # 认证仓库实现
│   │   └── model.go      # 数据模型
│   └── service/
│       ├── auth_service.go      # 认证服务接口
│       └── auth_service_impl.go # 认证服务实现
├── pkg/
│   ├── database/
│   │   ├── mysql.go      # MySQL连接
│   │   └── redis.go      # Redis连接
│   └── logger/
│       └── logger.go     # 日志工具
└── README.md             # 本文件
```

## 配置说明
配置文件位于 `configs/config.yaml`，包含以下主要配置项：
- 服务器端口
- 数据库连接信息
- Redis连接信息
- JWT密钥和过期时间
- 日志级别

## API接口
### 公开接口
- POST `/api/v1/auth/login` - 用户登录
- POST `/api/v1/auth/logout` - 用户登出
- POST `/api/v1/auth/refresh` - 刷新令牌
- GET `/api/v1/auth/captcha` - 生成验证码
- POST `/api/v1/auth/verify-captcha` - 验证验证码

### 受保护接口
- GET `/api/v1/auth/validate` - 验证令牌

## 数据库表结构
### auth_tokens表
- id (主键)
- user_id (用户ID)
- token_hash (令牌哈希)
- token_type (令牌类型)
- expires_at (过期时间)
- created_at (创建时间)
- updated_at (更新时间)

### login_logs表
- id (主键)
- user_id (用户ID)
- username (用户名)
- ip_address (IP地址)
- user_agent (用户代理)
- login_status (登录状态)
- message (消息)
- login_time (登录时间)

## 运行方法
1. 确保已安装Go 1.21或更高版本
2. 配置MySQL和Redis服务
3. 修改`configs/config.yaml`中的配置项
4. 运行命令 `go run cmd/http/main.go`

## 注意事项
- 本服务依赖用户服务提供用户信息验证，实际部署时需要确保用户服务正常运行
- 为了安全起见，生产环境中应使用HTTPS协议
- JWT密钥应保存在安全的地方，不应硬编码在代码中
- 定期轮换JWT密钥以提高安全性