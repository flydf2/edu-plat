# AI助手前端项目架构设计文档

## 1. 整体架构

### 1.1 系统架构图

```mermaid
flowchart TD
    A[用户] -->|发送消息| B[AI助手前端]
    B -->|WebSocket| C[AI代理服务]
    B -->|HTTP| D[后端API]
    C -->|处理请求| E[Transform节点]
    E -->|生成提示词| F[ChatModel组件]
    F -->|调用AI模型| G[Ollama API]
    G -->|返回响应| F
    F -->|处理响应| C
    C -->|推送响应| B
    B -->|展示响应| A
```

### 1.2 核心组件

1. **AI助手前端**：负责用户界面和交互，包括消息展示、输入处理、用户类型管理等
2. **AI代理服务**：后端核心服务，处理用户请求，协调各个组件
3. **Transform节点**：将历史记录和记忆注入到提示词中
4. **ChatModel组件**：与AI模型交互，生成响应
5. **Ollama API**：AI模型服务，提供智能对话能力

## 2. 前端架构设计

### 2.1 分层设计

| 层 | 组件 | 职责 |
|------|------|------|
| 视图层 | AIAssistant.vue, ChatMessage.vue, MessageInput.vue, UserTypeSelector.vue | 展示界面，处理用户交互 |
| 业务逻辑层 | aiAssistant store | 管理状态，处理业务逻辑 |
| 服务层 | ai.ts, websocket.ts | API调用，WebSocket连接管理 |
| 工具层 | request.ts, utils.ts | 通用工具函数 |

### 2.2 模块依赖关系

```mermaid
graph TD
    A[AIAssistant.vue] --> B[ChatMessage.vue]
    A --> C[MessageInput.vue]
    A --> D[UserTypeSelector.vue]
    A --> E[aiAssistant store]
    E --> F[ai.ts]
    E --> G[websocket.ts]
    F --> H[request.ts]
    G --> I[WebSocket API]
```

### 2.3 核心组件设计

#### 2.3.1 AIAssistant.vue

- **功能**：AI助手主组件，协调其他组件
- **属性**：
  - `sessionId`：会话ID
  - `userType`：用户类型（学生/教师）
- **方法**：
  - `sendMessage()`：发送消息
  - `switchUserType()`：切换用户类型
  - `initWebSocket()`：初始化WebSocket连接
- **事件**：
  - `message-sent`：消息发送成功
  - `message-received`：消息接收成功
  - `connection-status-change`：连接状态变化

#### 2.3.2 ChatMessage.vue

- **功能**：消息展示组件
- **属性**：
  - `message`：消息对象
  - `isUser`：是否为用户消息
- **方法**：
  - `formatMessage()`：格式化消息内容
  - `renderMessage()`：渲染消息

#### 2.3.3 MessageInput.vue

- **功能**：消息输入组件
- **属性**：
  - `placeholder`：输入框占位符
- **方法**：
  - `sendMessage()`：发送消息
  - `handleKeyPress()`：处理键盘事件
- **事件**：
  - `message-send`：消息发送事件

#### 2.3.4 UserTypeSelector.vue

- **功能**：用户类型选择组件
- **属性**：
  - `currentType`：当前用户类型
- **方法**：
  - `switchType()`：切换用户类型
- **事件**：
  - `type-changed`：用户类型变更事件

### 2.4 状态管理设计

#### 2.4.1 aiAssistant store

- **状态**：
  - `messages`：对话历史消息数组
  - `userType`：用户类型（student/teacher）
  - `connectionStatus`：WebSocket连接状态（connected/disconnected/connecting）
  - `sessionId`：当前会话ID
  - `isLoading`：加载状态
- **动作**：
  - `sendMessage()`：发送消息
  - `receiveMessage()`：接收消息
  - `setUserType()`：设置用户类型
  - `initWebSocket()`：初始化WebSocket连接
  - `closeWebSocket()`：关闭WebSocket连接
  - `createSession()`：创建新会话
  - `getSessionHistory()`：获取会话历史

## 3. 接口设计

### 3.1 WebSocket接口

- **路径**：`ws://localhost:9681/ha/v1/ai/ws`
- **消息类型**：
  - **session**：创建新会话
    - 请求：`{ type: "session", data: { userType: "student" } }`
    - 响应：`{ type: "session", data: { sessionId: "..." } }`
  
  - **chat**：发送聊天消息
    - 请求：`{ type: "chat", data: { sessionId: "...", message: "..." } }`
    - 响应：`{ type: "chat", data: { message: "..." } }`
  
  - **error**：错误消息
    - 响应：`{ type: "error", data: { message: "..." } }`

### 3.2 HTTP接口

| 接口 | 方法 | 路径 | 功能 | 请求参数 | 响应数据 |
|------|------|------|------|----------|----------|
| 创建会话 | POST | /ha/v1/ai/session | 创建新会话 | `{ userType: "student" }` | `{ sessionId: "..." }` |
| 获取会话历史 | GET | /ha/v1/ai/session/:session_id | 获取会话历史 | N/A | `{ messages: [...] }` |
| 发送消息 | POST | /ha/v1/ai/chat | 发送消息 | `{ sessionId: "...", message: "..." }` | `{ message: "..." }` |

### 3.3 数据结构

#### 3.3.1 消息结构

```typescript
interface Message {
  id: string;
  content: string;
  sender: "user" | "ai";
  timestamp: number;
  userType?: "student" | "teacher";
}
```

#### 3.3.2 会话结构

```typescript
interface Session {
  id: string;
  userType: "student" | "teacher";
  createdAt: number;
  lastMessageAt: number;
}
```

## 4. 数据流向

### 4.1 消息发送流程

```mermaid
sequenceDiagram
    participant User as 用户
    participant AIAssistant as AI助手组件
    participant Store as aiAssistant store
    participant WebSocket as WebSocket服务
    participant Backend as 后端服务
    
    User->>AIAssistant: 输入消息
    AIAssistant->>Store: 调用sendMessage()
    Store->>WebSocket: 发送消息
    WebSocket->>Backend: 发送WebSocket消息
    Backend-->>WebSocket: 返回AI响应
    WebSocket->>Store: 触发receiveMessage()
    Store->>AIAssistant: 更新消息列表
    AIAssistant->>User: 展示AI响应
```

### 4.2 会话创建流程

```mermaid
sequenceDiagram
    participant User as 用户
    participant AIAssistant as AI助手组件
    participant Store as aiAssistant store
    participant API as HTTP API
    participant Backend as 后端服务
    
    User->>AIAssistant: 打开AI助手
    AIAssistant->>Store: 调用createSession()
    Store->>API: 发送创建会话请求
    API->>Backend: 处理请求
    Backend-->>API: 返回会话ID
    API->>Store: 保存会话ID
    Store->>AIAssistant: 更新会话状态
    AIAssistant->>User: 显示会话已创建
```

## 5. 异常处理策略

### 5.1 WebSocket异常处理

1. **连接失败**
   - 重试机制：3次自动重试，每次间隔1秒
   - 错误提示：显示连接失败提示，引导用户检查网络
   - 降级方案：切换到HTTP轮询模式

2. **消息发送失败**
   - 重试机制：2次自动重试
   - 错误提示：显示消息发送失败，允许用户手动重试
   - 离线缓存：将消息缓存到本地，网络恢复后自动发送

3. **连接中断**
   - 自动重连：网络恢复后自动重连
   - 状态提示：显示连接中断提示
   - 消息同步：重连后同步未发送的消息

### 5.2 HTTP异常处理

1. **网络错误**
   - 错误提示：显示网络错误信息
   - 重试机制：允许用户手动重试
   - 离线模式：在离线情况下使用本地缓存

2. **服务器错误**
   - 错误提示：显示服务器错误信息
   - 日志记录：记录错误信息以便排查
   - 降级方案：使用默认响应或缓存数据

3. **参数错误**
   - 错误提示：显示参数错误信息
   - 表单验证：在前端进行参数验证
   - 输入提示：提供正确的输入格式提示

### 5.3 业务异常处理

1. **用户类型识别失败**
   - 错误提示：显示用户类型识别失败
   - 手动选择：引导用户手动选择用户类型
   - 默认类型：设置默认用户类型为学生

2. **需求收集不完整**
   - 错误提示：显示需求收集不完整
   - 引导补充：引导用户补充完整信息
   - 智能提示：根据已有信息提供智能提示

3. **解决方案生成失败**
   - 错误提示：显示解决方案生成失败
   - 重试机制：允许用户重新触发解决方案生成
   - 备选方案：提供默认解决方案

## 6. 性能优化策略

### 6.1 前端性能优化

1. **组件优化**
   - 使用Vue的`v-memo`指令缓存消息组件
   - 虚拟滚动：使用`vue-virtual-scroller`处理大量消息
   - 组件懒加载：按需加载组件

2. **网络优化**
   - WebSocket连接复用
   - 消息压缩：使用JSON压缩减少传输数据量
   - 批量发送：合并短时间内的多个消息

3. **内存优化**
   - 消息历史限制：最多存储100条消息
   - 及时清理：清理无用的消息和状态
   - 弱引用：使用WeakMap存储临时数据

### 6.2 后端性能优化

1. **API优化**
   - 缓存会话历史
   - 异步处理：使用异步处理消息
   - 批量操作：合并数据库操作

2. **AI模型优化**
   - 模型缓存：缓存常见问题的响应
   - 模型选择：根据问题类型选择合适的模型
   - 批处理：批量处理相似请求

## 7. 安全策略

### 7.1 前端安全

1. **XSS防护**
   - 输入验证：对用户输入进行验证和过滤
   - 输出编码：对消息内容进行HTML编码
   - CSP：设置Content-Security-Policy头部

2. **CSRF防护**
   - 使用CSRF token
   - 验证请求来源
   - 使用SameSite cookie属性

3. **数据安全**
   - 敏感信息加密：对敏感信息进行加密存储
   - 本地存储限制：避免在本地存储敏感信息
   - 定期清理：定期清理本地存储的消息历史

### 7.2 后端安全

1. **认证授权**
   - WebSocket连接认证
   - API访问控制
   - 权限验证

2. **数据安全**
   - 数据加密：对传输和存储的数据进行加密
   - 数据验证：对输入数据进行验证
   - 防注入：防止SQL注入和NoSQL注入

3. **日志安全**
   - 敏感信息脱敏：对日志中的敏感信息进行脱敏
   - 日志审计：记录所有API调用和WebSocket连接
   - 异常监控：监控异常请求和行为

## 8. 部署策略

### 8.1 前端部署

1. **构建优化**
   - 代码分割：使用动态导入分割代码
   - 资源压缩：压缩JS、CSS、HTML文件
   - 缓存策略：设置合理的缓存策略

2. **部署环境**
   - 开发环境：本地开发服务器
   - 测试环境：测试服务器
   - 生产环境：生产服务器

3. **CDN加速**
   - 静态资源CDN：使用CDN加速静态资源
   - 全球分发：使用全球CDN节点
   - 缓存策略：设置合理的CDN缓存策略

### 8.2 后端部署

1. **服务部署**
   - 容器化：使用Docker容器化部署
   - 负载均衡：使用负载均衡器分发请求
   - 自动扩展：根据负载自动扩展服务

2. **数据库部署**
   - 主从复制：使用主从复制提高可用性
   - 读写分离：实现读写分离提高性能
   - 数据备份：定期备份数据

3. **监控告警**
   - 服务监控：监控服务健康状态
   - 性能监控：监控系统性能指标
   - 告警机制：设置合理的告警阈值

## 9. 测试策略

### 9.1 前端测试

1. **单元测试**
   - 组件测试：测试组件功能和渲染
   - 状态测试：测试状态管理功能
   - 服务测试：测试API和WebSocket服务

2. **集成测试**
   - 功能集成：测试组件之间的集成
   - 服务集成：测试前端与后端的集成
   - 流程集成：测试完整的用户流程

3. **端到端测试**
   - 用户流程测试：测试完整的用户流程
   - 性能测试：测试系统性能
   - 兼容性测试：测试不同浏览器和设备

### 9.2 后端测试

1. **API测试**
   - 接口测试：测试API接口功能
   - 性能测试：测试API性能
   - 安全测试：测试API安全性

2. **WebSocket测试**
   - 连接测试：测试WebSocket连接功能
   - 消息测试：测试消息发送和接收
   - 异常测试：测试异常情况处理

3. **AI模型测试**
   - 功能测试：测试AI模型功能
   - 性能测试：测试AI模型响应时间
   - 准确性测试：测试AI模型的准确性

## 10. 未来扩展

### 10.1 功能扩展

1. **多语言支持**
   - 国际化：支持多语言界面
   - 翻译功能：实时翻译消息内容
   - 多语言模型：使用多语言AI模型

2. **多媒体支持**
   - 图片上传：支持发送和接收图片
   - 语音消息：支持语音输入和输出
   - 视频消息：支持视频消息

3. **个性化设置**
   - 主题设置：支持不同主题
   - 字体设置：支持字体大小和样式设置
   - 通知设置：支持消息通知设置

### 10.2 技术扩展

1. **AI能力增强**
   - 多模型集成：集成多个AI模型
   - 模型微调：根据用户需求微调模型
   - 个性化模型：为每个用户创建个性化模型

2. **实时协作**
   - 多人对话：支持多人同时对话
   - 共享会话：支持共享会话给其他用户
   - 协作编辑：支持协作编辑解决方案

3. **智能推荐**
   - 内容推荐：基于用户历史推荐内容
   - 老师推荐：基于学生需求推荐老师
   - 学习路径推荐：推荐个性化学习路径

### 10.3 集成扩展

1. **第三方集成**
   - 日历集成：集成日历功能
   - 支付集成：集成支付功能
   - 视频会议集成：集成视频会议功能

2. **移动应用集成**
   - 原生应用：开发原生移动应用
   - PWA：实现渐进式Web应用
   - 小程序：开发微信小程序

3. **数据分析**
   - 用户行为分析：分析用户使用行为
   - 对话分析：分析对话内容和效果
   - 推荐效果分析：分析推荐效果