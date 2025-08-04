# 家教平台项目目录结构

## 总体目录结构

```
service-edt-plat/
├── docs/                          # 项目文档
│   ├── microservices-architecture.md
│   ├── api-design.md
│   ├── database-design.md
│   └── project-structure.md
├── services/                      # 微服务目录
│   ├── user-service/             # 用户服务
│   ├── auth-service/             # 认证服务
│   ├── course-service/           # 课程服务
│   ├── order-service/            # 订单服务
│   ├── payment-service/          # 支付服务
│   ├── matching-service/         # 匹配服务
│   ├── message-service/          # 消息服务
│   ├── review-service/           # 评价服务
│   ├── live-service/             # 直播服务
│   ├── file-service/             # 文件服务
│   ├── notification-service/     # 通知服务
│   └── gateway-service/          # 网关服务
├── shared/                       # 共享组件
│   ├── common/                   # 通用工具类
│   ├── config/                   # 配置文件
│   └── proto/                    # 协议定义
├── infrastructure/               # 基础设施
│   ├── docker/                   # Docker配置
│   ├── kubernetes/               # K8s配置
│   ├── monitoring/               # 监控配置
│   └── scripts/                  # 部署脚本
├── frontend/                     # 前端应用
│   ├── student-app/              # 学生端
│   ├── teacher-app/              # 教师端
│   └── admin-portal/             # 管理后台
├── docker-compose.yml            # 本地开发环境
├── README.md                     # 项目说明
└── .gitignore                    # Git忽略文件
```

## 单个微服务目录结构（以user-service为例）

```
user-service/
├── cmd/
│   ├── http/                     # HTTP服务入口
│   │   └── main.go
│   └── grpc/                     # gRPC服务入口
│       └── main.go
├── internal/
│   ├── handler/                  # HTTP处理器层
│   │   ├── user_handler.go
│   │   ├── teacher_handler.go
│   │   └── student_handler.go
│   ├── grpc/                     # gRPC处理器层
│   │   ├── user_grpc.go
│   │   ├── teacher_grpc.go
│   │   └── student_grpc.go
│   ├── service/                  # 业务逻辑层
│   │   ├── user_service.go
│   │   ├── teacher_service.go
│   │   └── student_service.go
│   ├── repository/               # 数据访问层
│   │   ├── user_repository.go
│   │   ├── teacher_repository.go
│   │   └── student_repository.go
│   ├── model/                    # 数据模型
│   │   ├── user.go
│   │   ├── teacher_profile.go
│   │   └── student_profile.go
│   ├── dto/                      # 数据传输对象
│   │   ├── request/
│   │   │   ├── user_request.go
│   │   │   └── auth_request.go
│   │   └── response/
│   │       ├── user_response.go
│   │       └── common_response.go
│   ├── middleware/               # 中间件
│   │   ├── auth_middleware.go
│   │   ├── cors_middleware.go
│   │   ├── logging_middleware.go
│   │   └── grpc_middleware.go
│   ├── config/                   # 配置管理
│   │   ├── config.go
│   │   └── database.go
│   └── router/                   # 路由配置
│       ├── http_router.go
│       └── grpc_server.go
├── pkg/                          # 可复用的包
│   ├── database/
│   │   ├── mysql.go
│   │   └── redis.go
│   ├── logger/
│   │   └── logger.go
│   ├── utils/
│   │   ├── hash.go
│   │   ├── jwt.go
│   │   └── validator.go
│   └── errors/
│       └── errors.go
├── migrations/                   # 数据库迁移脚本
│   ├── 001_create_users_table.up.sql
│   ├── 001_create_users_table.down.sql
│   ├── 002_create_teacher_profiles_table.up.sql
│   ├── 002_create_teacher_profiles_table.down.sql
│   └── 003_create_student_profiles_table.up.sql
├── configs/                      # 配置文件
│   ├── config.yaml
│   ├── config.dev.yaml
│   └── config.prod.yaml
├── test/                         # 测试代码
│   ├── handler/
│   ├── service/
│   └── repository/
├── scripts/                      # 脚本文件
│   ├── build.sh
│   └── migrate.sh
├── Dockerfile                    # Docker构建文件
├── go.mod                        # Go模块定义
├── go.sum                        # Go模块校验
├── Makefile                      # 构建脚本
└── README.md                     # 服务说明
```

## 共享组件目录结构

```
shared/
├── pkg/                          # 共享包
│   ├── constants/                # 常量定义
│   │   ├── error_codes.go
│   │   └── response_codes.go
│   ├── utils/                    # 工具函数
│   │   ├── time_util.go
│   │   ├── json_util.go
│   │   ├── password_util.go
│   │   └── validator_util.go
│   ├── response/                 # 通用响应结构
│   │   ├── base_response.go
│   │   └── page_result.go
│   ├── errors/                   # 通用错误类型
│   │   ├── business_error.go
│   │   └── system_error.go
│   ├── middleware/               # 通用中间件
│   │   ├── logging.go
│   │   ├── recovery.go
│   │   └── rate_limit.go
│   └── database/                 # 数据库通用组件
│       ├── mysql.go
│       ├── redis.go
│       └── transaction.go
├── configs/                      # 通用配置
│   ├── redis.yaml
│   ├── mysql.yaml
│   └── rabbitmq.yaml
├── proto/                        # gRPC协议定义
│   ├── user/
│   │   ├── user.proto
│   │   └── user.pb.go           # 生成的Go代码
│   ├── course/
│   │   ├── course.proto
│   │   └── course.pb.go
│   └── order/
│       ├── order.proto
│       └── order.pb.go
├── api/                          # 生成的gRPC客户端
│   ├── user/
│   │   └── user_grpc.pb.go
│   ├── course/
│   │   └── course_grpc.pb.go
│   └── order/
│       └── order_grpc.pb.go
├── go.mod                        # Go模块定义
└── go.sum                        # Go模块校验
```

## 基础设施目录结构

```
infrastructure/
├── docker/
│   ├── mysql/
│   │   ├── Dockerfile
│   │   └── init.sql
│   ├── redis/
│   │   └── redis.conf
│   └── nginx/
│       └── nginx.conf
├── kubernetes/
│   ├── namespace.yaml
│   ├── configmap.yaml
│   ├── services/
│   │   ├── user-service.yaml
│   │   ├── course-service.yaml
│   │   └── ...
│   ├── deployments/
│   │   ├── user-deployment.yaml
│   │   ├── course-deployment.yaml
│   │   └── ...
│   └── ingress/
│       └── api-ingress.yaml
├── monitoring/
│   ├── prometheus/
│   │   └── prometheus.yml
│   ├── grafana/
│   │   └── dashboard.json
│   └── elasticsearch/
│       └── logstash.conf
└── scripts/
    ├── deploy.sh                 # 部署脚本
    ├── build.sh                  # 构建脚本
    └── init-db.sh                # 数据库初始化脚本
```

## 前端应用目录结构

```
frontend/
├── student-app/                  # 学生端（React/Vue）
│   ├── public/
│   ├── src/
│   │   ├── components/           # 通用组件
│   │   ├── pages/               # 页面组件
│   │   │   ├── home/
│   │   │   ├── courses/
│   │   │   ├── orders/
│   │   │   └── profile/
│   │   ├── services/            # API服务
│   │   ├── store/               # 状态管理
│   │   ├── utils/               # 工具函数
│   │   └── App.js
│   ├── package.json
│   └── Dockerfile
├── teacher-app/                  # 教师端
│   ├── public/
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   │   ├── dashboard/
│   │   │   ├── courses/
│   │   │   ├── students/
│   │   │   └── earnings/
│   │   ├── services/
│   │   ├── store/
│   │   └── App.js
│   ├── package.json
│   └── Dockerfile
└── admin-portal/                 # 管理后台
    ├── public/
    ├── src/
    │   ├── components/
    │   ├── pages/
    │   │   ├── users/
    │   │   ├── courses/
    │   │   ├── orders/
    │   │   └── statistics/
    │   ├── services/
    │   └── App.js
    ├── package.json
    └── Dockerfile
```

## 开发环境配置

### docker-compose.yml
```yaml
version: '3.8'
services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: root123
      MYSQL_DATABASE: edt_platform
    ports:
      - "3306:3306"
    volumes:
      - mysql_data:/var/lib/mysql

  redis:
    image: redis:6.2
    ports:
      - "6379:6379"

  rabbitmq:
    image: rabbitmq:3.9-management
    ports:
      - "5672:5672"
      - "15672:15672"

  elasticsearch:
    image: elasticsearch:7.15.0
    environment:
      - discovery.type=single-node
    ports:
      - "9200:9200"

volumes:
  mysql_data:
```

## 开发规范

### 代码规范
1. **命名规范：** 使用驼峰命名法，类名首字母大写
2. **包结构：** 按功能模块划分包结构
3. **注释规范：** 关键方法必须添加注释
4. **异常处理：** 统一异常处理机制

### 数据库规范
1. **表名：** 使用下划线分隔，小写字母
2. **字段名：** 使用下划线分隔，小写字母
3. **索引：** 为查询字段添加适当索引
4. **备注：** 表和字段必须添加注释

### API规范
1. **RESTful设计：** 遵循REST API设计规范
2. **版本控制：** API路径包含版本号
3. **响应格式：** 统一响应数据格式
4. **错误处理：** 统一错误码和错误消息

### Git规范
1. **分支管理：** 使用Git Flow分支管理策略
2. **提交信息：** 使用规范的提交信息格式
3. **代码审查：** 所有代码必须经过代码审查
4. **发布流程：** 遵循规范的发布流程

这个目录结构设计遵循了微服务架构的最佳实践，每个服务都有清晰的职责划分，便于团队协作开发和维护。 