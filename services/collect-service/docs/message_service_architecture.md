# 消息服务架构文档

## 概述
消息服务是一个基于Go语言开发的微服务，用于支持用户之间的实时消息通信。该服务支持多人聊天室、两人私聊、消息已读回执、会话管理等功能。

## 核心功能

### 1. 多人聊天室
- 支持创建群聊
- 群聊成员管理（添加/移除成员）
- 群聊消息广播
- 群聊成员权限控制

### 2. 两人私聊
- 创建一对一私聊会话
- 私聊消息发送和接收
- 私聊会话管理

### 3. 消息管理
- 发送文本消息
- 获取历史消息
- 消息已读状态跟踪
- 消息删除功能

### 4. 会话管理
- 用户可删除聊天会话
- 删除会话后，删除者无法查看历史消息
- 其他成员仍可查看历史消息
- 会话列表查询

## 技术架构

### 分层架构
1. **Handler层** (`internal/handler/`)
   - HTTP请求处理
   - 路由注册
   - 参数验证
   - 响应封装

2. **Service层** (`internal/service/`)
   - 业务逻辑处理
   - 事务管理
   - 权限验证
   - 数据转换

3. **Repository层** (`internal/repository/`)
   - 数据库操作
   - 数据持久化
   - 查询优化

4. **Model层** (`internal/model/`)
   - 数据模型定义
   - 数据库表映射
   - 业务实体

### 数据模型

#### 核心实体
- **User**: 用户信息
- **Chat**: 聊天室/会话
- **collect**: 消息实体
- **ChatMember**: 聊天成员关系
- **collectReadReceipt**: 消息已读回执

#### 关系说明
- 一个用户可以参与多个聊天室
- 一个聊天室可以包含多个用户
- 一个聊天室可以有多条消息
- 一条消息只能属于一个聊天室
- 用户可以标记消息的已读状态

### API设计

#### RESTful接口
- `POST /api/v1/collects` - 发送消息
- `GET /api/v1/collects/chat/:chat_id` - 获取聊天消息
- `DELETE /api/v1/collects/:id` - 删除消息
- `POST /api/v1/collects/:id/read` - 标记已读

- `POST /api/v1/chats/private` - 创建私聊
- `POST /api/v1/chats/group` - 创建群聊
- `GET /api/v1/chats/:id` - 获取聊天详情
- `GET /api/v1/chats` - 获取用户聊天列表
- `DELETE /api/v1/chats/:id/session` - 删除会话

#### 会话删除逻辑
当用户删除一个聊天会话时：
1. 在`chat_members`表中标记该用户的`deleted_at`时间
2. 删除该用户对该聊天室所有消息的已读回执
3. 其他用户的聊天会话和历史消息不受影响
4. 用户重新加入聊天室后，可以查看从加入时间开始的新消息

### 数据库设计

#### 表结构
- `users` - 用户表
- `chats` - 聊天室表
- `collects` - 消息表
- `chat_members` - 聊天成员表
- `collect_read_receipts` - 消息已读回执表

#### 索引优化
- 消息表：chat_id + created_at 复合索引
- 聊天成员表：chat_id + user_id 复合索引
- 已读回执表：collect_id + user_id 复合索引

### 部署配置

#### 环境变量
- `DB_HOST` - 数据库主机
- `DB_PORT` - 数据库端口
- `DB_USER` - 数据库用户名
- `DB_PASSWORD` - 数据库密码
- `DB_NAME` - 数据库名称

#### 配置文件
- `configs/config.yaml` - 服务配置
- 支持本地开发、测试、生产环境配置

## 开发指南

### 项目结构
```
services/collect-service/
├── cmd/
│   ├── http/main.go          # HTTP服务入口
│   └── migrate/main.go       # 数据库迁移程序
├── internal/
│   ├── config/               # 配置管理
│   ├── di/                   # 依赖注入
│   ├── dto/                  # 数据传输对象
│   ├── handler/              # HTTP处理器
│   ├── middleware/           # 中间件
│   ├── model/                # 数据模型
│   ├── repository/           # 数据访问层
│   └── service/              # 业务逻辑层
├── migrations/               # 数据库迁移文件
├── configs/                  # 配置文件
└── docs/                     # 文档
```

### 开发规范
- 遵循RESTful API设计原则
- 使用GORM进行数据库操作
- 使用Gin框架处理HTTP请求
- 使用依赖注入管理组件生命周期
- 统一使用标准响应格式

### 测试建议
- 单元测试：Service层和Repository层
- 集成测试：API接口测试
- 性能测试：并发消息处理
- 安全测试：权限验证和SQL注入防护