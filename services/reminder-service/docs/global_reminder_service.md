# 日程服务 - 全局项目文档

## 项目概述

日程服务是EDT平台的核心微服务之一，提供完整的日程管理、提醒、协作功能。服务采用微服务架构设计，支持高并发、高可用的日程管理需求。

## 项目信息

- **服务名称**: reminder-service
- **服务版本**: v1.0.0
- **开发语言**: Go (Golang)
- **框架**: Gin Web Framework + GORM ORM
- **数据库**: MySQL 8.0+
- **缓存**: Redis (预留)
- **部署方式**: Docker容器化部署

## 项目结构

```
reminder-service/
├── cmd/
│   ├── http/                 # HTTP服务入口
│   │   └── main.go          # 主程序文件
│   └── migrate/             # 数据库迁移工具
│       └── main.go         # 迁移程序
├── internal/
│   ├── config/              # 配置管理
│   │   └── config.go       # 配置结构体
│   ├── dto/                 # 数据传输对象
│   │   ├── reminder_request.go    # 请求DTO
│   │   └── response/       # 响应DTO
│   │       └── standard_response.go
│   ├── handler/             # HTTP处理器
│   │   └── reminder_handler.go     # 日程处理器
│   ├── model/               # 数据模型
│   │   └── reminder.go       # 数据库模型
│   ├── repository/          # 数据访问层
│   │   └── reminder_repository.go  # 仓库实现
│   ├── service/             # 业务逻辑层
│   │   └── reminder_service.go     # 服务实现
│   └── middleware/          # 中间件
├── migrations/              # 数据库迁移文件
│   └── 001_create_reminders_table.sql
├── docs/                   # 项目文档
│   ├── reminder_api.md         # API文档
│   ├── reminder_database.md    # 数据库设计
│   ├── reminder_features.md    # 功能特性
│   └── global_reminder_service.md  # 全局文档
├── config/                 # 配置文件
│   ├── config.yaml        # 主配置文件
│   └── config.example.yaml # 配置示例
├── go.mod                 # Go模块文件
├── go.sum                 # Go依赖锁定
├── Dockerfile             # Docker镜像构建
├── docker-compose.yml     # Docker编排
├── README.md              # 项目说明
└── Makefile               # 构建脚本
```

## 快速开始

### 环境要求
- Go 1.23+
- MySQL 8.0+
- Redis 6.0+ (可选)
- Docker & Docker Compose (可选)

### 本地开发

1. **克隆项目**
```bash
git clone <repository-url>
cd reminder-service
```

2. **安装依赖**
```bash
go mod download
go mod tidy
```

3. **配置环境**
```bash
cp config/config.example.yaml config/config.yaml
# 编辑config.yaml配置数据库连接
```

4. **数据库初始化**
```bash
# 创建数据库
create database reminder_service;

# 运行迁移
cd cmd/migrate
go run main.go
```

5. **启动服务**
```bash
cd cmd/http
go run main.go
```

### Docker部署

1. **使用Docker Compose**
```bash
docker-compose up -d
```

2. **单独构建镜像**
```bash
docker build -t reminder-service .
docker run -p 8089:8089 reminder-service
```

## 配置说明

### 配置文件结构
```yaml
# config/config.yaml
server:
  port: 8089
  mode: debug

database:
  host: localhost
  port: 3306
  username: root
  password: password
  database: reminder_service
  charset: utf8mb4
  max_open_conns: 100
  max_idle_conns: 10

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0

jwt:
  secret: your-jwt-secret
  expire: 24h

log:
  level: info
  format: json
  output: stdout
```

### 环境变量支持
支持通过环境变量覆盖配置：
- `REMINDER_SERVER_PORT`
- `REMINDER_DB_HOST`
- `REMINDER_DB_PORT`
- `REMINDER_DB_USERNAME`
- `REMINDER_DB_PASSWORD`
- `REMINDER_DB_DATABASE`
- `REMINDER_REDIS_HOST`
- `REMINDER_JWT_SECRET`

## API端点

### 基础路径
- **本地开发**: `http://localhost:8089`
- **生产环境**: `https://api.edt-platform.com`

### API版本
- **当前版本**: v1
- **基础路径**: `/api/v1`
- **完整路径**: `http://localhost:8089/api/v1`

### 认证方式
- **类型**: JWT Bearer Token
- **Header**: `Authorization: Bearer <token>`
- **获取方式**: 通过用户服务获取JWT token

### 主要端点

#### 日程管理
- `POST /api/v1/reminders` - 创建日程
- `GET /api/v1/reminders` - 获取日程列表
- `GET /api/v1/reminders/{id}` - 获取日程详情
- `PUT /api/v1/reminders/{id}` - 更新日程
- `DELETE /api/v1/reminders/{id}` - 删除日程
- `GET /api/v1/reminders/range` - 获取时间范围日程

#### 参与者管理
- `POST /api/v1/reminders/{id}/participants` - 添加参与者
- `PUT /api/v1/reminders/{id}/participants/{user_id}` - 更新参与者状态
- `DELETE /api/v1/reminders/{id}/participants/{user_id}` - 移除参与者

#### 附件管理
- `POST /api/v1/reminders/{id}/attachments` - 添加附件
- `DELETE /api/v1/reminders/{id}/attachments/{attachment_id}` - 删除附件

## 数据库设计

### 表结构
- **reminders**: 日程主表
- **reminder_participants**: 日程参与者表
- **reminder_attachments**: 日程附件表
- **reminder_exceptions**: 日程例外日期表

### 数据库配置
```sql
-- 创建数据库
CREATE DATABASE reminder_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 创建用户并授权
CREATE USER 'reminder_user'@'%' IDENTIFIED BY 'reminder_password';
GRANT ALL PRIVILEGES ON reminder_service.* TO 'reminder_user'@'%';
FLUSH PRIVILEGES;
```

## 开发规范

### 代码规范
- **命名规范**: 使用驼峰式命名
- **包命名**: 全小写，简短有意义
- **错误处理**: 使用自定义错误类型
- **日志规范**: 结构化日志，包含trace_id

### API设计规范
- **RESTful**: 遵循RESTful设计原则
- **版本控制**: URL中包含版本号
- **错误处理**: 统一的错误响应格式
- **分页**: 统一的分页参数和响应格式

### 提交规范
- **提交信息**: 使用Conventional Commits
- **格式**: `<type>(<scope>): <description>`
- **类型**: feat, fix, docs, style, refactor, test, chore

## 测试策略

### 单元测试
```bash
go test ./...
```

### 集成测试
```bash
go test -tags=integration ./...
```

### 测试覆盖率
```bash
go test -cover ./...
```

## 监控与日志

### 日志配置
- **格式**: JSON格式
- **级别**: debug, info, warn, error
- **输出**: stdout/stderr
- **字段**: trace_id, user_id, request_id, duration

### 监控指标
- **业务指标**: 日程创建量、参与者响应率
- **系统指标**: QPS、响应时间、错误率
- **数据库指标**: 连接数、查询时间、慢查询

### 健康检查
- **路径**: `/health`
- **方法**: GET
- **响应**: {"status": "ok", "timestamp": "..."}

## 部署策略

### 环境配置
- **开发环境**: 本地Docker
- **测试环境**: Kubernetes集群
- **预生产**: 与生产环境配置相同
- **生产环境**: 高可用Kubernetes集群

### 部署流程
1. **代码提交**: 推送到Git仓库
2. **CI/CD**: 自动触发构建和测试
3. **镜像构建**: 构建Docker镜像
4. **部署**: 自动部署到目标环境
5. **验证**: 健康检查和功能验证

## 故障处理

### 常见问题
1. **数据库连接失败**
   - 检查数据库配置
   - 检查网络连接
   - 检查用户权限

2. **服务启动失败**
   - 检查端口占用
   - 检查配置文件
   - 检查依赖服务

3. **API调用失败**
   - 检查认证token
   - 检查请求参数
   - 查看错误日志

### 故障排查工具
```bash
# 查看服务日志
docker logs reminder-service

# 查看数据库状态
mysql -h localhost -u root -p

# 检查端口占用
lsof -i :8089
```

## 扩展计划

### 近期功能
- [ ] 日程标签系统
- [ ] 日程评论功能
- [ ] 日历共享功能
- [ ] 重复日程编辑功能

### 中期功能
- [ ] 移动端推送
- [ ] 日程模板功能
- [ ] 高级提醒规则
- [ ] 会议室预订集成

### 长期规划
- [ ] AI智能推荐
- [ ] 语音输入支持
- [ ] 第三方日历同步
- [ ] 地理位置提醒

## 贡献指南

### 开发环境设置
1. Fork项目仓库
2. 创建功能分支
3. 提交代码变更
4. 创建Pull Request

### 代码审查标准
- [ ] 代码符合规范
- [ ] 测试用例完整
- [ ] 文档更新及时
- [ ] 性能影响评估

## 联系信息

- **项目负责人**: [项目负责人邮箱]
- **技术支持**: [技术支持邮箱]
- **文档维护**: [文档维护邮箱]

## 许可证

本项目采用MIT许可证，详见 [LICENSE](../LICENSE) 文件。

## 更新记录

### v1.0.0 (2024-01-15)
- 初始版本发布
- 基础日程管理功能
- 参与者管理功能
- 附件管理功能
- 重复日程支持
- 提醒功能实现