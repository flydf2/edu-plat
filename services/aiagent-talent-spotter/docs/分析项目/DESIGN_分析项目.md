# 项目分析与接口功能总结 - DESIGN 文档

## 1. 整体架构图

```mermaid
flowchart TD
    Client[客户端] --> API[API 层]
    API --> Controller[控制器层]
    Controller --> Service[服务层]
    Service --> Store[数据存储层]
    Store --> DB[(数据库)]
    Store --> Cache[(缓存)]
    Service --> AI[AI 服务]
    API --> WebSocket[WebSocket 服务]
    WebSocket --> AI
```

## 2. 分层设计和核心组件

### 2.1 分层设计
- **API 层**：处理 HTTP 请求和响应，路由管理
- **控制器层**：处理业务逻辑，调用服务层
- **服务层**：实现核心业务逻辑
- **数据存储层**：处理数据持久化和缓存
- **AI 服务**：处理 AI 对话逻辑
- **WebSocket 服务**：处理实时通信

### 2.2 核心组件
- **Hertz 框架**：HTTP 服务框架
- **WebSocket**：实时通信
- **数据库**：数据持久化
- **缓存**：提高性能
- **AI 模型**：提供智能对话能力

## 3. 模块依赖关系图

```mermaid
graph TD
    Main[main.go] --> Config[配置模块]
    Main --> Store[存储模块]
    Main --> ApiServer[API 服务器]
    ApiServer --> Router[路由模块]
    Router --> Controller[控制器模块]
    Controller --> Service[服务模块]
    Service --> Store
    Service --> AI[AI 服务]
    Controller --> WebSocket[WebSocket 控制器]
    WebSocket --> Service
```

## 4. 接口契约定义

### 4.1 基础接口
| 接口路径 | 方法 | 功能描述 |
|---------|------|----------|
| `/ha/v1/ping` | GET | 健康检查 |
| `/ha/v1/init/step` | GET | 获取初始化状态步骤 |
| `/ha/v1/login-type` | GET | 获取登录方式 |
| `/ha/v1/version` | GET | 获取版本信息 |

### 4.2 用户接口
| 接口路径 | 方法 | 功能描述 |
|---------|------|----------|
| `/ha/v1/logout` | POST | 用户登出 |
| `/ha/v1/user/login` | POST | 用户登录 |
| `/ha/v1/user/register` | POST | 用户注册 |

### 4.3 AI 接口
| 接口路径 | 方法 | 功能描述 |
|---------|------|----------|
| `/ha/v1/ai/session` | POST | 创建会话 |
| `/ha/v1/ai/session/:session_id` | GET | 获取会话历史 |
| `/ha/v1/ai/chat` | POST | AI 对话 |
| `/ha/v1/ai/ws` | GET | WebSocket 连接 |

## 5. 数据流向图

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant API as API 层
    participant Controller as 控制器层
    participant Service as 服务层
    participant Store as 存储层
    participant AI as AI 服务

    Client->>API: 发送请求
    API->>Controller: 路由请求
    Controller->>Service: 调用服务
    Service->>Store: 读写数据
    Service->>AI: 调用 AI 服务
    AI-->>Service: 返回 AI 结果
    Store-->>Service: 返回数据
    Service-->>Controller: 返回结果
    Controller-->>API: 处理响应
    API-->>Client: 返回响应
```

## 6. 异常处理策略

### 6.1 错误处理机制
- **统一错误码**：所有错误转换为可观测的错误码
- **错误日志**：详细记录错误信息
- **错误响应**：统一的错误响应格式

### 6.2 异常处理流程
1. 捕获错误
2. 转换为错误码
3. 记录错误日志
4. 返回错误响应

### 6.3 边界情况处理
- **参数校验**：请求参数校验
- **权限验证**：用户权限验证
- **资源不存在**：资源不存在时的处理
- **服务不可用**：服务不可用时的处理