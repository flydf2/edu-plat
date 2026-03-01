# DESIGN: uniapp 学生端项目

## 整体架构图

```mermaid
flowchart TD
    A[用户界面] --> B[路由层]
    B --> C[页面组件]
    C --> D[业务逻辑层]
    D --> E[API 层]
    E --> F[后端服务]
    C --> G[状态管理]
    G --> E
    D --> G
```

## 分层设计和核心组件

### 1. 用户界面层
- **布局组件**：StudentLayout.vue（学生端布局）
- **页面组件**：
  - 认证模块：Login.vue、Register.vue
  - 学生中心：Dashboard.vue、Profile.vue
  - 课程模块：CourseList.vue、CourseDetail.vue、CourseLearn.vue
  - 任务模块：TaskList.vue、TaskDetail.vue
  - 订单模块：OrderList.vue、OrderDetail.vue
  - 消息模块：Messages.vue
- **通用组件**：按钮、表单、卡片等

### 2. 路由层
- **路由配置**：router/index.ts
- **路由守卫**：登录状态检查、权限验证
- **路由跳转**：页面导航、参数传递

### 3. 业务逻辑层
- **状态管理**：
  - auth store：用户认证状态管理
  - user store：用户信息管理
- **业务逻辑**：
  - 认证逻辑：登录、注册、登出
  - 课程逻辑：课程列表、课程详情、课程学习
  - 任务逻辑：任务列表、任务详情、任务申请/提交
  - 订单逻辑：订单列表、订单详情、订单创建/支付
  - 消息逻辑：消息列表、消息详情、标记已读

### 4. API 层
- **API 封装**：
  - auth.ts：认证相关 API
  - course.ts：课程相关 API
  - task.ts：任务相关 API
  - order.ts：订单相关 API
  - message.ts：消息相关 API
- **请求拦截器**：添加 token、处理请求错误
- **响应拦截器**：处理响应数据、统一错误处理

### 5. 工具层
- **请求工具**：request.ts（Axios 封装）
- **日期工具**：dayjs
- **工具函数**：通用工具方法

## 模块依赖关系图

```mermaid
graph TD
    A[Login.vue] --> B[authApi]
    C[Register.vue] --> B
    D[Dashboard.vue] --> E[courseApi]
    D --> F[taskApi]
    D --> G[orderApi]
    D --> H[messageApi]
    I[StudentLayout.vue] --> J[useAuthStore]
    I --> K[useUserStore]
    L[CourseList.vue] --> E
    M[TaskList.vue] --> F
    N[OrderList.vue] --> G
    O[Messages.vue] --> H
    B --> P[request.ts]
    E --> P
    F --> P
    G --> P
    H --> P
```

## 接口契约定义

### 1. 认证接口
- **登录**：POST /auth/login
  - 请求参数：{ username: string, password: string }
  - 响应数据：{ token: string, user: UserInfo }
- **注册**：POST /auth/register
  - 请求参数：{ username: string, password: string, email: string, name: string, studentId: string, phone: string }
  - 响应数据：{ code: number, message: string }
- **登出**：POST /auth/logout
  - 响应数据：{ code: number, message: string }
- **获取当前用户信息**：GET /auth/me
  - 响应数据：{ user: UserInfo }

### 2. 课程接口
- **获取课程列表**：GET /courses
  - 请求参数：{ page: number, pageSize: number, category?: string, keyword?: string }
  - 响应数据：{ list: Course[], total: number }
- **获取课程详情**：GET /courses/{id}
  - 响应数据：Course
- **获取我的课程**：GET /student/courses
  - 请求参数：{ page: number, pageSize: number }
  - 响应数据：{ list: Course[], total: number }
- **课程报名**：POST /courses/{id}/enroll
  - 响应数据：{ code: number, message: string }

### 3. 任务接口
- **获取任务列表**：GET /tasks
  - 请求参数：{ page: number, pageSize: number, status?: string, keyword?: string }
  - 响应数据：{ list: Task[], total: number }
- **获取任务详情**：GET /tasks/{id}
  - 响应数据：Task
- **获取我的任务**：GET /student/tasks
  - 请求参数：{ page: number, pageSize: number, status?: string }
  - 响应数据：{ list: Task[], total: number }
- **申请任务**：POST /tasks/{id}/apply
  - 响应数据：{ code: number, message: string }
- **提交任务**：POST /tasks/{id}/submit
  - 请求参数：{ content: string, files?: string[] }
  - 响应数据：{ code: number, message: string }

### 4. 订单接口
- **获取订单列表**：GET /student/orders
  - 请求参数：{ page: number, pageSize: number, status?: string, type?: string }
  - 响应数据：{ list: Order[], total: number }
- **获取订单详情**：GET /orders/{id}
  - 响应数据：Order
- **创建订单**：POST /orders
  - 请求参数：{ type: string, courseId?: number, taskId?: number }
  - 响应数据：{ order: Order }
- **支付订单**：POST /orders/{id}/pay
  - 请求参数：{ paymentMethod: string }
  - 响应数据：{ code: number, message: string }

### 5. 消息接口
- **获取消息列表**：GET /student/messages
  - 请求参数：{ page: number, pageSize: number, type?: string, read?: boolean }
  - 响应数据：{ list: Message[], total: number }
- **获取消息详情**：GET /messages/{id}
  - 响应数据：Message
- **标记消息为已读**：PUT /messages/{id}/read
  - 响应数据：{ code: number, message: string }
- **标记所有消息为已读**：PUT /messages/read-all
  - 响应数据：{ code: number, message: string }

## 数据流向图

```mermaid
sequenceDiagram
    participant User as 用户
    participant UI as 用户界面
    participant Store as 状态管理
    participant API as API 层
    participant Server as 后端服务

    User->>UI: 输入登录信息
    UI->>API: 调用登录接口
    API->>Server: 发送登录请求
    Server-->>API: 返回登录结果
    API-->>UI: 返回登录数据
    UI->>Store: 更新认证状态
    Store-->>UI: 状态更新
    UI-->>User: 显示登录结果
```

## 异常处理策略

1. **网络异常**：
   - 显示网络错误提示
   - 提供重试机制
   - 缓存关键数据

2. **认证异常**：
   - 401 错误：清除 token，跳转登录页面
   - 403 错误：显示权限不足提示

3. **业务异常**：
   - 显示具体错误信息
   - 提供用户可操作的错误处理

4. **前端异常**：
   - 使用 try-catch 捕获异常
   - 记录错误日志
   - 显示友好的错误提示

5. **性能异常**：
   - 优化请求频率
   - 实现请求缓存
   - 懒加载非关键资源

## 设计原则

1. **模块化**：将功能划分为独立的模块，便于维护和扩展
2. **组件化**：将 UI 拆分为可复用的组件
3. **类型安全**：使用 TypeScript 确保类型安全
4. **响应式**：适配不同屏幕尺寸
5. **性能优化**：减少不必要的渲染和请求
6. **代码规范**：遵循 Vue 3 最佳实践和 TypeScript 类型规范
7. **可测试性**：设计可测试的代码结构
8. **可维护性**：代码结构清晰，文档完整

## 技术实现要点

1. **Vue 3 Composition API**：使用组合式 API 组织代码
2. **TypeScript**：确保类型安全，减少运行时错误
3. **Pinia**：轻量级状态管理，替代 Vuex
4. **Vue Router**：客户端路由管理
5. **Axios**：HTTP 请求封装
6. **Uniapp**：跨平台开发框架
7. **响应式设计**：适配不同屏幕尺寸
8. **模块化开发**：按功能模块组织代码
9. **数据模拟**：提供模拟数据，便于开发和测试
10. **错误处理**：统一的错误处理机制
