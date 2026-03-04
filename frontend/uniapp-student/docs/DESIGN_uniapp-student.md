# 项目设计文档 - Uniapp-Student 消息功能

## 1. 整体架构图

```mermaid
flowchart TD
    subgraph 前端层
        A[Messages.vue] --> B[消息中心组件]
        B --> C1[平台通知模块]
        B --> C2[聊天消息模块]
        C1 --> D1[通知列表]
        C1 --> D2[通知筛选]
        C1 --> D3[通知操作]
        C2 --> E1[聊天列表]
        C2 --> E2[消息区域]
        C2 --> E3[消息输入]
        E3 --> F1[文本消息]
        E3 --> F2[图片上传]
        E3 --> F3[文件上传]
    end

    subgraph API 层
        G[messageApi] --> H1[通知相关 API]
        G --> H2[聊天相关 API]
        G --> H3[上传相关 API]
    end

    subgraph 工具层
        I1[request 工具] --> I2[错误处理]
        I1 --> I3[轮询机制]
    end

    B --> G
    G --> I1
```

## 2. 分层设计和核心组件

### 2.1 前端层

#### 2.1.1 消息中心组件 (Messages.vue)
- **功能**: 消息中心主页面，包含平台通知和聊天消息标签页
- **核心逻辑**:
  - 标签页切换
  - 状态管理
  - 组件协调

#### 2.1.2 平台通知模块
- **通知列表**:
  - 显示通知列表
  - 支持分页加载
  - 显示未读状态

- **通知筛选**:
  - 按类型筛选
  - 按阅读状态筛选

- **通知操作**:
  - 标记已读
  - 删除消息
  - 批量操作

#### 2.1.3 聊天消息模块
- **聊天列表**:
  - 显示聊天会话列表
  - 显示未读消息计数
  - 支持搜索聊天

- **消息区域**:
  - 显示消息历史
  - 支持不同类型消息的展示
  - 滚动到底部

- **消息输入**:
  - 文本消息输入
  - 图片上传
  - 文件上传

### 2.2 API 层

#### 2.2.1 通知相关 API
- **getMessageList**: 获取通知列表
- **getMessageDetail**: 获取通知详情
- **markAsRead**: 标记通知为已读
- **markAllAsRead**: 标记所有通知为已读
- **deleteMessage**: 删除通知
- **batchDeleteMessages**: 批量删除通知
- **getTotalUnreadCount**: 获取未读通知数量

#### 2.2.2 聊天相关 API
- **getUserChats**: 获取聊天列表
- **getChatMessages**: 获取聊天消息
- **sendMessage**: 发送消息
- **createPrivateChat**: 创建私聊
- **deleteChatSession**: 删除聊天会话

#### 2.2.3 上传相关 API
- **uploadImage**: 上传图片
- **uploadFile**: 上传文件

### 2.3 工具层

#### 2.3.1 request 工具
- **功能**: 封装 Axios 请求，处理通用逻辑
- **核心逻辑**:
  - 请求拦截器
  - 响应拦截器
  - 错误处理

#### 2.3.2 错误处理
- **功能**: 统一处理错误，显示错误提示
- **核心逻辑**:
  - 网络错误处理
  - 服务器错误处理
  - 业务错误处理

#### 2.3.3 轮询机制
- **功能**: 定期获取最新消息
- **核心逻辑**:
  - 定时器管理
  - 轮询频率控制
  - 性能优化

## 3. 模块依赖关系图

```mermaid
graph LR
    A[Messages.vue] --> B[messageApi]
    A --> C[ElMessage]
    B --> D[request]
    A --> E[轮询工具]
    A --> F[上传工具]
    E --> B
    F --> B
```

## 4. 接口契约定义

### 4.1 通知相关接口

#### 4.1.1 获取通知列表
- **接口**: `/api/v1/notifications`
- **方法**: GET
- **参数**:
  - `page`: 页码
  - `pageSize`: 每页数量
  - `type`: 通知类型
  - `is_read`: 是否已读
- **响应**:
  ```typescript
  interface ListResponse<T> {
    list: T[]
    total: number
    page: number
    page_size: number
  }
  ```

#### 4.1.2 标记通知为已读
- **接口**: `/api/v1/notifications/{id}/read`
- **方法**: POST
- **响应**:
  ```typescript
  interface ApiResponse<T> {
    code: number
    message?: string
    data: T
  }
  ```

### 4.2 聊天相关接口

#### 4.2.1 获取聊天列表
- **接口**: `/api/v1/chats`
- **方法**: GET
- **响应**:
  ```typescript
  interface ChatListResponse {
    chats: Chat[]
    page: number
    pageSize: number
    total: number
  }
  ```

#### 4.2.2 发送消息
- **接口**: `/api/v1/chats/{chat_id}/messages`
- **方法**: POST
- **参数**:
  - `content`: 消息内容
  - `type`: 消息类型
- **响应**:
  ```typescript
  interface ApiResponse<T> {
    code: number
    message?: string
    data: T
  }
  ```

### 4.3 上传相关接口

#### 4.3.1 上传图片
- **接口**: `/api/v1/upload/image`
- **方法**: POST
- **参数**: `file` (FormData)
- **响应**:
  ```typescript
  interface UploadResponse {
    url: string
    filename: string
  }
  ```

#### 4.3.2 上传文件
- **接口**: `/api/v1/upload/file`
- **方法**: POST
- **参数**: `file` (FormData)
- **响应**:
  ```typescript
  interface UploadResponse {
    url: string
    filename: string
    size: number
  }
  ```

## 5. 数据流向图

### 5.1 平台通知数据流

```mermaid
sequenceDiagram
    participant User as 用户
    participant Messages as 消息中心
    participant API as messageApi
    participant Server as 服务器

    User->>Messages: 访问消息中心
    Messages->>API: getMessageList()
    API->>Server: GET /api/v1/notifications
    Server-->>API: 返回通知列表
    API-->>Messages: 响应数据
    Messages->>Messages: 渲染通知列表

    User->>Messages: 标记通知为已读
    Messages->>API: markAsRead(messageId)
    API->>Server: POST /api/v1/notifications/{id}/read
    Server-->>API: 返回成功
    API-->>Messages: 响应数据
    Messages->>Messages: 更新通知状态
```

### 5.2 聊天消息数据流

```mermaid
sequenceDiagram
    participant User as 用户
    participant Messages as 消息中心
    participant API as messageApi
    participant Server as 服务器

    User->>Messages: 访问聊天标签页
    Messages->>API: getUserChats()
    API->>Server: GET /api/v1/chats
    Server-->>API: 返回聊天列表
    API-->>Messages: 响应数据
    Messages->>Messages: 渲染聊天列表

    User->>Messages: 选择聊天
    Messages->>API: getChatMessages(chatId)
    API->>Server: GET /api/v1/chats/{chat_id}/messages
    Server-->>API: 返回消息列表
    API-->>Messages: 响应数据
    Messages->>Messages: 渲染消息列表

    User->>Messages: 发送文本消息
    Messages->>API: sendMessage(data)
    API->>Server: POST /api/v1/chats/{chat_id}/messages
    Server-->>API: 返回成功
    API-->>Messages: 响应数据
    Messages->>Messages: 更新消息列表

    User->>Messages: 上传图片
    Messages->>API: uploadImage(file)
    API->>Server: POST /api/v1/upload/image
    Server-->>API: 返回图片 URL
    API-->>Messages: 响应数据
    Messages->>API: sendMessage({ content: imageUrl, type: 'image' })
    API->>Server: POST /api/v1/chats/{chat_id}/messages
    Server-->>API: 返回成功
    API-->>Messages: 响应数据
    Messages->>Messages: 更新消息列表
```

### 5.3 消息轮询数据流

```mermaid
sequenceDiagram
    participant Messages as 消息中心
    participant API as messageApi
    participant Server as 服务器

    Messages->>Messages: 启动轮询定时器
    loop 每 30 秒
        Messages->>API: getChatMessages(chatId)
        API->>Server: GET /api/v1/chats/{chat_id}/messages
        Server-->>API: 返回消息列表
        API-->>Messages: 响应数据
        Messages->>Messages: 对比消息列表
        Messages->>Messages: 更新新增消息
        Messages->>Messages: 更新未读计数
    end
```

## 6. 异常处理策略

### 6.1 网络错误
- **表现**: 网络连接失败，无法发送请求
- **处理策略**:
  - 显示网络错误提示
  - 提供重试按钮
  - 记录错误日志

### 6.2 服务器错误
- **表现**: 服务器返回 500 错误
- **处理策略**:
  - 显示服务器错误提示
  - 建议用户稍后重试
  - 记录错误日志

### 6.3 业务错误
- **表现**: 服务器返回 400 错误，包含具体错误信息
- **处理策略**:
  - 显示具体的业务错误提示
  - 提供相应的解决方案
  - 记录错误日志

### 6.4 上传错误
- **表现**: 文件上传失败
- **处理策略**:
  - 显示上传失败提示
  - 提供重试按钮
  - 限制文件大小和类型
  - 记录错误日志

### 6.5 轮询错误
- **表现**: 轮询请求失败
- **处理策略**:
  - 静默处理错误，不影响用户体验
  - 记录错误日志
  - 继续轮询，不中断

## 7. 设计原则

### 7.1 组件化设计
- **原则**: 将功能拆分为独立的组件，提高代码复用性和可维护性
- **应用**: 将消息中心拆分为平台通知和聊天消息两个主要模块，每个模块又拆分为更小的功能组件

### 7.2 响应式设计
- **原则**: 确保在不同设备上都能正常显示和操作
- **应用**: 使用 CSS 媒体查询和弹性布局，适配不同屏幕尺寸

### 7.3 性能优化
- **原则**: 优化代码性能，提高用户体验
- **应用**:
  - 实现智能轮询，仅在需要时进行轮询
  - 分页加载数据，避免一次性加载过多数据
  - 图片懒加载，提高页面加载速度

### 7.4 安全性
- **原则**: 确保系统安全，防止恶意攻击
- **应用**:
  - 限制上传文件的类型和大小
  - 对上传文件进行前端验证
  - 遵循安全的 API 调用方式

### 7.5 可维护性
- **原则**: 编写清晰、易理解的代码，便于维护和扩展
- **应用**:
  - 使用 TypeScript 类型定义，提高代码可读性
  - 模块化设计，分离关注点
  - 完善的注释和文档