# 家教平台微服务架构设计

## 总体架构概述

家教平台采用微服务架构，按照业务领域和功能职责划分为多个独立的服务，每个服务负责特定的业务功能，服务间通过API进行通信。

## 微服务划分

### 1. 用户服务 (user-service) 🔒 核心自研
**职责：** 管理用户信息和用户生命周期
- 用户注册、登录、注销
- 用户信息管理（基本信息、头像、认证状态）
- 教师资质认证
- 用户角色管理（学生、教师、管理员）
- 用户状态管理

**数据库：** users, teacher_profiles, student_profiles

### 2. 认证服务 (auth-service) 🔄 可用Keycloak替换
**职责：** 统一身份认证和授权
- JWT token生成和验证
- 用户登录认证
- 权限控制
- 第三方登录集成（微信、QQ等）
- 会话管理

**数据库：** auth_tokens, login_logs

### 3. 课程服务 (course-service) 🔒 核心自研
**职责：** 课程信息管理
- 课程创建、编辑、删除
- 课程分类管理
- 课程搜索和推荐
- 课程时间安排
- 课程状态管理

**数据库：** courses, course_categories, course_schedules

### 4. 订单服务 (order-service) 🔒 核心自研
**职责：** 订单生命周期管理
- 订单创建和管理
- 订单状态跟踪
- 退款申请处理
- 订单统计
- 课时管理

**数据库：** orders, order_items, refunds

### 5. 支付服务 (payment-service) 🔒 核心自研
**职责：** 支付流程处理
- 多渠道支付集成（微信支付、支付宝等）
- 支付状态管理
- 退款处理
- 支付记录
- 财务对账

**数据库：** payments, payment_records

### 6. 匹配服务 (matching-service) 🔒 核心自研
**职责：** 学生和教师匹配
- 智能推荐算法
- 地理位置匹配
- 时间安排匹配
- 科目匹配
- 个性化推荐

**数据库：** matching_preferences, recommendations

### 7. 消息服务 (message-service) 🔄 可用RocketChat/Matrix替换
**职责：** 即时通讯功能
- 实时聊天
- 消息推送
- 历史消息管理
- 群组管理
- 消息通知

**数据库：** messages, chat_rooms, message_read_status

### 8. 评价服务 (review-service) 🔒 核心自研
**职责：** 评价和反馈系统
- 课程评价
- 教师评价
- 评价统计
- 信誉度计算
- 举报处理

**数据库：** reviews, ratings, reports

### 9. 直播服务 (live-service) 🔄 可用Jitsi Meet/BigBlueButton替换
**职责：** 在线直播教学
- 直播间管理
- 音视频传输
- 直播录制
- 白板功能
- 直播统计

**数据库：** live_rooms, live_records

## 基础设施服务

### 1. 文件服务 (file-service) ✅ 可用MinIO完全替换
**职责：** 文件存储和管理
- 文件上传下载
- 图片处理
- 视频处理
- 文件权限控制

### 2. 通知服务 (notification-service) ✅ 可用Apprise完全替换
**职责：** 消息通知
- 短信通知
- 邮件通知
- 推送通知
- 通知模板管理

### 3. 日志服务 (log-service) ✅ 可用ELK Stack完全替换
**职责：** 日志收集和分析
- 业务日志收集
- 错误日志分析
- 用户行为追踪

### 4. 监控服务 (monitor-service) ✅ 可用Prometheus+Grafana完全替换
**职责：** 系统监控
- 服务健康检查
- 性能监控
- 告警通知

## 数据库设计原则

1. **数据库分离：** 每个微服务拥有独立的数据库
2. **避免跨服务连接：** 不使用嵌套查询和跨库关联
3. **数据一致性：** 通过事件驱动和补偿机制保证最终一致性
4. **读写分离：** 针对高并发场景实现读写分离

## 服务间通信

1. **同步通信：** REST API (HTTP/HTTPS)
2. **异步通信：** 消息队列 (RabbitMQ/Kafka)
3. **数据同步：** 事件总线模式

## 技术栈建议

- **后端框架：** Spring Boot / Node.js
- **数据库：** MySQL 8.0+ / PostgreSQL
- **缓存：** Redis
- **消息队列：** RabbitMQ / Apache Kafka
- **服务注册发现：** Eureka / Consul
- **API网关：** Spring Cloud Gateway / Kong
- **容器化：** Docker + Kubernetes
- **监控：** Prometheus + Grafana

## 部署策略

1. **容器化部署：** 每个服务独立打包为Docker镜像
2. **服务编排：** 使用Kubernetes进行服务编排
3. **负载均衡：** 通过Service Mesh实现负载均衡
4. **自动扩缩容：** 基于CPU、内存使用率自动扩缩容

## 开发阶段建议

### 第一阶段：核心功能
- 用户服务
- 认证服务
- 课程服务
- 订单服务

### 第二阶段：增强功能
- 支付服务
- 匹配服务
- 消息服务

### 第三阶段：高级功能
- 评价服务
- 直播服务
- 完善基础设施服务

此架构设计遵循了微服务的最佳实践，确保每个服务职责单一、高内聚低耦合，便于独立开发、测试和部署。 