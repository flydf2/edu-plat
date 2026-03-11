# 支付服务 (Payment Service)

## 📖 服务简介

支付服务是家教平台微服务系统的核心金融组件，负责支付处理、资金管理、财务统计等核心功能。该服务集成多种支付方式，确保交易安全可靠，并提供完整的财务数据管理和报表功能。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   前端应用层     │    │   支付服务层     │    │   数据存储层     │
│                 │    │                 │    │                 │
│  Vue 3 + TS    │◄──►│ Payment Service │◄──►│   MySQL + Redis │
│  Element Plus   │    │                 │    │                 │
│                 │    │  Payment Proc   │    │  Payment Data   │
│                 │    │  Financial Mgmt │    │  Financial Data │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **支付处理**: 多种支付方式集成、支付流程管理
- **资金管理**: 账户余额、资金流水、提现管理
- **财务统计**: 收入统计、支出分析、财务报表
- **风控系统**: 交易监控、异常检测、风险控制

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

### 支付集成
- **支付宝**: 支付宝开放平台API
- **微信支付**: 微信支付API
- **银联支付**: 银联在线支付
- **银行转账**: 银行直连支付

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 支付处理
- **支付方式**: 支持支付宝、微信、银联等多种支付方式
- **支付流程**: 完整的支付流程管理
- **支付回调**: 异步支付结果处理
- **支付状态**: 实时支付状态跟踪

### 2. 资金管理
- **账户余额**: 用户账户余额管理
- **资金流水**: 完整的资金变动记录
- **提现管理**: 提现申请、审核、处理
- **资金冻结**: 订单资金冻结和解冻

### 3. 财务统计
- **收入统计**: 按时间、课程、教师统计收入
- **支出分析**: 退款、手续费等支出统计
- **财务报表**: 定期生成财务报表
- **税务处理**: 税务计算和申报支持

### 4. 风控系统
- **交易监控**: 实时交易监控和异常检测
- **风险控制**: 交易限额、频率控制
- **欺诈检测**: 基于规则的欺诈检测
- **合规检查**: 支付合规性检查

## 📁 项目结构

```
payment-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   ├── 📁 payment/           # 支付集成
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
cd services/payment-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8085
  mode: debug

database:
  mysql:
    host: localhost
    port: 3306
    username: root
    password: your-password
    database: payment_service
    charset: utf8mb4
    max_idle_conns: 10
    max_open_conns: 100

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
  pool_size: 10

payment:
  alipay:
    app_id: your_alipay_app_id
    private_key: your_private_key
    public_key: alipay_public_key
    notify_url: http://localhost:8085/api/v1/payments/alipay/notify
  
  wechat:
    app_id: your_wechat_app_id
    mch_id: your_mch_id
    api_key: your_api_key
    notify_url: http://localhost:8085/api/v1/payments/wechat/notify
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/payment-service cmd/main.go
./bin/payment-service
```

### 4. 健康检查
```bash
curl http://localhost:8085/health
```

## 📚 API接口

### 支付接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `POST` | `/api/v1/payments/create` | 创建支付订单 |
| `POST` | `/api/v1/payments/query` | 查询支付状态 |
| `POST` | `/api/v1/payments/refund` | 申请退款 |
| `GET` | `/api/v1/payments/:id` | 获取支付详情 |
| `GET` | `/api/v1/payments` | 获取支付列表 |

### 资金管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/accounts/balance` | 获取账户余额 |
| `GET` | `/api/v1/accounts/transactions` | 获取资金流水 |
| `POST` | `/api/v1/accounts/withdraw` | 申请提现 |
| `GET` | `/api/v1/withdrawals` | 获取提现记录 |

### 财务统计接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/finance/income/daily` | 获取日收入统计 |
| `GET` | `/api/v1/finance/income/monthly` | 获取月收入统计 |
| `GET` | `/api/v1/finance/expense/daily` | 获取日支出统计 |
| `GET` | `/api/v1/finance/reports` | 获取财务报表 |

## 🗄️ 数据库设计

### 核心表结构
- **payments**: 支付记录
- **payment_methods**: 支付方式配置
- **accounts**: 用户账户
- **transactions**: 资金流水
- **withdrawals**: 提现记录
- **financial_reports**: 财务报表

### 数据模型特点
- **事务安全**: 所有资金操作都在事务中执行
- **审计日志**: 完整的操作记录和变更历史
- **数据加密**: 敏感信息加密存储
- **关联设计**: 支付与订单、用户的关联关系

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

### 支付测试
```bash
# 使用沙箱环境测试支付
curl -X POST http://localhost:8085/api/v1/payments/test \
  -H "Content-Type: application/json" \
  -d '{"amount": 100, "method": "alipay"}'
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **支付成功率**: 支付成功率和失败率
- **数据库性能**: 查询时间、连接池状态
- **业务指标**: 交易金额、交易笔数

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t payment-service .

# 运行容器
docker run -d \
  --name payment-service \
  -p 8085:8085 \
  -e DB_HOST=mysql \
  -e REDIS_HOST=redis \
  payment-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payment-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: payment-service
  template:
    metadata:
      labels:
        app: payment-service
    spec:
      containers:
      - name: payment-service
        image: payment-service:latest
        ports:
        - containerPort: 8085
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `DB_HOST` | localhost | MySQL主机地址 |
| `DB_PORT` | 3306 | MySQL端口 |
| `DB_USERNAME` | root | MySQL用户名 |
| `DB_PASSWORD` | | MySQL密码 |
| `DB_DATABASE` | payment_service | MySQL数据库名 |
| `REDIS_HOST` | localhost | Redis主机地址 |
| `REDIS_PORT` | 6379 | Redis端口 |
| `SERVER_PORT` | 8085 | 服务端口 |
| `ALIPAY_APP_ID` | | 支付宝应用ID |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **User Service**: 用户信息验证
- **Order Service**: 订单信息查询
- **Message Service**: 支付结果通知
- **Trace Service**: 分布式追踪

### 被依赖服务
- **Order Service**: 订单支付状态更新
- **Message Service**: 支付结果通知
- **Analytics Service**: 财务数据分析

## 📈 性能优化

### 缓存策略
- **Redis缓存**: 支付状态、账户余额
- **本地缓存**: 配置信息和静态数据
- **缓存预热**: 服务启动时预加载配置

### 数据库优化
- **连接池**: 数据库连接复用
- **索引优化**: 查询性能优化
- **读写分离**: 主从数据库分离
- **分页查询**: 大数据量分页处理

### 异步处理
- **消息队列**: 支付结果异步通知
- **批量处理**: 批量财务操作
- **定时任务**: 定期生成财务报表

## 🚨 故障处理

### 常见问题
1. **数据库连接**: 连接池重试和故障转移
2. **支付超时**: 支付超时处理和重试
3. **回调失败**: 支付回调重试机制
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **支付查询**: 降级到基础数据
- **统计服务**: 使用缓存数据
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 数据安全
- **数据加密**: 敏感信息加密存储
- **访问控制**: 严格的权限控制
- **审计日志**: 完整的操作记录
- **数据备份**: 定期数据备份

### 支付安全
- **签名验证**: 支付回调签名验证
- **防重放**: 防重放攻击机制
- **限额控制**: 交易金额和频率限制
- **风控检测**: 异常交易检测

## 📚 开发指南

### 添加新支付方式
1. 在支付方式表中添加配置
2. 实现支付接口和回调处理
3. 更新业务逻辑和API接口
4. 添加相应的测试用例

### 扩展财务功能
1. 添加新的财务统计维度
2. 更新报表生成逻辑
3. 添加相应的API接口
4. 更新文档和测试

## 📞 联系方式

- **服务负责人**: Payment Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 支付服务是系统的核心金融服务，涉及资金安全，请确保在生产环境中使用高可用的数据库和缓存配置，并实现完整的安全防护和审计日志。
