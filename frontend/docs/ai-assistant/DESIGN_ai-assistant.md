# AI助手项目设计文档

## 1. 整体架构图

```mermaid
graph TB
    subgraph 前端应用
        A[AIAssistant.vue<br/>主页面] --> B[UserTypeSelector.vue<br/>用户类型选择]
        A --> C[ChatMessage.vue<br/>消息显示]
        A --> D[MessageInput.vue<br/>消息输入]
        A --> E[aiAssistant Store<br/>状态管理]
        E --> F[ai.ts API Service<br/>API服务]
    end
    
    subgraph 后端服务
        G[AI Agent Talent Spotter<br/>后端服务]
    end
    
    F -->|HTTP请求| G
    G -->|HTTP响应| F
    
    subgraph 数据存储
        H[(会话数据)]
        I[(消息历史)]
    end
    
    G --> H
    G --> I
```

## 2. 分层设计

### 2.1 视图层 (View Layer)
- **AIAssistant.vue**：AI助手主页面，负责整体布局和组件协调
- **ChatMessage.vue**：消息显示组件，负责展示单条消息
- **MessageInput.vue**：消息输入组件，负责用户输入和消息发送
- **UserTypeSelector.vue**：用户类型选择组件，负责切换用户角色

### 2.2 状态管理层 (State Management Layer)
- **aiAssistant Store**：Pinia状态管理模块
  - 会话状态管理
  - 消息状态管理
  - 用户类型管理
  - 加载状态管理

### 2.3 服务层 (Service Layer)
- **ai.ts API Service**：AI服务模块
  - 创建会话
  - 获取会话历史
  - 发送消息

### 2.4 数据层 (Data Layer)
- 后端API接口
- 会话数据存储
- 消息历史存储

## 3. 核心组件

### 3.1 AIAssistant.vue
**职责**：
- 整体页面布局
- 组件协调和事件处理
- 消息列表滚动管理
- 错误处理和用户反馈

**关键方法**：
- `handleUserTypeChange`：处理用户类型变化
- `handleSendMessage`：处理消息发送
- `handleRetryMessage`：处理消息重试
- `scrollToBottom`：滚动到消息列表底部

### 3.2 ChatMessage.vue
**职责**：
- 显示单条消息内容
- 显示消息发送状态
- 提供消息重试功能

**Props**：
- `message`：消息对象
- `isUser`：是否为用户消息

**Events**：
- `retry`：重试发送消息

### 3.3 MessageInput.vue
**职责**：
- 提供消息输入框
- 处理消息发送事件
- 支持快捷键（Enter发送，Shift+Enter换行）

**Props**：
- `placeholder`：输入框占位符
- `isLoading`：是否正在加载

**Events**：
- `message-send`：发送消息事件

### 3.4 UserTypeSelector.vue
**职责**：
- 提供用户类型选择
- 处理用户类型变化事件

**Props**：
- `currentType`：当前用户类型

**Events**：
- `type-changed`：用户类型变化事件

## 4. 模块依赖关系图

```mermaid
graph LR
    A[AIAssistant.vue] --> B[ChatMessage.vue]
    A --> C[MessageInput.vue]
    A --> D[UserTypeSelector.vue]
    A --> E[aiAssistant Store]
    E --> F[ai.ts API Service]
    
    B -.-> G[@element-plus/icons-vue]
    C -.-> H[Element Plus]
    D -.-> H
    A -.-> H
```

## 5. 接口契约定义

### 5.1 API接口

#### 创建会话
```typescript
POST /ha/v1/ai/session
Request: {
  name?: string;
  model?: string;
}
Response: {
  code: number;
  message: string;
  data: {
    session_id: string;
    name?: string;
    model?: string;
    created_at: string;
  };
}
```

#### 获取会话历史
```typescript
GET /ha/v1/ai/session/:session_id
Response: {
  code: number;
  message: string;
  data: {
    session_id: string;
    name?: string;
    messages: {
      role: 'user' | 'assistant';
      content: string;
      timestamp: string;
    }[];
  };
}
```

#### 发送消息
```typescript
POST /ha/v1/ai/chat
Request: {
  session_id: string;
  message: string;
}
Response: {
  code: number;
  message: string;
  data: {
    session_id: string;
    response: string;
    timestamp: string;
  };
}
```

### 5.2 组件接口

#### ChatMessage组件
```typescript
Props: {
  message: Message;
  isUser: boolean;
}
Events: {
  retry: (messageId: string) => void;
}
```

#### MessageInput组件
```typescript
Props: {
  placeholder?: string;
  isLoading?: boolean;
}
Events: {
  'message-send': (message: string) => void;
}
```

#### UserTypeSelector组件
```typescript
Props: {
  currentType: 'student' | 'teacher';
}
Events: {
  'type-changed': (type: 'student' | 'teacher') => void;
}
```

## 6. 数据流向图

```mermaid
sequenceDiagram
    participant User
    participant AIAssistant
    participant Store
    participant API
    participant Backend

    User->>AIAssistant: 选择用户类型
    AIAssistant->>Store: setUserType()
    Store->>API: createSession()
    API->>Backend: POST /ai/session
    Backend-->>API: session_id
    API-->>Store: session_id
    Store-->>AIAssistant: 会话创建成功

    User->>AIAssistant: 发送消息
    AIAssistant->>Store: sendMessage()
    Store->>Store: 添加用户消息(sending)
    Store->>API: sendMessage()
    API->>Backend: POST /ai/chat
    Backend-->>API: AI回复
    API-->>Store: 更新用户消息(sent)
    Store->>Store: 添加AI消息
    Store-->>AIAssistant: 消息发送成功
```

## 7. 异常处理策略

### 7.1 网络错误
- 使用Axios拦截器统一处理HTTP错误
- 显示友好的错误提示
- 提供重试机制

### 7.2 API错误
- 根据错误码显示相应的错误信息
- 对于临时性错误，自动重试
- 对于永久性错误，提示用户检查输入

### 7.3 消息发送失败
- 标记消息状态为"failed"
- 提供重新发送按钮
- 记录错误日志

### 7.4 会话创建失败
- 提示用户会话创建失败
- 提供重试按钮
- 记录错误日志

## 8. 性能优化

### 8.1 组件优化
- 使用`<script setup>`语法，减少运行时开销
- 合理使用`computed`缓存计算结果
- 使用`watch`精准监听数据变化

### 8.2 状态管理优化
- 避免不必要的状态更新
- 使用响应式API减少重复渲染
- 及时清理不再使用的监听器

### 8.3 网络请求优化
- 使用Axios拦截器统一处理请求
- 设置合理的超时时间
- 实现请求取消机制

## 9. 安全性考虑

### 9.1 输入验证
- 对用户输入进行验证和过滤
- 防止XSS攻击
- 限制消息长度

### 9.2 数据安全
- 不在客户端存储敏感信息
- 使用HTTPS进行通信
- 合理设置CORS策略

## 10. 可扩展性设计

### 10.1 组件扩展
- 通过props提供足够的配置选项
- 通过slots提供扩展点
- 支持自定义样式

### 10.2 功能扩展
- 预留多会话管理接口
- 预留消息导出功能
- 预留AI模型切换功能