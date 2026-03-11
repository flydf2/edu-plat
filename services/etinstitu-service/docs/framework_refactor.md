# Etinstitu Service 框架重构文档

## 概述

本次重构将 etinstitu-service 项目的整体框架代码更新为与 like-service 一致的结构，提升代码质量和可维护性。

## 修改内容

### 1. 依赖管理更新

- 更新 `go.mod` 文件，使用与 like-service 一致的依赖版本
- 添加 trace-service 依赖
- 升级 Go 版本到 1.23.0
- 添加必要的间接依赖

### 2. 配置结构重构

- 简化配置文件结构，移除不必要的配置项
- 统一配置格式，与 like-service 保持一致
- 更新配置字段映射关系
- 添加 tracing 配置支持

### 3. 包结构优化

#### 新增包
- `pkg/logger`: 基于 zap 的日志包
- `pkg/database`: 数据库连接管理包
- `internal/di`: 依赖注入容器
- `internal/middleware/tracing`: 链路追踪中间件

#### 重构包
- `internal/middleware/auth`: 重构认证中间件
- `internal/handler/health`: 新增健康检查处理器

### 4. 主程序重构

- 重构 `cmd/http/main.go`，使用新的框架结构
- 添加优雅关闭机制
- 集成依赖注入容器
- 添加链路追踪支持
- 统一错误处理和日志记录

### 5. 中间件更新

- 重构认证中间件，支持 JWT 配置
- 新增链路追踪中间件
- 更新 CORS 和日志中间件
- 统一中间件接口

### 6. 处理器更新

- 更新所有处理器的 `RegisterRoutes` 方法签名
- 添加认证中间件支持
- 统一导入路径
- 修复模块路径引用

## 技术特性

### 依赖注入
- 使用依赖注入容器管理服务依赖
- 简化服务初始化逻辑
- 提升代码可测试性

### 链路追踪
- 集成 trace-service 支持
- 支持分布式链路追踪
- 可配置的采样率和批处理

### 日志系统
- 基于 zap 的高性能日志
- 支持结构化日志
- 可配置的日志级别和输出

### 数据库管理
- 统一的数据库连接管理
- 支持连接池配置
- Redis 连接支持

## 配置文件

### 主要配置项
- `server.port`: 服务端口
- `database.mysql`: MySQL 数据库配置
- `redis`: Redis 配置
- `jwt`: JWT 认证配置
- `log`: 日志配置
- `tracing`: 链路追踪配置

### 配置示例
```yaml
server:
  port: 8093

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: 12345678
    database: etinstitu_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: 
  db: 3

jwt:
  secret: your-secret-key
  expire: 86400
  skip_paths:
    - /health
    - /api/v1/health

log:
  level: info
  output: stdout

tracing:
  enabled: true
  service_name: "etinstitu_service"
  trace_service: "http://localhost:8097"
  sampling_rate: 1.0
  batch_size: 10
  batch_timeout: "5s"
  enable_retry: true
  jwt_token: "your-jwt-token"
  debug: false
```

## 部署说明

### 环境要求
- Go 1.23.0+
- MySQL 8.0+
- Redis 6.0+
- trace-service (可选)

### 启动命令
```bash
cd services/etinstitu-service
go mod tidy
go mod vendor
go run cmd/http/main.go
```

### 健康检查
- 端点: `/health`
- 响应格式: JSON
- 包含服务状态、时间戳、版本信息

## 注意事项

1. 确保 trace-service 服务可用（如果启用追踪）
2. 更新环境变量和配置文件中的数据库连接信息
3. 检查 JWT 密钥配置
4. 验证 Redis 连接配置

## 后续优化建议

1. 添加单元测试和集成测试
2. 实现配置热重载
3. 添加监控指标收集
4. 优化数据库查询性能
5. 实现缓存策略

## 修改记录

- 2024-12-19: 完成框架重构，统一与 like-service 的代码结构
- 更新依赖管理、配置结构、包组织等核心组件
- 添加依赖注入、链路追踪、统一日志等新特性
