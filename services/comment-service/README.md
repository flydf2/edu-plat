# 评论服务 (Comment Service)

## 📖 服务简介

评论服务是家教平台微服务系统的互动核心组件，负责课程评论、教师评价、学生反馈等核心功能。该服务支持多级评论结构、评论审核、内容过滤等特性，为用户提供丰富的互动体验。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   评论服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│ Comment Service │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  Comment Mgmt   │    │  Comment Data   │
│                 │    │  Review Mgmt    │    │  Review Data    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **评论管理**: 评论发布、编辑、删除、审核
- **评价系统**: 课程评分、教师评价、学生反馈
- **内容过滤**: 敏感词过滤、垃圾评论检测
- **统计分析**: 评论数据统计、趋势分析

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **内容过滤**: 敏感词过滤库
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 评论管理
- **评论发布**: 支持文本、图片等多种评论类型
- **评论编辑**: 用户编辑自己的评论
- **评论删除**: 软删除和硬删除
- **评论审核**: 内容审核和状态管理

### 2. 评价系统
- **课程评分**: 课程星级评分和详细评价
- **教师评价**: 教师教学能力评价
- **学生反馈**: 学习体验反馈
- **评价统计**: 评分分布和趋势分析

### 3. 内容过滤
- **敏感词过滤**: 自动检测和过滤敏感内容
- **垃圾评论**: 基于规则的垃圾评论检测
- **内容审核**: 人工审核和自动审核
- **举报处理**: 用户举报和违规处理

### 4. 统计分析
- **评论统计**: 评论数量、活跃度统计
- **评分分析**: 评分分布、趋势分析
- **用户行为**: 用户评论行为分析
- **数据报表**: 定期生成统计报表

## 📁 项目结构

```
comment-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   ├── 📁 filter/            # 内容过滤
│   └── 📁 utils/             # 工具函数
├── 📁 pkg/                    # 公共包
│   ├── 📁 config/            # 配置管理
│   ├── 📁 database/          # 数据库连接
│   ├── 📁 logger/            # 日志工具
│   └── 📁 validator/         # 数据验证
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
cd services/comment-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8089
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: comment_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

comment:
  max_length: 1000
  max_depth: 5
  enable_audit: true
  auto_filter: true
  retention_days: 1095  # 3年

filter:
  sensitive_words_file: "./configs/sensitive_words.txt"
  enable_ai_filter: false
  ai_filter_url: "http://ai-filter-service:8080"
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/comment-service cmd/main.go
./bin/comment-service
```

### 4. 健康检查
```bash
curl http://localhost:8089/health
```

## 📚 API接口

### 评论管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/comments` | 发布评论 |
| `GET` | `/api/v1/comments/:id` | 获取评论详情 |
| `PUT` | `/api/v1/comments/:id` | 更新评论 |
| `DELETE` | `/api/v1/comments/:id` | 删除评论 |
| `GET` | `/api/v1/comments` | 获取评论列表 |
| `POST` | `/api/v1/comments/:id/reply` | 回复评论 |

### 评价管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/reviews` | 提交评价 |
| `GET` | `/api/v1/reviews/:id` | 获取评价详情 |
| `PUT` | `/api/v1/reviews/:id` | 更新评价 |
| `DELETE` | `/api/v1/reviews/:id` | 删除评价 |
| `GET` | `/api/v1/reviews` | 获取评价列表 |

### 内容审核接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/comments/:id/audit` | 审核评论 |
| `POST` | `/api/v1/comments/:id/report` | 举报评论 |
| `GET` | `/api/v1/audit/pending` | 获取待审核评论 |
| `PUT` | `/api/v1/audit/:id/approve` | 通过审核 |
| `PUT` | `/api/v1/audit/:id/reject` | 拒绝审核 |

### 统计分析接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/stats/comments` | 获取评论统计 |
| `GET` | `/api/v1/stats/reviews` | 获取评价统计 |
| `GET` | `/api/v1/stats/trends` | 获取趋势分析 |
| `GET` | `/api/v1/stats/users` | 获取用户统计 |

## 🗄️ 数据库设计

### 核心表结构
- **comments**: 评论基本信息
- **comment_replies**: 评论回复关系
- **reviews**: 评价信息
- **comment_audits**: 评论审核记录
- **comment_reports**: 评论举报记录
- **sensitive_words**: 敏感词库

### 数据模型特点
- **多级评论**: 支持无限层级的评论回复
- **关联设计**: 评论与课程、用户的关联关系
- **审核流程**: 完整的评论审核流程
- **内容过滤**: 敏感词过滤和垃圾评论检测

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

### 内容过滤测试
```bash
# 测试敏感词过滤
curl -X POST http://localhost:8089/api/v1/comments \
  -H "Content-Type: application/json" \
  -d '{"content": "测试内容", "target_id": 1, "target_type": "course"}'
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **评论处理**: 评论发布和处理性能
- **内容过滤**: 过滤算法性能统计
- **数据库性能**: 查询时间、连接池状态

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t comment-service .

# 运行容器
docker run -d \
  --name comment-service \
  -p 8089:8089 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  comment-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: comment-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: comment-service
  template:
    metadata:
      labels:
        app: comment-service
    spec:
      containers:
      - name: comment-service
        image: comment-service:latest
        ports:
        - containerPort: 8089
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | comment_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8089 | 服务端口 |
| `ENABLE_AUDIT` | true | 是否启用审核 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **Course Service**: 课程信息查询
- **Redis**: 评论缓存和计数

### 被依赖服务
- **Course Service**: 课程评论展示
- **User Service**: 用户评论统计
- **Analytics Service**: 评论数据分析

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 热门评论、统计数据
- **本地缓存**: 配置信息和敏感词库
- **评论缓存**: 评论列表和分页缓存

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### 内容过滤优化
- **敏感词库**: 高效的敏感词检测算法
- **缓存过滤**: 过滤结果缓存
- **异步处理**: 内容过滤异步化
- **AI过滤**: 智能内容过滤

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **内容过滤**: 降级到基础过滤
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **内容过滤失败**: 降级到基础过滤
- **审核服务**: 降级到自动审核
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 内容安全
- **敏感词过滤**: 自动检测和过滤敏感内容
- **垃圾评论**: 基于规则的垃圾评论检测
- **内容审核**: 人工审核和自动审核
- **举报机制**: 用户举报和违规处理

### 访问安全
- **权限控制**: 基于角色的评论权限
- **频率限制**: 评论发布频率限制
- **内容验证**: 评论内容格式验证
- **用户验证**: 严格的用户身份验证

## 📚 开发指南

### 添加新评论类型
1. 在评论表中添加类型字段
2. 实现类型处理逻辑
3. 更新API接口和文档
4. 添加相应的测试用例

### 扩展内容过滤
1. 添加新的过滤规则
2. 实现过滤算法
3. 更新配置和文档
4. 添加相应的测试

## 📞 联系方式

- **服务负责人**: Comment Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 评论服务是系统的互动核心，请确保在生产环境中实现完整的内容审核和过滤机制，保护用户免受不良内容影响。