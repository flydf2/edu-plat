# 文件服务 (File Service)

## 📖 服务简介

文件服务是家教平台微服务系统的文件管理核心组件，负责文件上传、下载、存储、管理等核心功能。该服务支持多种文件类型，包括图片、文档、视频等，并提供文件版本管理、权限控制、CDN加速等高级特性。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   客户端层       │    │   文件服务层     │    │   存储层        │
│                 │    │                 │    │                 │
│  Web/Mobile    │◄──►│  File Service   │◄──►│  MinIO + MySQL  │
│  Upload Client │    │                 │    │                 │
│                 │    │  File Mgmt      │    │  File Storage   │
│                 │    │  Upload/Download│    │  File Metadata  │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **文件管理**: 文件上传、下载、删除、重命名
- **存储管理**: 多存储后端、文件分片、断点续传
- **权限控制**: 文件访问权限、用户配额管理
- **版本管理**: 文件版本控制、历史记录

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **对象存储**: MinIO (兼容S3)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0

### 存储特性
- **分片上传**: 支持大文件分片上传
- **断点续传**: 支持上传中断后继续
- **文件压缩**: 自动图片压缩和优化
- **CDN集成**: 支持CDN加速分发

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 文件管理
- **文件上传**: 支持单文件和多文件上传
- **文件下载**: 支持直接下载和签名下载
- **文件删除**: 软删除和硬删除
- **文件重命名**: 文件名称修改

### 2. 存储管理
- **多存储后端**: 支持本地存储、MinIO、阿里云OSS等
- **文件分片**: 大文件分片上传和合并
- **断点续传**: 支持上传中断后继续
- **存储策略**: 按文件类型和大小选择存储策略

### 3. 权限控制
- **访问权限**: 文件访问权限控制
- **用户配额**: 用户存储空间配额管理
- **共享设置**: 文件共享和分享链接
- **权限继承**: 基于目录的权限继承

### 4. 版本管理
- **版本控制**: 文件版本管理和历史记录
- **回滚功能**: 支持文件版本回滚
- **差异比较**: 文件版本差异比较
- **版本清理**: 自动清理过期版本

## 📁 项目结构

```
file-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   ├── 📁 storage/           # 存储后端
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
- **MinIO**: 8.0+ (可选)

### 1. 安装依赖
```bash
cd services/file-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8087
  mode: debug

storage:
  # 本地存储配置
  local:
    enabled: true
    root_path: "./uploads"
    max_file_size: 100MB
  
  # MinIO配置
  minio:
    enabled: true
    endpoint: localhost:9000
    access_key: minioadmin
    secret_key: minioadmin
    bucket: files
    use_ssl: false
  
  # 阿里云OSS配置
  aliyun_oss:
    enabled: false
    endpoint: oss-cn-hangzhou.aliyuncs.com
    access_key_id: your_access_key_id
    access_key_secret: your_access_key_secret
    bucket: your_bucket_name

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: file_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

upload:
  max_file_size: 100MB
  allowed_types: ["jpg", "jpeg", "png", "gif", "pdf", "doc", "docx", "mp4"]
  chunk_size: 5MB
  temp_dir: "./temp"
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/file-service cmd/main.go
./bin/file-service
```

### 4. 健康检查
```bash
curl http://localhost:8087/health
```

## 📚 API接口

### 文件管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/files/upload` | 上传文件 |
| `GET` | `/api/v1/files/:id` | 获取文件信息 |
| `GET` | `/api/v1/files/:id/download` | 下载文件 |
| `PUT` | `/api/v1/files/:id` | 更新文件信息 |
| `DELETE` | `/api/v1/files/:id` | 删除文件 |
| `GET` | `/api/v1/files` | 获取文件列表 |

### 分片上传接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/files/upload/init` | 初始化分片上传 |
| `POST` | `/api/v1/files/upload/chunk` | 上传分片 |
| `POST` | `/api/v1/files/upload/complete` | 完成分片上传 |
| `POST` | `/api/v1/files/upload/abort` | 取消分片上传 |

### 目录管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/directories` | 创建目录 |
| `GET` | `/api/v1/directories/:id` | 获取目录信息 |
| `PUT` | `/api/v1/directories/:id` | 更新目录 |
| `DELETE` | `/api/v1/directories/:id` | 删除目录 |
| `GET` | `/api/v1/directories/:id/files` | 获取目录下文件 |

### 权限管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/files/:id/share` | 分享文件 |
| `GET` | `/api/v1/files/shared` | 获取分享文件列表 |
| `PUT` | `/api/v1/files/:id/permissions` | 设置文件权限 |
| `DELETE` | `/api/v1/files/:id/share` | 取消分享 |

## 🗄️ 数据库设计

### 核心表结构
- **files**: 文件基本信息
- **file_chunks**: 文件分片信息
- **file_versions**: 文件版本信息
- **directories**: 目录信息
- **file_permissions**: 文件权限
- **file_shares**: 文件分享记录

### 数据模型特点
- **文件元数据**: 完整的文件元数据存储
- **分片管理**: 支持大文件分片存储
- **版本控制**: 文件版本历史记录
- **权限控制**: 细粒度的权限管理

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
# 启动测试环境
docker-compose -f test/docker-compose.yml up -d

# 运行集成测试
go test -tags=integration ./...
```

### 文件上传测试
```bash
# 测试文件上传
curl -X POST http://localhost:8087/api/v1/files/upload \
  -F "file=@test.jpg" \
  -F "category=avatar"
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **上传速度**: 文件上传速度统计
- **存储使用**: 存储空间使用情况
- **带宽使用**: 上传下载带宽统计

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t file-service .

# 运行容器
docker run -d \
  --name file-service \
  -p 8087:8087 \
  -v /uploads:/app/uploads \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  file-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: file-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: file-service
  template:
    metadata:
      labels:
        app: file-service
    spec:
      containers:
      - name: file-service
        image: file-service:latest
        ports:
        - containerPort: 8087
        volumeMounts:
        - name: uploads
          mountPath: /app/uploads
      volumes:
      - name: uploads
        persistentVolumeClaim:
          claimName: uploads-pvc
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | file_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8087 | 服务端口 |
| `MINIO_ENDPOINT` | localhost:9000 | MinIO端点 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Auth Service**: 权限验证
- **MinIO**: 对象存储服务
- **MySQL**: 文件元数据存储

### 被依赖服务
- **所有业务服务**: 文件上传和管理
- **前端应用**: 文件展示和下载
- **移动应用**: 文件上传和同步

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 文件元数据、权限信息
- **本地缓存**: 配置信息和静态数据
- **CDN缓存**: 静态文件CDN加速

### 存储优化
- **分片上传**: 大文件分片处理
- **异步处理**: 文件处理异步化
- **压缩优化**: 图片和文档压缩
- **存储分层**: 热冷数据分层存储

### 网络优化
- **断点续传**: 支持上传中断后继续
- **并发上传**: 多分片并发上传
- **带宽控制**: 上传下载带宽限制
- **CDN加速**: 静态文件CDN分发

## 🚨 故障处理

### 常见问题
1. **存储空间不足**: 自动清理和告警
2. **上传失败**: 重试机制和错误处理
3. **权限验证失败**: 降级到基础权限
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **存储故障**: 降级到备用存储
- **权限检查**: 降级到基础权限
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 文件安全
- **权限控制**: 细粒度的文件访问权限
- **文件验证**: 文件类型和大小验证
- **病毒扫描**: 文件安全扫描
- **加密存储**: 敏感文件加密存储

### 访问安全
- **签名下载**: 支持签名URL下载
- **防盗链**: 防止文件盗链
- **频率限制**: 上传下载频率限制
- **IP白名单**: 支持IP地址白名单

## 📚 开发指南

### 添加新存储后端
1. 实现存储接口
2. 添加配置选项
3. 更新业务逻辑
4. 添加相应的测试

### 扩展文件类型
1. 在配置中添加新类型
2. 实现类型处理逻辑
3. 更新验证规则
4. 添加相应的测试

## 📞 联系方式

- **服务负责人**: File Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 文件服务是系统的存储核心，请确保在生产环境中使用高可用的存储配置，并实现完整的文件备份和恢复机制。