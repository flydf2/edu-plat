# Go语言微服务技术栈详细说明

## 🛠️ 核心技术栈

### 后端框架
- **Go 1.21+** - 主要编程语言
- **Gin/Echo** - HTTP Web框架
- **gRPC** - 微服务间通信框架
- **GORM** - ORM框架
- **Wire** - 依赖注入框架
- **Viper** - 配置管理

### API网关
- **Kong** - 企业级API网关
- **Traefik** - 现代化反向代理和负载均衡器

### 数据库
- **MySQL 8.0+** - 主数据库
- **Redis 6.x** - 缓存和会话存储
- **golang-migrate** - 数据库迁移工具

### 消息队列
- **RabbitMQ** - 消息中间件
- **go-amqp** - RabbitMQ Go客户端

### 服务发现与配置
- **Consul** - 服务发现和配置中心
- **etcd** - 分布式键值存储

### 监控与日志
- **Prometheus** - 监控系统
- **Grafana** - 可视化面板
- **Jaeger** - 分布式链路追踪
- **Logrus/Zap** - 结构化日志

### 容器化部署
- **Docker** - 容器化
- **Kubernetes** - 容器编排
- **Helm** - Kubernetes包管理

## 📦 Go语言依赖包

### Web框架相关
```go
// Gin框架 (HTTP API)
github.com/gin-gonic/gin v1.9.1

// gRPC框架
google.golang.org/grpc v1.59.0
google.golang.org/protobuf v1.31.0

// 路由参数验证
github.com/go-playground/validator/v10 v10.15.5

// CORS中间件
github.com/gin-contrib/cors v1.4.0

// 限流中间件
github.com/gin-contrib/rate v1.0.0

// gRPC中间件
github.com/grpc-ecosystem/go-grpc-middleware v1.4.0
```

### 数据库相关
```go
// GORM ORM框架
gorm.io/gorm v1.25.5
gorm.io/driver/mysql v1.5.2

// Redis客户端
github.com/go-redis/redis/v8 v8.11.5

// 数据库迁移
github.com/golang-migrate/migrate/v4 v4.16.2
```

### 配置管理
```go
// 配置管理
github.com/spf13/viper v1.17.0

// 环境变量
github.com/joho/godotenv v1.4.0
```

### 认证授权
```go
// JWT处理
github.com/golang-jwt/jwt/v5 v5.1.0

// 密码加密
golang.org/x/crypto v0.14.0
```

### 消息队列
```go
// RabbitMQ客户端
github.com/streadway/amqp v1.1.0
```

### 工具库
```go
// UUID生成
github.com/google/uuid v1.4.0

// 时间处理
github.com/golang-module/carbon/v2 v2.2.8

// JSON处理
github.com/json-iterator/go v1.1.12

// 参数验证
github.com/go-playground/validator/v10 v10.15.5
```

### 测试相关
```go
// 测试框架
github.com/stretchr/testify v1.8.4

// HTTP测试
github.com/gavv/httpexpect/v2 v2.16.0

// 模拟工具
github.com/golang/mock v1.6.0
```

## 🏗️ 项目架构模式

### 清洁架构 (Clean Architecture)
```
internal/
├── handler/     # 接口层 - HTTP处理器
├── service/     # 应用层 - 业务逻辑
├── repository/  # 基础设施层 - 数据访问
└── model/       # 实体层 - 领域模型
```

### 依赖注入模式
使用Wire进行编译时依赖注入：
```go
//+build wireinject

func InitializeUserService() *service.UserService {
    wire.Build(
        repository.NewUserRepository,
        service.NewUserService,
    )
    return &service.UserService{}
}
```

## 🔧 开发工具链

### 代码质量
```bash
# 代码格式化
gofmt -w .

# 代码检查
golint ./...
go vet ./...

# 静态分析
golangci-lint run

# 测试覆盖率
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### 构建工具
```makefile
# Makefile示例
.PHONY: build test clean

build:
	go build -o bin/user-service cmd/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/

lint:
	golangci-lint run

docker-build:
	docker build -t user-service:latest .
```

## 📋 配置管理

### 配置文件结构 (config.yaml)
```yaml
server:
  http_port: 8080
  grpc_port: 9090
  mode: debug

grpc:
  port: 9090
  max_recv_msg_size: 4194304  # 4MB
  max_send_msg_size: 4194304  # 4MB
  connection_timeout: 10s
  keepalive:
    time: 30s
    timeout: 5s

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: password
    database: user_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

jwt:
  secret: your-secret-key
  expires_in: 24h

log:
  level: info
  format: json
  output: stdout
```

### 配置读取示例
```go
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Redis    RedisConfig    `mapstructure:"redis"`
    JWT      JWTConfig      `mapstructure:"jwt"`
    Log      LogConfig      `mapstructure:"log"`
}

func LoadConfig() (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath("configs/")
    
    if err := viper.ReadInConfig(); err != nil {
        return nil, err
    }
    
    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, err
    }
    
    return &config, nil
}
```

## 🚀 部署配置

### Dockerfile示例
```dockerfile
# 多阶段构建
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/configs ./configs

EXPOSE 8080
CMD ["./main"]
```

### Kubernetes Deployment
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: user-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: user-service
  template:
    metadata:
      labels:
        app: user-service
    spec:
      containers:
      - name: user-service
        image: user-service:latest
        ports:
        - containerPort: 8080
        env:
        - name: CONFIG_PATH
          value: "configs/config.prod.yaml"
        resources:
          requests:
            memory: "64Mi"
            cpu: "250m"
          limits:
            memory: "128Mi"
            cpu: "500m"
```

## 🧪 测试策略

### 单元测试
```go
func TestUserService_CreateUser(t *testing.T) {
    // 使用testify进行断言
    assert := assert.New(t)
    
    // 模拟依赖
    mockRepo := &mocks.UserRepository{}
    userService := service.NewUserService(mockRepo)
    
    // 设置期望
    mockRepo.On("Create", mock.AnythingOfType("*model.User")).Return(nil)
    
    // 执行测试
    err := userService.CreateUser(&dto.CreateUserRequest{
        Username: "testuser",
        Email:    "test@example.com",
    })
    
    // 验证结果
    assert.NoError(err)
    mockRepo.AssertExpectations(t)
}
```

### 集成测试
```go
func TestUserHandler_Integration(t *testing.T) {
    // 设置测试数据库
    db := setupTestDB()
    defer db.Close()
    
    // 创建测试服务器
    router := setupTestRouter(db)
    server := httptest.NewServer(router)
    defer server.Close()
    
    // 发送HTTP请求
    resp, err := http.Post(server.URL+"/api/v1/users", "application/json", 
        strings.NewReader(`{"username":"test","email":"test@example.com"}`))
    
    assert.NoError(t, err)
    assert.Equal(t, http.StatusCreated, resp.StatusCode)
}
```

## 📊 性能优化

### 数据库连接池
```go
func NewMySQLDB(config *Config) (*gorm.DB, error) {
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
        config.Database.MySQL.Username,
        config.Database.MySQL.Password,
        config.Database.MySQL.Host,
        config.Database.MySQL.Port,
        config.Database.MySQL.Database,
        config.Database.MySQL.Charset,
    )
    
    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        return nil, err
    }
    
    sqlDB, err := db.DB()
    if err != nil {
        return nil, err
    }
    
    sqlDB.SetMaxIdleConns(config.Database.MySQL.MaxIdleConns)
    sqlDB.SetMaxOpenConns(config.Database.MySQL.MaxOpenConns)
    sqlDB.SetConnMaxLifetime(time.Hour)
    
    return db, nil
}
```

### Redis缓存优化
```go
type CacheService struct {
    client *redis.Client
}

func (c *CacheService) Get(ctx context.Context, key string) (string, error) {
    return c.client.Get(ctx, key).Result()
}

func (c *CacheService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
    return c.client.Set(ctx, key, value, expiration).Err()
}

func (c *CacheService) GetUser(ctx context.Context, userID int64) (*model.User, error) {
    key := fmt.Sprintf("user:%d", userID)
    cached, err := c.Get(ctx, key)
    if err == nil {
        var user model.User
        if err := json.Unmarshal([]byte(cached), &user); err == nil {
            return &user, nil
        }
    }
    
    // 缓存未命中，从数据库获取
    // ...
}
```

这个技术栈设计充分考虑了Go语言的特点和最佳实践，为家教平台的微服务开发提供了完整的技术支撑。 