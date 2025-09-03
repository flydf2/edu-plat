# 追踪服务 (Trace Service)

## 📖 服务简介

追踪服务是家教平台微服务系统的可观测性核心组件，负责分布式链路追踪、性能监控、日志聚合等核心功能。该服务基于OpenTelemetry标准，为整个微服务系统提供完整的可观测性解决方案。

## 🏗️ 服务架构

### 整体架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   微服务层       │    │   追踪服务层     │    │   存储层        │
│                 │    │                 │    │                 │
│  Auth Service  │◄──►│  Trace Service  │◄──►│  Jaeger + ES    │
│  User Service  │    │                 │    │                 │
│  Course Service│    │  Trace Mgmt     │    │  Trace Data     │
│                 │    │  Metrics Mgmt   │    │  Metrics Data   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 核心组件
- **链路追踪**: 分布式请求链路追踪、性能分析
- **指标监控**: 系统指标、业务指标、自定义指标
- **日志聚合**: 结构化日志收集、分析和查询
- **告警管理**: 异常检测、告警规则、通知机制

## 🚀 技术栈

### 后端技术栈
- **语言**: Go 1.23.0+
- **Web框架**: Gin v1.10.1 (HTTP服务)
- **追踪标准**: OpenTelemetry v1.0+
- **追踪后端**: Jaeger v1.0+
- **指标存储**: Prometheus v2.0+
- **日志存储**: Elasticsearch v8.0+
- **配置管理**: Viper v1.20.1
- **日志**: Zap v1.27.0

### 追踪特性
- **自动埋点**: 自动生成追踪数据
- **采样策略**: 智能采样和降采样
- **上下文传播**: 跨服务上下文传递
- **性能分析**: 详细的性能指标分析

### 通信协议
- **HTTP**: RESTful API接口
- **gRPC**: 微服务间通信
- **OTLP**: OpenTelemetry协议
- **Protocol Buffers**: 数据序列化

## 🔧 核心功能

### 1. 链路追踪
- **请求追踪**: 完整的请求链路追踪
- **性能分析**: 各服务节点性能分析
- **依赖分析**: 服务间依赖关系分析
- **异常定位**: 快速定位异常节点

### 2. 指标监控
- **系统指标**: CPU、内存、磁盘、网络
- **应用指标**: 响应时间、吞吐量、错误率
- **业务指标**: 用户活跃度、订单量、支付成功率
- **自定义指标**: 业务相关的自定义指标

### 3. 日志聚合
- **日志收集**: 结构化日志收集和解析
- **日志查询**: 全文搜索和条件查询
- **日志分析**: 日志模式分析和异常检测
- **日志存储**: 高效的日志存储和压缩

### 4. 告警管理
- **异常检测**: 基于规则的异常检测
- **告警规则**: 灵活的告警规则配置
- **通知机制**: 多渠道告警通知
- **告警聚合**: 智能告警聚合和去重

## 📁 项目结构

```
trace-service/
├── 📁 cmd/                    # 服务入口
│   └── main.go               # 主程序入口
├── 📁 internal/               # 内部包
│   ├── 📁 handler/           # HTTP处理器
│   ├── 📁 middleware/        # 中间件
│   ├── 📁 model/             # 数据模型
│   ├── 📁 repository/        # 数据访问层
│   ├── 📁 service/           # 业务逻辑层
│   ├── 📁 dto/               # 数据传输对象
│   ├── 📁 tracer/            # 追踪器
│   └── 📁 utils/             # 工具函数
├── 📁 pkg/                    # 公共包
│   ├── 📁 config/            # 配置管理
│   ├── 📁 database/          # 数据库连接
│   ├── 📁 logger/            # 日志工具
│   ├── 📁 tracer/            # 追踪工具
│   └── 📁 metrics/           # 指标工具
├── 📁 configs/                # 配置文件
│   └── config.yaml           # 服务配置
├── 📁 test/                   # 测试文件
├── 📁 docs/                   # 文档
├── go.mod                     # Go模块文件
└── README.md                  # 服务说明
```

## 🚀 快速开始

### 环境要求
- **Go**: 1.23.0+
- **Jaeger**: 1.0+ (可选)
- **Prometheus**: 2.0+ (可选)
- **Elasticsearch**: 8.0+ (可选)

### 1. 安装依赖
```bash
cd services/trace-service
go mod download
```

### 2. 配置环境
```yaml
# configs/config.yaml
server:
  port: 8097
  mode: debug

tracing:
  # Jaeger配置
  jaeger:
    enabled: true
    endpoint: "http://localhost:14268/api/traces"
    service_name: "trace-service"
  
  # 采样配置
  sampling:
    type: "probabilistic"
    param: 0.1
  
  # 追踪配置
  trace:
    max_attributes: 32
    max_events: 128
    max_links: 32

metrics:
  # Prometheus配置
  prometheus:
    enabled: true
    path: "/metrics"
    port: 9090
  
  # 指标配置
  collection:
    interval: 15s
    timeout: 10s

logging:
  # Elasticsearch配置
  elasticsearch:
    enabled: true
    endpoint: "http://localhost:9200"
    index: "logs"
  
  # 日志配置
  collection:
    batch_size: 100
    flush_interval: 5s
```

### 3. 启动服务
```bash
# 开发模式
go run cmd/main.go

# 生产模式
go build -o bin/trace-service cmd/main.go
./bin/trace-service
```

### 4. 健康检查
```bash
curl http://localhost:8097/health
```

## 📚 API接口

### 追踪管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/traces` | 获取追踪列表 |
| `GET` | `/api/v1/traces/:id` | 获取追踪详情 |
| `GET` | `/api/v1/traces/search` | 搜索追踪 |
| `GET` | `/api/v1/traces/:id/spans` | 获取追踪跨度 |
| `DELETE` | `/api/v1/traces/:id` | 删除追踪 |

### 指标管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/metrics` | 获取指标列表 |
| `GET` | `/api/v1/metrics/:name` | 获取指标详情 |
| `POST` | `/api/v1/metrics` | 创建自定义指标 |
| `PUT` | `/api/v1/metrics/:name` | 更新指标 |
| `DELETE` | `/api/v1/metrics/:name` | 删除指标 |

### 日志管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/logs` | 获取日志列表 |
| `GET` | `/api/v1/logs/search` | 搜索日志 |
| `GET` | `/api/v1/logs/aggregate` | 日志聚合分析 |
| `POST` | `/api/v1/logs/export` | 导出日志 |

### 告警管理接口
| 方法 | 路径 | 描述 |
|------|------|------|
| `GET` | `/api/v1/alerts` | 获取告警列表 |
| `GET` | `/api/v1/alerts/:id` | 获取告警详情 |
| `POST` | `/api/v1/alerts` | 创建告警规则 |
| `PUT` | `/api/v1/alerts/:id` | 更新告警规则 |
| `DELETE` | `/api/v1/alerts/:id` | 删除告警规则 |

## 🗄️ 数据存储

### 追踪数据
- **Jaeger**: 分布式追踪数据存储
- **采样策略**: 智能采样减少存储压力
- **数据保留**: 可配置的数据保留策略
- **压缩存储**: 高效的数据压缩算法

### 指标数据
- **Prometheus**: 时间序列指标数据
- **数据聚合**: 多维度数据聚合
- **长期存储**: 支持长期数据存储
- **查询优化**: 高效的指标查询

### 日志数据
- **Elasticsearch**: 分布式日志存储
- **索引优化**: 智能索引和分片
- **全文搜索**: 高效的日志搜索
- **数据生命周期**: 自动数据清理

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

### 性能测试
```bash
# 使用wrk进行压力测试
wrk -t12 -c400 -d30s "http://localhost:8097/api/v1/traces"
```

## 📊 监控与日志

### 日志配置
- **结构化日志**: JSON格式输出
- **日志级别**: DEBUG, INFO, WARN, ERROR
- **日志轮转**: 按大小和时间轮转
- **分布式追踪**: 请求链路追踪

### 性能监控
- **响应时间**: API响应时间统计
- **追踪性能**: 追踪生成和处理性能
- **存储性能**: 数据存储和查询性能
- **资源使用**: CPU、内存、磁盘IO

## 🚀 部署

### Docker部署
```bash
# 构建镜像
docker build -t trace-service .

# 运行容器
docker run -d \
  --name trace-service \
  -p 8097:8097 \
  -e JAEGER_ENDPOINT=http://jaeger:14268 \
  trace-service
```

### Kubernetes部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: trace-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: trace-service
  template:
    metadata:
      labels:
        app: trace-service
    spec:
      containers:
      - name: trace-service
        image: trace-service:latest
        ports:
        - containerPort: 8097
```

## 🔧 配置说明

### 环境变量
| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `JAEGER_ENDPOINT` | http://localhost:14268 | Jaeger端点 |
| `PROMETHEUS_PORT` | 9090 | Prometheus端口 |
| `ES_ENDPOINT` | http://localhost:9200 | Elasticsearch端点 |
| `SERVER_PORT` | 8097 | 服务端口 |
| `TRACE_SAMPLING` | 0.1 | 追踪采样率 |

### 配置文件优先级
1. 环境变量
2. 配置文件
3. 默认值

## 🤝 服务集成

### 依赖服务
- **Jaeger**: 分布式追踪后端
- **Prometheus**: 指标存储后端
- **Elasticsearch**: 日志存储后端
- **所有微服务**: 追踪数据源

### 被依赖服务
- **所有微服务**: 提供追踪和监控能力
- **运维系统**: 系统监控和告警
- **开发团队**: 性能分析和调试

## 📈 性能优化

### 追踪优化
- **智能采样**: 根据请求类型和性能采样
- **异步处理**: 追踪数据异步处理
- **批量发送**: 批量发送追踪数据
- **缓存优化**: 追踪上下文缓存

### 存储优化
- **数据压缩**: 高效的数据压缩算法
- **索引优化**: 智能索引和分片策略
- **数据分片**: 按时间和类型分片
- **冷热分离**: 热数据和冷数据分离

### 查询优化
- **查询缓存**: 常用查询结果缓存
- **并行查询**: 多维度并行查询
- **预聚合**: 预计算常用聚合结果
- **查询优化**: 智能查询计划优化

## 🚨 故障处理

### 常见问题
1. **存储故障**: 降级到本地存储
2. **追踪丢失**: 采样率调整和重试
3. **性能下降**: 自动降采样和限流
4. **服务不可用**: 健康检查和自动重启

### 降级策略
- **追踪失败**: 降级到基础日志
- **存储故障**: 降级到本地存储
- **服务异常**: 返回503状态码

## 🔒 安全特性

### 数据安全
- **数据加密**: 敏感数据加密存储
- **访问控制**: 基于角色的数据访问
- **审计日志**: 完整的操作审计
- **数据脱敏**: 敏感信息自动脱敏

### 访问安全
- **认证授权**: 严格的访问认证
- **API限流**: 防止API滥用
- **IP白名单**: 支持IP地址白名单
- **安全头**: 安全相关的HTTP头

## 📚 开发指南

### 添加新指标
1. 定义指标类型和标签
2. 实现指标收集逻辑
3. 更新配置和文档
4. 添加相应的测试

### 扩展追踪功能
1. 添加新的追踪属性
2. 实现自定义采样策略
3. 更新追踪配置
4. 添加相应的测试

## 📞 联系方式

- **服务负责人**: Trace Service Team
- **技术支持**: support@edt-platform.com
- **问题反馈**: GitHub Issues

---

**注意**: 追踪服务是系统的可观测性核心，请确保在生产环境中使用高可用的存储配置，并合理配置采样率以平衡性能和存储成本。
