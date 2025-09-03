# 订单服务 (Order Service)

## 📖 服务简介

订单服务是家教平台微服务系统的核心业务组件，负责订单管理、订单状态跟踪、退款处理等核心功能。该服务处理从课程选择到支付完成的完整订单生命周期，确保交易流程的可靠性和一致性。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   订单服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│ Order Service   │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  Order Mgmt     │    │  Order Data     │
│                 │    │  Refund Mgmt    │    │  Refund Data    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **订单管理**: 订单创建、状态跟踪、订单查询
- **退款处理**: 退款申请、审核、处理流程
- **订单统计**: 销售数据、趋势分析
- **库存管理**: 课程容量、预约管理

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **数据库**: MySQL 8.0+ (GORM v1.30.1)
- **缓存**: Redis v8.11.5
- **消息队列**: RabbitMQ (计划中)
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0
- **测试**: Testify v1.10.0

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 订单管理
- **订单创建**: 基于课程和用户信息创建订单
- **状态跟踪**: 待支付、已支付、已完成、已取消等状态
- **订单查询**: 按用户、状态、时间等条件查询
- **订单修改**: 订单信息更新和状态变更

### 2. 退款处理
- **退款申请**: 用户提交退款申请
- **退款审核**: 管理员审核退款申请
- **退款处理**: 自动或手动退款处理
- **退款记录**: 完整的退款流程记录

### 3. 订单统计
- **销售统计**: 按时间、课程、教师统计销售数据
- **趋势分析**: 销售趋势和预测分析
- **报表生成**: 定期生成销售报表
- **数据导出**: 支持多种格式的数据导出

### 4. 库存管理
- **课程容量**: 课程最大学生数量管理
- **预约管理**: 课程预约和取消
- **冲突检测**: 时间冲突检测和提醒
- **容量预警**: 课程容量不足预警

## 📁 项目结构

```
order-service/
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
cd services/order-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8084
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: order_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

rabbitmq:
  host: localhost
  port: 5672
  username: guest
  password: guest
  vhost: /
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/order-service cmd/main.go
./bin/order-service
```

### 4. 健康检查
```bash
curl http://localhost:8084/health
```

## 📚 API接口

### 订单管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/orders` | 创建订单 |
| `GET` | `/api/v1/orders/:id` | 获取订单详情 |
| `PUT` | `/api/v1/orders/:id` | 更新订单 |
| `DELETE` | `/api/v1/orders/:id` | 取消订单 |
| `GET` | `/api/v1/orders` | 获取订单列表 |
| `POST` | `/api/v1/orders/:id/confirm` | 确认订单 |
| `POST` | `/api/v1/orders/:id/cancel` | 取消订单 |

### 退款管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/orders/:id/refund` | 申请退款 |
| `GET` | `/api/v1/refunds/:id` | 获取退款详情 |
| `PUT` | `/api/v1/refunds/:id/approve` | 审核通过退款 |
| `PUT` | `/api/v1/refunds/:id/reject` | 拒绝退款 |
| `GET` | `/api/v1/refunds` | 获取退款列表 |

### 订单统计接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/orders/stats/daily` | 获取日销售统计 |
| `GET` | `/api/v1/orders/stats/monthly` | 获取月销售统计 |
| `GET` | `/api/v1/orders/stats/course` | 获取课程销售统计 |
| `GET` | `/api/v1/orders/stats/teacher` | 获取教师销售统计 |

## 🗄️ 数据库设计

### 核心表结构
- **orders**: 订单基本信息
- **order_items**: 订单项目详情
- **refunds**: 退款记录
- **order_status_logs**: 订单状态变更日志
- **order_payments**: 订单支付记录

### 数据模型特点
- **状态管理**: 完整的订单状态流转
- **审计日志**: 所有操作都有详细记录
- **软删除**: 数据安全删除
- **关联设计**: 订单与课程、用户的关联关系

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
wrk -t12 -c400 -d30s "http://localhost:8084/api/v1/orders"
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **订单处理**: 订单创建和处理性能
- **数据库性能**: 查询时间、连接池状态
- **业务指标**: 订单成功率、退款率

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t order-service .

# 运行容器
docker run -d \
  --name order-service \
  -p 8084:8084 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  order-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: order-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: order-service
  template:
    metadata:
      labels:
        app: order-service
    spec:
      containers:
      - name: order-service
        image: order-service:latest
        ports:
        - containerPort: 8084
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | order_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8084 | 服务端口 |
| `RABBITMQ_HOST` | localhost | RabbitMQ主机 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Course Service**: 课程信息查询
- **Payment Service**: 支付状态同步
- **Message Service**: 订单通知发送

### 被依赖服务
- **Payment Service**: 订单支付处理
- **Message Service**: 订单状态通知
- **Analytics Service**: 销售数据分析

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 热门订单、统计数据
- **本地缓存**: 配置信息和静态数据
- **缓存预热**: 服务启动时预加载热门数据

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### 异步处理
- **消息队列**: 订单状态变更异步通知
- **批量处理**: 批量订单操作
- **定时任务**: 定期清理过期订单

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **缓存失效**: 降级到数据库查询
3. **支付同步**: 支付状态同步失败处理
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **订单查询**: 降级到基础数据
- **统计服务**: 使用缓存数据
- **服务异常**: 返回503状态码

## 📚 开发指南

### 添加新订单类型
1. 在订单表中添加类型字段
2. 创建对应的扩展表
3. 更新业务逻辑和API接口
4. 添加相应的测试用例

### 扩展退款流程
1. 添加新的退款原因类型
2. 更新退款审核流程
3. 添加相应的API接口
4. 更新文档和测试

## 📞 联系方式

- **服务负责人**: Order Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 订单服务是系统的核心业务服务，涉及资金安全，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的审计日志。
