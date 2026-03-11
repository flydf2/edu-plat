# AI任务发布功能 - 设计文档

## 1. 整体架构图

```mermaid
graph TB
    A[用户输入自然语言] --> B[点击AI生成按钮]
    B --> C[调用AI接口]
    C --> D{AI接口响应}
    D -->|成功| E[接收结构化JSON]
    D -->|失败| F[显示错误提示]
    E --> G[数据映射转换]
    G --> H[填充表单字段]
    H --> I[用户手动编辑]
    I --> J[提交任务]
    F --> A
```

## 2. 分层设计

### 2.1 表现层 (Presentation Layer)
**文件**：`src/views/task/teacher/CreateTask.vue`

**职责**：
- 渲染 AI 输入区域
- 处理用户交互（点击按钮）
- 显示加载状态
- 显示错误提示
- 填充表单数据

**组件结构**：
```
CreateTask.vue
├── AI 输入区域 (新增)
│   ├── el-card
│   │   ├── el-input (textarea)
│   │   └── el-button (AI 生成)
├── 任务表单 (已有)
│   └── el-form
│       └── 多个 el-form-item
└── 提交按钮 (已有)
```

### 2.2 业务逻辑层 (Business Logic Layer)
**文件**：`src/views/task/teacher/CreateTask.vue`

**职责**：
- 处理 AI 生成逻辑
- 数据映射转换
- 错误处理

**核心函数**：
```typescript
// AI 生成处理函数
const handleAIGenerate = async () => {
  // 1. 验证输入
  // 2. 调用 AI 接口
  // 3. 映射数据到表单
  // 4. 错误处理
}

// AI 数据映射函数
const mapAIToForm = (aiData: AITaskData) => {
  // 1. 中文键名映射到英文键名
  // 2. 数据类型转换
  // 3. 默认值处理
  // 4. 特殊字段处理（如 preferred_times）
}
```

### 2.3 数据访问层 (Data Access Layer)
**文件**：`src/api/task.ts`

**职责**：
- 封装 AI 接口调用
- 处理请求和响应
- 错误处理

**新增函数**：
```typescript
// AI 任务转 JSON
taskToJson: (naturalLanguage: string) => {
  return request.post<AITaskData>('/api/v1/tools/task-to-json', {
    natural_language: naturalLanguage
  })
}
```

## 3. 核心组件

### 3.1 AI 输入区域组件
**位置**：CreateTask.vue 顶部

**结构**：
```vue
<el-card class="ai-input-card">
  <template #header>
    <span>AI 智能生成</span>
  </template>
  <el-input
    v-model="aiInput"
    type="textarea"
    :rows="4"
    placeholder="请用自然语言描述您的任务需求，例如：招聘高中数学家教，每周三次，每次2小时，价格200元每小时，地点在北京市海淀区"
  />
  <div class="ai-actions">
    <el-button
      type="primary"
      @click="handleAIGenerate"
      :loading="aiLoading"
    >
      AI 生成
    </el-button>
  </div>
</el-card>
```

### 3.2 数据映射组件
**类型定义**：
```typescript
// AI 返回的数据类型
interface AITaskData {
  任务名称: string
  任务类型: string
  教学方式: string
  课程类型: string
  学科: string
  年级: string
  难度: string
  学生人数: number
  奖励金额: number
  价格单位: string
  开始日期: string
  截止日期: string
  课时时长: number
  上课频率: string
  上课时间: string
  上课地址: string
  任务描述: string
  任务要求: string
  支付方式: string
  教学目标: string
  教学方法: string
  教学承诺: string
}
```

## 4. 模块依赖关系图

```mermaid
graph LR
    A[CreateTask.vue] --> B[task.ts API]
    A --> C[Element Plus]
    B --> D[request.ts]
    D --> E[Axios]
    B --> F[AI Service]
```

## 5. 接口契约定义

### 5.1 AI 接口契约
**接口名称**：taskToJson

**请求**：
```typescript
interface TaskToJsonRequest {
  natural_language: string
}
```

**响应**：
```typescript
interface TaskToJsonResponse {
  code: number
  message: string
  data: AITaskData
}
```

### 5.2 数据映射契约
**输入**：AITaskData（AI 返回的中文键名数据）

**输出**：Partial<CreateTaskParams>（表单数据）

**映射规则**：
```typescript
const fieldMapping = {
  '任务名称': 'title',
  '任务类型': 'task_type',
  '教学方式': 'teach_type',
  '课程类型': 'course_type',
  '学科': 'subject',
  '年级': 'grade',
  '难度': 'level',
  '学生人数': 'student_count',
  '奖励金额': 'price_amount',
  '价格单位': 'price_unit',
  '开始日期': 'start_date',
  '截止日期': 'end_date',
  '课时时长': 'duration',
  '上课频率': 'frequency',
  '上课地址': 'address',
  '任务描述': 'description',
  '任务要求': 'requirements',
  '支付方式': 'payment_methods',
  '教学目标': 'objectives',
  '教学方法': 'teaching_methods',
  '教学承诺': 'commitments'
}
```

## 6. 数据流向图

```mermaid
sequenceDiagram
    participant User as 用户
    participant UI as CreateTask.vue
    participant API as task.ts
    participant AI as AI Service
    participant Form as taskForm

    User->>UI: 输入自然语言
    User->>UI: 点击"AI 生成"
    UI->>UI: 设置 loading=true
    UI->>API: taskToJson(naturalLanguage)
    API->>AI: POST /api/v1/tools/task-to-json
    AI-->>API: 返回结构化数据
    API-->>UI: 返回 AITaskData
    UI->>UI: mapAIToForm(aiData)
    UI->>Form: 填充表单字段
    UI->>UI: 设置 loading=false
    UI-->>User: 显示成功提示
    User->>UI: 手动编辑表单
    User->>UI: 提交任务
```

## 7. 异常处理策略

### 7.1 网络错误
**场景**：AI 接口调用失败（网络超时、服务不可用等）

**处理**：
1. 捕获错误
2. 显示友好提示："网络错误，请稍后重试"
3. 清除 loading 状态
4. 不影响表单现有内容

### 7.2 AI 解析错误
**场景**：AI 返回的数据格式不正确或解析失败

**处理**：
1. 验证 AI 返回的数据结构
2. 如果数据不完整，使用默认值
3. 显示提示："AI 解析部分失败，请手动补充"
4. 允许用户手动编辑

### 7.3 数据映射错误
**场景**：AI 返回的某个字段值不符合表单要求

**处理**：
1. 对每个字段进行类型转换和验证
2. 如果转换失败，使用默认值
3. 记录日志以便调试
4. 不中断整个映射过程

### 7.4 用户输入错误
**场景**：用户输入为空或格式不正确

**处理**：
1. 验证输入不为空
2. 如果为空，显示提示："请输入任务描述"
3. 不调用 AI 接口

## 8. 设计原则

### 8.1 单一职责原则
- AI 输入区域只负责输入和调用
- 数据映射函数只负责转换数据
- API 层只负责接口调用

### 8.2 开闭原则
- 不修改现有表单逻辑
- 通过添加新功能扩展功能

### 8.3 依赖倒置原则
- 依赖抽象的 API 接口，不依赖具体实现
- 使用 TypeScript 接口定义数据结构

### 8.4 最小惊讶原则
- AI 填充后的行为与手动填写一致
- 错误提示清晰明确
- 加载状态直观可见

## 9. 性能优化

### 9.1 防抖处理
- 对"AI 生成"按钮点击事件添加防抖
- 防止用户重复点击

### 9.2 加载优化
- 使用 loading 状态防止重复请求
- 禁用按钮在加载期间

### 9.3 数据缓存
- 可选：缓存 AI 返回的数据，避免重复请求

## 10. 安全考虑

### 10.1 输入验证
- 验证用户输入不为空
- 限制输入长度（如最多 500 字符）

### 10.2 XSS 防护
- 对 AI 返回的数据进行转义
- 防止恶意脚本注入

### 10.3 错误信息脱敏
- 不在错误提示中暴露敏感信息
- 记录详细错误到日志

## 11. 可维护性

### 11.1 代码组织
- 将 AI 相关逻辑集中在一个区域
- 添加清晰的注释
- 使用有意义的变量名

### 11.2 类型定义
- 为 AI 数据定义 TypeScript 接口
- 为映射函数定义类型

### 11.3 错误处理
- 统一的错误处理逻辑
- 详细的错误日志

## 12. 测试策略

### 12.1 单元测试
- 测试数据映射函数
- 测试边界条件

### 12.2 集成测试
- 测试 AI 接口调用
- 测试表单填充

### 12.3 手动测试
- 测试正常流程
- 测试异常场景
- 测试用户体验
