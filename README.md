# 家教平台微服务项目 (service-edt-plat)

## 📋 设计概述

### 🏗️ 微服务架构图
通过架构图展示了整个系统的微服务划分和相互关系，包括：
- **用户端：** 学生端、教师端、管理后台
- **API网关：** 统一入口、认证、限流
- **9个核心业务微服务**
- **4个基础设施服务**
- **数据层：** 独立数据库设计

### 🚀 核心微服务划分

1. **用户服务 (user-service)** - 用户信息管理 已完成
2. **认证服务 (auth-service)** - 身份认证和授权
3. **课程服务 (course-service)** - 课程信息管理
4. **订单服务 (order-service)** - 订单生命周期管理
5. **支付服务 (payment-service)** - 支付流程处理
6. **匹配服务 (matching-service)** - 学生教师智能匹配
7. **消息服务 (message-service)** - 即时通讯功能
8. **评价服务 (review-service)** - 评价反馈系统
9. **直播服务 (live-service)** - 在线直播教学

### 🗄️ 数据库设计特点

- **独立数据库：** 每个微服务拥有独立数据库
- **避免嵌套查询：** 严格遵循设计要求，不使用复杂嵌套查询
- **数据一致性：** 通过事件驱动保证最终一致性
- **索引优化：** 为常用查询字段建立合适索引

### 📁 项目结构建议

- **services/：** 各微服务代码
- **shared/：** 共享组件和工具类
- **infrastructure/：** 基础设施配置
- **frontend/：** 前端应用（学生端、教师端、管理后台）
- **docs/：** 项目文档

### 🎯 开发建议

**第一阶段（核心功能）：**
- 用户服务、认证服务、课程服务、订单服务

**第二阶段（增强功能）：**
- 支付服务、匹配服务、消息服务

**第三阶段（高级功能）：**
- 评价服务、直播服务、完善基础设施

## 📖 项目介绍

家教平台是一个基于微服务架构的在线教育平台，连接学生和教师，提供一对一或小班制的个性化教学服务。

### 🌟 核心功能

- **用户管理：** 学生和教师注册、认证、个人信息管理
- **课程管理：** 课程发布、搜索、预约、安排
- **智能匹配：** 基于位置、科目、时间的智能师生匹配
- **订单支付：** 完整的订单流程和多种支付方式
- **即时通讯：** 师生实时聊天和消息推送
- **在线直播：** 支持在线直播教学和录像回放
- **评价反馈：** 课程和教师评价系统

### 🛠️ 技术栈

**后端技术：**
- Go 1.21+ + Gin/Echo 框架 + gRPC
- Kong/Traefik (API网关)
- MySQL 8.0 (主数据库)
- Redis 6.x (缓存)
- RabbitMQ (消息队列)
- Docker + Kubernetes (容器化部署)

**前端技术：**
- React 18 / Vue 3
- TypeScript
- Ant Design / Element Plus
- WebSocket (实时通讯)

**基础设施：**
- Nginx (负载均衡)
- Prometheus + Grafana (监控)
- ELK Stack (日志)

### 🚀 快速开始

#### 环境要求
- Go 1.21+
- Docker & Docker Compose
- Node.js 16+
- MySQL 8.0+

#### 本地开发环境搭建

1. **克隆项目**
```bash
git clone https://github.com/your-org/service-edt-plat.git
cd service-edt-plat
```

2. **启动基础设施**
```bash
docker-compose up -d
```

3. **构建并启动微服务**
```bash
# 构建所有服务
make build-all

# 启动核心服务
make deploy-dev
```

4. **启动前端应用**
```bash
# 学生端
cd frontend/student-app
npm install && npm start

# 教师端
cd frontend/teacher-app
npm install && npm start

# 管理后台
cd frontend/admin-portal
npm install && npm start
```

### 📚 文档

- [微服务架构设计](docs/microservices-architecture.md)
- [API接口文档](docs/api-design.md)
- [数据库设计](docs/database-design.md)
- [项目结构说明](docs/project-structure.md)
- [Go语言技术栈](docs/golang-tech-stack.md)
- [gRPC集成指南](docs/grpc-integration.md)
- [开源服务替换方案](docs/open-source-alternatives.md)

### 🏃‍♂️ 开发指南

#### 代码规范
- 遵循Go官方代码规范和最佳实践
- 使用gofmt进行代码格式化
- 提交前必须通过单元测试和golint检查

#### 分支管理
- `main` - 主分支，用于生产环境
- `develop` - 开发分支，用于集成测试
- `feature/*` - 功能分支
- `hotfix/*` - 热修复分支

#### 提交规范
```
<type>(<scope>): <subject>

type: feat|fix|docs|style|refactor|test|chore
scope: 影响的模块或组件
subject: 简短描述
```

### 🔧 部署

#### 开发环境
```bash
docker-compose -f docker-compose.dev.yml up
```

#### 生产环境
```bash
kubectl apply -f infrastructure/kubernetes/
```

### 📊 监控

- **应用监控：** http://localhost:3000 (Grafana)
- **服务发现：** http://localhost:8761 (Eureka)
- **API文档：** http://localhost:8080/swagger-ui.html

### 🤝 贡献指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交修改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

### 📄 许可证

该项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件

### 👥 团队

- **架构师：** 负责整体架构设计
- **后端开发：** 微服务开发和API设计
- **前端开发：** 用户界面和交互设计
- **运维工程师：** 基础设施和部署

### 📞 联系我们

如有问题或建议，请通过以下方式联系：

- 📧 Email: team@edt-platform.com
- 💬 微信群: 扫描二维码加入开发交流群
- 🐛 Bug反馈: [GitHub Issues](https://github.com/your-org/service-edt-plat/issues)

---

⭐ 如果这个项目对您有帮助，请给我们一个星标！ 