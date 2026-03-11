# 爬虫服务架构说明

## 整体架构

```
spider-service/
├── main.go                 # 主程序入口
├── go.mod                  # Go模块定义
├── go.sum                  # 依赖校验
├── .env.example           # 环境变量示例
├── env.example            # 环境变量示例
├── README.md              # 项目说明
├── ARCHITECTURE.md        # 架构说明
├── Makefile               # 构建脚本
├── Dockerfile             # Docker配置
├── docker-compose.yml     # 容器编排
├── quick-start.sh         # 快速启动脚本
├── test-spider.sh         # 测试脚本
├── configs/               # 配置文件目录
│   └── config.yaml        # YAML配置文件
├── scripts/               # 脚本目录
│   ├── start.sh           # 启动脚本
│   └── init.sql           # 数据库初始化脚本
├── logs/                  # 日志目录
└── internal/              # 内部包
    ├── config/            # 配置管理
    │   └── config.go      # 配置结构定义
    ├── database/          # 数据库管理
    │   └── database.go    # 数据库连接和模型
    └── spider/            # 爬虫核心逻辑
        ├── spider.go      # 爬虫主逻辑
        ├── http_client.go # HTTP客户端
        └── platforms/     # 平台实现
            ├── eduease.go # 易教网平台
            └── eduease_test.go # 测试文件
```

## 核心组件

### 1. 配置管理 (internal/config)

- **Config**: 主配置结构
- **DatabaseConfig**: 数据库配置
- **PlatformConfig**: 平台配置
- **SpiderConfig**: 爬虫配置

支持环境变量和配置文件两种配置方式。

### 2. 数据库管理 (internal/database)

- **Init()**: 初始化数据库连接
- **Teacher**: 教师信息数据模型
- 自动迁移表结构
- 支持MySQL数据库

### 3. 爬虫核心 (internal/spider)

#### Platform 接口
```go
type Platform interface {
    GetListURLs(baseURL string, maxPages int) []string
    ParseListPage(html string) ([]string, error)
    ParseDetailPage(html string, url string) (*database.Teacher, error)
    GetName() string
}
```

#### Spider 主结构
- 并发控制
- 去重机制
- 错误处理
- 日志记录

#### HTTP客户端
- 自定义User-Agent
- 请求头设置
- 超时控制
- 错误重试

### 4. 平台实现 (internal/spider/platforms)

#### EduEasePlatform
- 易教网特定解析规则
- CSS选择器配置
- 数据提取逻辑

## 数据流

```
1. 配置加载 → 2. 数据库连接 → 3. 平台选择 → 4. 列表页爬取 → 5. 详情页爬取 → 6. 数据解析 → 7. 数据库存储
```

## 并发模型

```
列表页爬取 (协程池)
    ↓
详情页URL通道
    ↓
详情页爬取 (协程池)
    ↓
数据库写入
```

## 扩展性设计

### 1. 平台扩展
- 实现Platform接口
- 在main.go中添加平台选择
- 配置文件支持

### 2. 数据源扩展
- 支持多种数据源
- 统一数据模型
- 插件化架构

### 3. 存储扩展
- 支持多种数据库
- 文件存储支持
- 缓存层支持

## 配置管理

### 环境变量
- 数据库连接信息
- 平台配置
- 爬虫参数

### 配置文件
- YAML格式
- 平台特定配置
- CSS选择器配置

## 部署方式

### 1. 本地运行
```bash
go run main.go
```

### 2. Docker运行
```bash
docker-compose up -d
```

### 3. 二进制部署
```bash
make build
./bin/spider-service
```

## 监控和日志

### 1. 日志记录
- 结构化日志
- 不同级别日志
- 文件输出

### 2. 性能监控
- 响应时间统计
- 成功率统计
- 资源使用监控

### 3. 错误处理
- 详细错误信息
- 重试机制
- 错误分类

## 安全考虑

### 1. 请求控制
- 请求频率限制
- User-Agent伪装
- 请求头随机化

### 2. 数据安全
- 数据库连接加密
- 敏感信息脱敏
- 访问权限控制

## 性能优化

### 1. 并发控制
- 协程池管理
- 连接池复用
- 内存使用优化

### 2. 缓存策略
- 页面内容缓存
- 数据库查询缓存
- 去重缓存

### 3. 资源管理
- 连接超时设置
- 内存泄漏防护
- 垃圾回收优化
