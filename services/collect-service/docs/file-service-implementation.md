# 文件存储服务实现文档

## 1. 服务概述

文件存储服务(collect-service)是一个独立的微服务，负责处理平台上的文件上传、下载和管理功能。服务支持单点文件上传、批量文件上传，并提供文件查询、更新和删除等管理功能。所有文件与用户关联，用户只能访问和管理自己上传的文件。

## 2. 技术栈

- 编程语言: Go 1.23
- Web框架: Gin v1.10.1
- 数据库ORM: GORM v1.30.1
- 数据库: MySQL 8.0
- 缓存: Redis 6.0
- 文件存储: 本地文件系统 (可扩展至对象存储如S3)
- 认证: JWT
- 日志: Zap

## 3. 目录结构

```
collect-service/
├── README.md
├── cmd/
│   ├── http/
│   │   └── main.go       # HTTP服务入口
│   └── migrate/
│       └── main.go       # 数据库迁移入口
├── configs/
│   └── config.yaml       # 服务配置
├── docs/
│   └── collect-service-implementation.md  # 实现文档
├── go.mod
├── go.sum
├── internal/
│   ├── config/
│   │   └── config.go     # 配置加载
│   ├── dto/
│   │   └── response/
│   ├── handler/
│   │   ├── collect_handler.go  # 文件处理HTTP接口
│   │   └── health_handler.go # 健康检查接口
│   ├── middleware/
│   │   ├── auth.go       # 认证中间件
│   │   ├── cors.go       # CORS中间件
│   │   └── logging.go    # 日志中间件
│   ├── model/
│   │   └── collect.go       # 文件数据模型
│   ├── repository/
│   │   └── collect_repository.go  # 文件存储库
│   └── service/
│       └── collect_service.go    # 文件服务业务逻辑
├── migrations/
│   └── 202311150001_create_collects_table.go  # 数据库迁移脚本
├── pkg/
│   ├── database/
│   │   ├── mysql.go      # MySQL连接
│   │   └── redis.go      # Redis连接
│   └── logger/
│       └── logger.go     # 日志配置
└── test/
```

## 4. 数据模型

### collect (文件)

| 字段名    | 类型      | 说明                     |
|-----------|-----------|--------------------------|
| ID        | uint      | 主键ID                   |
| UserID    | uint      | 用户ID (外键)            |
| collectName  | string    | 文件名                   |
| collectPath  | string    | 文件存储路径             |
| collectSize  | int64     | 文件大小 (字节)          |
| collectType  | string    | 文件类型 (MIME类型)      |
| CreatedAt | time.Time | 创建时间                 |
| UpdatedAt | time.Time | 更新时间                 |
| DeletedAt | time.Time | 删除时间 (软删除)        |

## 5. API端点

### 5.1 健康检查

- **URL**: `/api/v1/health`
- **方法**: `GET`
- **描述**: 检查服务是否正常运行
- **认证**: 不需要
- **响应示例**: 
  ```json
  {
    "status": "UP",
    "collect": "collect service is running normally"
  }
  ```

### 5.2 文件管理

#### 5.2.1 单点文件上传

- **URL**: `/api/v1/collects`
- **方法**: `POST`
- **描述**: 上传单个文件
- **认证**: 需要 (JWT)
- **请求参数**: 
  - `collect`: 要上传的文件 (multipart/form-data)
- **响应示例**: 
  ```json
  {
    "id": 1,
    "user_id": 1,
    "collect_name": "example.jpg",
    "collect_path": "/uploads/123e4567-e89b-12d3-a456-426614174000.jpg",
    "collect_size": 102400,
    "collect_type": "image/jpeg",
    "created_at": "2023-11-15T10:00:00Z",
    "updated_at": "2023-11-15T10:00:00Z"
  }
  ```

#### 5.2.2 批量文件上传

- **URL**: `/api/v1/collects/batch`
- **方法**: `POST`
- **描述**: 批量上传文件
- **认证**: 需要 (JWT)
- **请求参数**: 
  - `collects`: 要上传的文件列表 (multipart/form-data)
- **响应示例**: 
  ```json
  [
    {
      "id": 1,
      "user_id": 1,
      "collect_name": "example1.jpg",
      "collect_path": "/uploads/123e4567-e89b-12d3-a456-426614174000.jpg",
      "collect_size": 102400,
      "collect_type": "image/jpeg",
      "created_at": "2023-11-15T10:00:00Z",
      "updated_at": "2023-11-15T10:00:00Z"
    },
    {
      "id": 2,
      "user_id": 1,
      "collect_name": "example2.pdf",
      "collect_path": "/uploads/234e5678-e89b-12d3-a456-426614174001.pdf",
      "collect_size": 204800,
      "collect_type": "application/pdf",
      "created_at": "2023-11-15T10:00:01Z",
      "updated_at": "2023-11-15T10:00:01Z"
    }
  ]
  ```

#### 5.2.3 获取文件信息

- **URL**: `/api/v1/collects/:id`
- **方法**: `GET`
- **描述**: 获取指定文件的详细信息
- **认证**: 需要 (JWT)
- **路径参数**: 
  - `id`: 文件ID
- **响应示例**: 
  ```json
  {
    "id": 1,
    "user_id": 1,
    "collect_name": "example.jpg",
    "collect_path": "/uploads/123e4567-e89b-12d3-a456-426614174000.jpg",
    "collect_size": 102400,
    "collect_type": "image/jpeg",
    "created_at": "2023-11-15T10:00:00Z",
    "updated_at": "2023-11-15T10:00:00Z"
  }
  ```

#### 5.2.4 获取用户文件列表

- **URL**: `/api/v1/collects`
- **方法**: `GET`
- **描述**: 获取当前用户的文件列表
- **认证**: 需要 (JWT)
- **查询参数**: 
  - `page`: 页码 (默认: 1)
  - `pageSize`: 每页数量 (默认: 10)
- **响应示例**: 
  ```json
  {
    "collects": [
      {
        "id": 1,
        "user_id": 1,
        "collect_name": "example.jpg",
        "collect_path": "/uploads/123e4567-e89b-12d3-a456-426614174000.jpg",
        "collect_size": 102400,
        "collect_type": "image/jpeg",
        "created_at": "2023-11-15T10:00:00Z",
        "updated_at": "2023-11-15T10:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
  ```

#### 5.2.5 更新文件信息

- **URL**: `/api/v1/collects/:id`
- **方法**: `PUT`
- **描述**: 更新文件信息 (目前仅支持更新文件名)
- **认证**: 需要 (JWT)
- **路径参数**: 
  - `id`: 文件ID
- **请求体示例**: 
  ```json
  {
    "collect_name": "new-example.jpg"
  }
  ```
- **响应示例**: 
  ```json
  {
    "collect": "collect updated successfully"
  }
  ```

#### 5.2.6 删除文件

- **URL**: `/api/v1/collects/:id`
- **方法**: `DELETE`
- **描述**: 删除指定文件
- **认证**: 需要 (JWT)
- **路径参数**: 
  - `id`: 文件ID
- **响应示例**: 
  ```json
  {
    "collect": "collect deleted successfully"
  }
  ```

## 6. 配置说明

主要配置项位于`configs/config.yaml`文件中：

```yaml
server:
  mode: debug
  port: 8088

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: 12345678
    database: collect_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: 
  db: 2
  pool_size: 10

jwt:
  secret: collect-service-secret-key
  expires_in: 24h

log:
  level: info
  output: stdout
```

## 7. 部署说明

### 7.1 环境准备

1. 安装Go 1.23或更高版本
2. 安装MySQL 8.0和Redis 6.0
3. 创建数据库`collect_service`

### 7.2 运行数据库迁移

```bash
cd services/collect-service
go run cmd/migrate/main.go
```

### 7.3 启动服务

```bash
cd services/collect-service
# 开发模式
go run cmd/http/main.go

# 生产模式
# 1. 构建二进制文件
go build -o collect-service cmd/http/main.go
# 2. 运行服务
./collect-service
```

## 8. 后续优化建议

1. 集成对象存储服务 (如AWS S3、阿里云OSS等) 替代本地文件系统
2. 实现文件分片上传功能，支持大文件上传
3. 添加文件访问权限控制
4. 实现文件预览功能
5. 添加文件压缩和优化功能
6. 增加文件上传进度监控
7. 实现文件自动备份和恢复机制
8. 添加更完善的日志和监控

## 9. 版本历史

- v1.0.0 (2023-11-15): 初始版本，支持基本的文件上传、下载和管理功能