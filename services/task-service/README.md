# 任务服务 (Task Service)

## 📖 服务简介

任务服务是家教平台微服务系统的任务管理核心组件，负责处理平台上的各种任务类型，包括学习任务、作业任务、考试任务等。该服务为用户提供完整的任务生命周期管理，支持任务创建、分配、执行、监控和评估，是平台教学管理的重要基础。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   任务服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│  Task Service   │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │ Task Mgmt       │    │  Task Data      │
│                 │    │ Assignment      │    │  Progress Data  │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **任务管理**: 任务创建、编辑、删除、状态管理
- **任务分配**: 任务分配给用户或用户组
- **进度跟踪**: 任务执行进度监控和统计
- **任务评估**: 任务完成质量评估和反馈

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **消息队列**: RabbitMQ (计划中)
- **搜索引擎**: Elasticsearch (计划中)
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化
- **WebSocket**: 实时进度推送

## 🔧 核心功能

### 1. 任务管理
- **任务创建**: 支持多种任务类型创建
- **任务编辑**: 任务内容和属性修改
- **任务删除**: 任务删除和批量删除
- **任务状态**: 完整的状态流转管理

### 2. 任务分配
- **用户分配**: 任务分配给指定用户
- **组分配**: 任务分配给用户组或班级
- **批量分配**: 支持批量任务分配
- **分配策略**: 智能分配算法支持

### 3. 进度跟踪
- **进度监控**: 实时任务执行进度
- **里程碑**: 任务关键节点标记
- **时间统计**: 任务耗时和效率分析
- **异常处理**: 任务异常状态处理

### 4. 任务评估
- **完成评估**: 任务完成质量评估
- **反馈系统**: 任务反馈和建议收集
- **统计分析**: 任务完成率统计
- **改进建议**: 基于数据的改进建议

## 📁 项目结构

```
task-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   ├── 📁 scheduler/         # 任务调度器
│   ├── 📁 evaluator/         # 任务评估器
│   └── 📁 utils/             # 工具函数
├── 📁 pkg/                    # 公共包
│   ├── 📁 config/            # 配置管理
│   ├── 📁 database/          # 数据库连接
│   ├── 📁 logger/            # 日志工具
│   ├── 📁 validator/         # 数据验证
│   └── 📁 scheduler/         # 调度工具
├── 📁 configs/                # 配置文件
│   └── config.yaml           # 服务配置
├── 📁 migrations/             # 数据库迁移
├── 📁 test/                   # 测试文件
├── 📁 docs/                   # 文档
├── go.mod                     # Go模块文件
└── README.md                  # 服务说明
```

## 🚀 快速开始

### 环境要求
- **Go**: 1.23.0+
- **MySQL**: 8.0+
- **Redis**: 6.0+

### 1. 安装依赖
```bash
cd services/task-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8094
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: task_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

task:
  max_concurrent: 100
  timeout_minutes: 120
  retry_count: 3
  enable_scheduler: true
  enable_evaluation: true

scheduler:
  worker_pool_size: 10
  queue_size: 1000
  check_interval: 30s
  max_retry_delay: 1h

evaluation:
  auto_evaluate: true
  evaluation_threshold: 0.8
  feedback_required: true
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/task-service cmd/main.go
./bin/task-service
```

### 4. 健康检查
```bash
curl http://localhost:8094/health
```

## 📚 API接口

### 任务管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/tasks` | 创建任务 |
| `GET` | `/api/v1/tasks` | 获取任务列表 |
| `GET` | `/api/v1/tasks/:id` | 获取任务详情 |
| `PUT` | `/api/v1/tasks/:id` | 更新任务 |
| `DELETE` | `/api/v1/tasks/:id` | 删除任务 |
| `POST` | `/api/v1/tasks/:id/status` | 更新任务状态 |

### 任务分配接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/tasks/:id/assign` | 分配任务 |
| `POST` | `/api/v1/tasks/:id/assign-batch` | 批量分配任务 |
| `GET` | `/api/v1/tasks/:id/assignments` | 获取任务分配列表 |
| `PUT` | `/api/v1/tasks/:id/assignments/:user_id` | 更新分配状态 |

### 进度跟踪接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/tasks/:id/progress` | 获取任务进度 |
| `PUT` | `/api/v1/tasks/:id/progress` | 更新任务进度 |
| `GET` | `/api/v1/tasks/:id/milestones` | 获取任务里程碑 |
| `POST` | `/api/v1/tasks/:id/milestones` | 添加任务里程碑 |

### 任务评估接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/tasks/:id/evaluate` | 评估任务 |
| `GET` | `/api/v1/tasks/:id/evaluation` | 获取任务评估 |
| `POST` | `/api/v1/tasks/:id/feedback` | 提交任务反馈 |
| `GET` | `/api/v1/tasks/:id/feedback` | 获取任务反馈 |

## 🗄️ 数据库设计

### 核心表结构
- **tasks**: 任务基本信息
- **task_assignments**: 任务分配关系
- **task_progress**: 任务执行进度
- **task_milestones**: 任务里程碑
- **task_evaluations**: 任务评估结果
- **task_feedback**: 任务反馈信息
- **task_schedules**: 任务调度信息

### 数据模型特点
- **任务类型**: 支持多种任务类型扩展
- **状态管理**: 完整的任务状态流转
- **进度跟踪**: 细粒度的进度记录
- **评估体系**: 多维度任务评估

## 🧪 测试

### 单元测试
```bash
# 运行所有测试
go test ./...

# 运行特定测试
go test ./internal/service

# 生成测试覆盖率
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### 集成测试
```bash
# 启动测试数据库
docker-compose -f test/docker-compose.yml up -d

# 运行集成测试
go test -tags=integration ./...
```

### 任务测试
```bash
# 测试任务创建
curl -X POST http://localhost:8094/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "测试任务", "description": "这是一个测试任务", "type": "learning"}'
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **任务处理**: 任务创建和分配性能
- **调度性能**: 任务调度器性能
- **评估性能**: 任务评估算法性能

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t task-service .

# 运行容器
docker run -d \
  --name task-service \
  -p 8094:8094 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  task-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: task-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: task-service
  template:
    metadata:
      labels:
        app: task-service
    spec:
      containers:
      - name: task-service
        image: task-service:latest
        ports:
        - containerPort: 8094
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | task_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8094 | 服务端口 |
| `ENABLE_SCHEDULER` | true | 是否启用调度器 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **Course Service**: 课程任务关联
- **Message Service**: 任务通知推送
- **Redis**: 任务缓存和进度缓存

### 被依赖服务
- **Course Service**: 课程任务管理
- **User Service**: 用户任务统计
- **Analytics Service**: 任务数据分析

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 任务信息、进度数据、评估结果
- **本地缓存**: 配置信息和静态数据
- **任务缓存**: 热门任务和用户任务缓存

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### 调度优化
- **工作池**: 并发任务处理
- **队列管理**: 任务优先级队列
- **负载均衡**: 任务分配负载均衡
- **失败重试**: 任务失败自动重试

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **调度失败**: 任务调度器故障处理
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **调度失败**: 降级到简单队列处理
- **缓存故障**: 直接查询数据库
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 数据安全
- **权限控制**: 基于用户的任务权限控制
- **任务验证**: 任务操作有效性验证
- **频率限制**: 任务操作频率限制
- **防刷机制**: 防止恶意任务操作

### 访问安全
- **用户验证**: 严格的用户身份验证
- **操作审计**: 完整的操作记录
- **API限流**: 防止API滥用
- **IP白名单**: 支持IP地址白名单

## 📚 开发指南

### 添加新任务类型
1. 在任务表中添加类型字段
2. 实现类型处理逻辑
3. 更新API接口和文档
4. 添加相应的测试用例

### 扩展评估算法
1. 实现新的评估算法
2. 更新评估配置
3. 添加算法测试
4. 更新文档和配置

## 📞 联系方式

- **服务负责人**: Task Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 任务服务是系统的教学管理核心，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的任务调度和评估系统。