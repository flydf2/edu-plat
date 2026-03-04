# Markdown 课程类型设计文档

## 1. 整体架构

### 架构图
```mermaid
flowchart TD
    A[课程内容管理页面] --> B[课时类型选择]
    B --> C1[视频课时]
    B --> C2[文档课时]
    B --> C3[测验课时]
    B --> C4[Markdown课时]
    C4 --> D[Markdown编辑器]
    D --> E[内容存储]
    E --> F[后端API]
```

### 核心组件
- **课程内容管理页面**：`CourseContent.vue`，负责课程内容的整体管理
- **课时类型选择器**：下拉选择组件，新增 "Markdown" 选项
- **Markdown编辑器**：基于textarea的简单编辑器，用于输入markdown内容
- **数据存储**：使用 `content` 字段存储markdown内容

## 2. 分层设计

### 数据层
- **类型定义**：在 `course.ts` 中修改 `Lesson` 和 `CreateLessonParams` 接口
- **API调用**：使用现有的 `createLesson` 和 `updateLesson` 方法
- **数据存储**：markdown内容存储在 `content` 字段中

### 界面层
- **课时类型选择**：在 `CourseContent.vue` 中添加 "Markdown" 选项
- **Markdown编辑表单**：添加专门的表单用于输入markdown内容
- **表单验证**：确保markdown内容的完整性

### 逻辑层
- **类型切换处理**：在 `handleLessonTypeChange` 方法中处理markdown类型的切换
- **数据提交**：确保markdown内容正确提交到后端
- **错误处理**：提供清晰的错误提示

## 3. 模块依赖关系

### 依赖关系图
```mermaid
graph TD
    A[CourseContent.vue] --> B[course.ts]
    B --> C[request.ts]
    A --> D[Element Plus]
    A --> E[Vue 3]
```

### 关键依赖
- **course.ts**：提供API调用和类型定义
- **request.ts**：处理HTTP请求
- **Element Plus**：提供UI组件
- **Vue 3**：前端框架

## 4. 接口契约定义

### 课时类型接口
```typescript
// 修改后的Lesson接口
export interface Lesson {
  id: number
  chapter_id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  document_url?: string
  content?: string
  type: 'video' | 'document' | 'quiz' | 'markdown'  // 新增markdown类型
  is_free: boolean
  sort_order: number
  created_at: string
  updated_at: string
}

// 修改后的CreateLessonParams接口
export interface CreateLessonParams {
  chapter_id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  document_url?: string
  content?: string
  type: 'video' | 'document' | 'quiz' | 'markdown'  // 新增markdown类型
  is_free: boolean
  sort_order: number
}
```

### API接口
- **创建课时**：`POST /api/v1/courses/chapter/{chapter_id}/lessons`
- **更新课时**：`PUT /api/v1/courses/chapter/{chapter_id}/lessons/{id}`

## 5. 数据流向

### 数据流程图
```mermaid
sequenceDiagram
    participant User as 用户
    participant UI as 前端界面
    participant API as 后端API
    participant DB as 数据库

    User->>UI: 选择Markdown类型
    UI->>User: 显示Markdown编辑表单
    User->>UI: 输入Markdown内容
    User->>UI: 点击保存
    UI->>API: 提交课时数据
    API->>DB: 存储Markdown内容
    DB-->>API: 返回存储结果
    API-->>UI: 返回响应
    UI-->>User: 显示保存成功提示
```

## 6. 异常处理策略

### 错误类型
- **API错误**：后端API调用失败
- **验证错误**：表单验证失败
- **网络错误**：网络连接问题

### 处理策略
- **API错误**：显示错误信息，提示用户重试
- **验证错误**：显示表单验证错误，引导用户修正
- **网络错误**：显示网络连接错误，建议检查网络

## 7. 设计原则

### 遵循的原则
- **一致性**：与现有代码风格和结构保持一致
- **简洁性**：实现核心功能，避免过度设计
- **可扩展性**：为后续功能扩展预留空间
- **用户体验**：提供清晰的操作指引和错误提示

### 实现约束
- 仅实现前端部分，后端API支持由其他团队负责
- 暂时不实现markdown预览功能
- 保持与现有代码结构和风格一致
