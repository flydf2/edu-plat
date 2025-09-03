# 课程服务 (Course Service)

## 📖 服务简介

课程服务是家教平台微服务系统的核心业务组件，负责课程管理、分类管理、课程搜索、课程评价等核心功能。该服务为教师提供课程创建和管理能力，为学生提供课程发现和选择服务。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   课程服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│ Course Service  │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  Course Mgmt    │    │  Course Data    │
│                 │    │  Category Mgmt  │    │  Category Data  │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **课程管理**: 课程创建、编辑、删除、状态管理
- **分类管理**: 课程分类、标签、筛选
- **搜索服务**: 全文搜索、智能推荐
- **评价系统**: 课程评分、评论管理

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **搜索引擎**: Elasticsearch (计划中)
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 课程管理
- **课程创建**: 教师创建课程信息
- **课程编辑**: 课程内容、价格、时间更新
- **课程删除**: 软删除和硬删除
- **状态管理**: 草稿、发布、下架、归档

### 2. 分类管理
- **分类体系**: 多级分类结构
- **标签管理**: 课程标签和关键词
- **筛选规则**: 按分类、标签、价格筛选
- **推荐算法**: 基于分类的智能推荐

### 3. 搜索服务
- **全文搜索**: 课程名称、描述搜索
- **高级筛选**: 多条件组合筛选
- **排序功能**: 按价格、评分、时间排序
- **搜索建议**: 智能搜索提示

### 4. 评价系统
- **评分管理**: 课程评分统计
- **评论管理**: 学生评论和回复
- **评价审核**: 评论内容审核
- **数据统计**: 评分分布和趋势

## 📁 项目结构

```
course-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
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
cd services/course-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8083
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: course_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

search:
  elasticsearch:
    host: localhost
    port: 9200
    index: courses
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/course-service cmd/main.go
./bin/course-service
```

### 4. 健康检查
```bash
curl http://localhost:8083/health
```

## 📚 API接口

### 课程管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/courses` | 创建课程 |
| `GET` | `/api/v1/courses/:id` | 获取课程详情 |
| `PUT` | `/api/v1/courses/:id` | 更新课程 |
| `DELETE` | `/api/v1/courses/:id` | 删除课程 |
| `GET` | `/api/v1/courses` | 获取课程列表 |
| `POST` | `/api/v1/courses/:id/publish` | 发布课程 |
| `POST` | `/api/v1/courses/:id/unpublish` | 下架课程 |

### 分类管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/categories` | 创建分类 |
| `GET` | `/api/v1/categories` | 获取分类列表 |
| `PUT` | `/api/v1/categories/:id` | 更新分类 |
| `DELETE` | `/api/v1/categories/:id` | 删除分类 |
| `GET` | `/api/v1/categories/:id/courses` | 获取分类下的课程 |

### 搜索接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/courses/search` | 搜索课程 |
| `GET` | `/api/v1/courses/recommend` | 推荐课程 |
| `GET` | `/api/v1/courses/popular` | 热门课程 |
| `GET` | `/api/v1/courses/latest` | 最新课程 |

### 评价接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/courses/:id/reviews` | 添加课程评价 |
| `GET` | `/api/v1/courses/:id/reviews` | 获取课程评价 |
| `PUT` | `/api/v1/reviews/:id` | 更新评价 |
| `DELETE` | `/api/v1/reviews/:id` | 删除评价 |

## 🗄️ 数据库设计

### 核心表结构
- **courses**: 课程基本信息
- **course_categories**: 课程分类关联
- **course_tags**: 课程标签
- **course_reviews**: 课程评价
- **course_schedules**: 课程时间安排
- **course_materials**: 课程资料

### 数据模型特点
- **关联设计**: 课程与分类、标签的多对多关系
- **软删除**: 数据安全删除
- **状态管理**: 课程生命周期状态
- **审计字段**: 创建时间、更新时间、创建者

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

### 性能测试
```bash
# 使用wrk进行压力测试
wrk -t12 -c400 -d30s "http://localhost:8083/api/v1/courses/search?q=math"
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **搜索性能**: 搜索响应时间
- **数据库性能**: 查询时间、连接池状态
- **缓存命中率**: Redis缓存使用情况

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t course-service .

# 运行容器
docker run -d \
  --name course-service \
  -p 8083:8083 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  course-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: course-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: course-service
  template:
    metadata:
      labels:
        app: course-service
    spec:
      containers:
      - name: course-service
        image: course-service:latest
        ports:
        - containerPort: 8083
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | course_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8083 | 服务端口 |
| `ES_HOST` | localhost | Elasticsearch主机 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 教师和学生信息
- **File Service**: 课程图片和资料
- **Auth Service**: 权限验证
- **Trace Service**: 分布式追踪

### 被依赖服务
- **Order Service**: 课程订单创建
- **Payment Service**: 课程支付
- **Message Service**: 课程通知
- **Collect Service**: 课程收藏

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 热门课程、分类数据
- **本地缓存**: 配置信息和静态数据
- **缓存预热**: 服务启动时预加载热门数据

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 搜索和筛选性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### 搜索优化
- **全文索引**: 课程名称和描述索引
- **分词优化**: 中文分词支持
- **搜索结果缓存**: 热门搜索词缓存
- **异步索引**: 课程更新异步索引

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **搜索服务**: 降级到数据库模糊查询
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **搜索失败**: 降级到数据库查询
- **缓存故障**: 直接查询数据库
- **服务异常**: 返回503状态码

## 📚 开发指南

### 添加新课程类型
1. 在课程表中添加类型字段
2. 创建对应的扩展表
3. 更新业务逻辑和API接口
4. 添加相应的测试用例

### 扩展搜索功能
1. 添加新的搜索字段
2. 更新搜索逻辑和排序
3. 优化搜索性能
4. 更新文档和测试

## 📞 联系方式

- **服务负责人**: Course Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 课程服务是系统的核心业务服务，请确保在生产环境中使用高可用的数据库和缓存配置，并考虑添加搜索引擎以提升搜索性能。