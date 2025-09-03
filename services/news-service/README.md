# 新闻服务 (News Service)

## 📖 服务简介

新闻服务是家教平台微服务系统的内容管理核心组件，负责新闻发布、公告管理、内容审核等核心功能。该服务为平台提供丰富的内容资讯，支持多种内容类型和智能推荐，是平台信息传播的重要渠道。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   新闻服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│  News Service   │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  News Mgmt      │    │  News Data      │
│                 │    │  Content Mgmt   │    │  Content Data   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **新闻管理**: 新闻发布、编辑、删除、审核
- **内容管理**: 文章、公告、通知等内容管理
- **分类管理**: 内容分类、标签、专题管理
- **推荐系统**: 基于用户偏好的内容推荐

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

### 1. 新闻管理
- **新闻发布**: 支持富文本、图片、视频等多媒体内容
- **新闻编辑**: 在线编辑器和版本管理
- **新闻审核**: 内容审核和状态管理
- **新闻删除**: 软删除和硬删除

### 2. 内容管理
- **文章管理**: 长文章、短文章、图文混排
- **公告管理**: 系统公告、活动通知
- **专题管理**: 专题策划和内容聚合
- **内容模板**: 可配置的内容模板

### 3. 分类管理
- **分类体系**: 多级分类结构
- **标签管理**: 内容标签和关键词
- **专题分类**: 专题内容分类管理
- **动态分类**: 支持动态分类调整

### 4. 推荐系统
- **个性化推荐**: 基于用户行为的个性化推荐
- **热门推荐**: 基于热度的内容推荐
- **相关推荐**: 基于内容的相似推荐
- **实时推荐**: 实时更新推荐内容

## 📁 项目结构

```
news-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   ├── 📁 recommender/       # 推荐算法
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
cd services/news-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8091
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: news_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

news:
  max_title_length: 200
  max_content_length: 10000
  enable_audit: true
  auto_publish: false
  retention_days: 2555  # 7年

content:
  # 富文本编辑器配置
  editor:
    max_image_size: 5MB
    allowed_image_types: ["jpg", "jpeg", "png", "gif"]
    max_video_size: 50MB
    allowed_video_types: ["mp4", "avi", "mov"]
  
  # 内容审核配置
  audit:
    enable_auto_audit: true
    auto_audit_keywords: ["敏感词1", "敏感词2"]
    manual_audit_required: false
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/news-service cmd/main.go
./bin/news-service
```

### 4. 健康检查
```bash
curl http://localhost:8091/health
```

## 📚 API接口

### 新闻管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/news` | 发布新闻 |
| `GET` | `/api/v1/news/:id` | 获取新闻详情 |
| `PUT` | `/api/v1/news/:id` | 更新新闻 |
| `DELETE` | `/api/v1/news/:id` | 删除新闻 |
| `GET` | `/api/v1/news` | 获取新闻列表 |
| `POST` | `/api/v1/news/:id/publish` | 发布新闻 |
| `POST` | `/api/v1/news/:id/unpublish` | 下架新闻 |

### 内容管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/articles` | 创建文章 |
| `GET` | `/api/v1/articles/:id` | 获取文章详情 |
| `PUT` | `/api/v1/articles/:id` | 更新文章 |
| `DELETE` | `/api/v1/articles/:id` | 删除文章 |
| `GET` | `/api/v1/articles` | 获取文章列表 |

### 分类管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/categories` | 创建分类 |
| `GET` | `/api/v1/categories` | 获取分类列表 |
| `PUT` | `/api/v1/categories/:id` | 更新分类 |
| `DELETE` | `/api/v1/categories/:id` | 删除分类 |
| `GET` | `/api/v1/categories/:id/news` | 获取分类下的新闻 |

### 推荐接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/recommendations` | 获取推荐内容 |
| `GET` | `/api/v1/recommendations/personal` | 获取个性化推荐 |
| `GET` | `/api/v1/recommendations/popular` | 获取热门推荐 |
| `GET` | `/api/v1/recommendations/similar` | 获取相似内容 |

## 🗄️ 数据库设计

### 核心表结构
- **news**: 新闻基本信息
- **news_content**: 新闻详细内容
- **news_categories**: 新闻分类关联
- **news_tags**: 新闻标签
- **news_audits**: 新闻审核记录
- **categories**: 分类信息
- **tags**: 标签信息

### 数据模型特点
- **内容分离**: 新闻基本信息和详细内容分离存储
- **分类关联**: 支持多分类和多标签
- **审核流程**: 完整的审核流程记录
- **版本管理**: 支持内容版本管理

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

### 内容测试
```bash
# 测试新闻发布
curl -X POST http://localhost:8091/api/v1/news \
  -H "Content-Type: application/json" \
  -d '{"title": "测试新闻", "content": "测试内容", "category_id": 1}'
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **内容处理**: 内容发布和处理性能
- **推荐性能**: 推荐算法执行性能
- **缓存命中率**: Redis缓存使用情况

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t news-service .

# 运行容器
docker run -d \
  --name news-service \
  -p 8091:8091 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  news-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: news-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: news-service
  template:
    metadata:
      labels:
        app: news-service
    spec:
      containers:
      - name: news-service
        image: news-service:latest
        ports:
        - containerPort: 8091
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | news_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8091 | 服务端口 |
| `ENABLE_AUDIT` | true | 是否启用审核 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **File Service**: 图片和视频上传
- **Redis**: 新闻缓存和推荐缓存

### 被依赖服务
- **前端应用**: 新闻展示和推荐
- **其他服务**: 系统公告和通知
- **Analytics Service**: 内容数据分析

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 热门新闻、推荐内容、分类数据
- **本地缓存**: 配置信息和静态数据
- **内容缓存**: 新闻内容缓存

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### 内容优化
- **内容压缩**: 文本内容压缩存储
- **图片优化**: 自动图片压缩和格式转换
- **视频优化**: 视频格式转换和压缩
- **CDN加速**: 静态资源CDN加速

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **推荐失败**: 降级到热门内容
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **推荐失败**: 降级到热门内容
- **缓存故障**: 直接查询数据库
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 内容安全
- **内容审核**: 自动和人工内容审核
- **敏感词过滤**: 敏感词自动检测和过滤
- **权限控制**: 基于角色的内容管理权限
- **内容加密**: 敏感内容加密存储

### 访问安全
- **用户验证**: 严格的用户身份验证
- **操作审计**: 完整的操作记录
- **API限流**: 防止API滥用
- **IP白名单**: 支持IP地址白名单

## 📚 开发指南

### 添加新内容类型
1. 在内容表中添加类型字段
2. 实现类型处理逻辑
3. 更新API接口和文档
4. 添加相应的测试用例

### 扩展推荐算法
1. 实现新的推荐算法
2. 更新推荐配置
3. 添加算法测试
4. 更新文档和配置

## 📞 联系方式

- **服务负责人**: News Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 新闻服务是系统的内容管理核心，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的内容审核和推荐算法。