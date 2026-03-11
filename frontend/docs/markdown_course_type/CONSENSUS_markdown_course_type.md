# Markdown 课程类型共识文档

## 1. 明确的需求描述

### 功能需求
- 新增一种新的课时类型：markdown
- 为markdown类型的课时提供专门的编辑界面
- 支持markdown内容的输入和存储
- 确保与现有系统的兼容性

### 非功能需求
- 保持与现有代码风格和结构一致
- 确保页面响应式设计
- 提供清晰的用户操作指引

## 2. 技术实现方案

### 整体架构
- 前端：Vue 3 + TypeScript + Element Plus
- 后端：RESTful API（由其他团队负责）

### 核心修改点
1. **类型定义修改**
   - 在 `Lesson` 接口中，将 `type` 字段的类型从 `'video' | 'document' | 'quiz'` 修改为 `'video' | 'document' | 'quiz' | 'markdown'`
   - 在 `CreateLessonParams` 接口中，同样修改 `type` 字段的类型

2. **前端界面修改**
   - 在 `CourseContent.vue` 的课时类型选择器中添加 "Markdown" 选项
   - 添加markdown类型课时的编辑表单，使用textarea组件用于输入markdown内容
   - 确保表单验证规则适用于markdown类型

3. **数据存储**
   - 使用 `content` 字段存储markdown内容，与quiz类型类似
   - 保持与现有存储结构的一致性

### 技术约束
- 仅实现前端部分，后端API支持由其他团队负责
- 暂时不实现markdown预览功能
- 保持与现有代码结构和风格一致

## 3. 任务边界限制

### 包含范围
- 添加markdown课时类型
- 实现markdown内容的编辑和存储
- 确保与现有功能的兼容性

### 排除范围
- 后端API的实现
- markdown预览功能
- 高级markdown编辑功能（如代码高亮、表格编辑等）

## 4. 验收标准

### 功能验收
- 能够在课程内容管理页面添加markdown类型的课时
- 能够编辑和保存markdown内容
- 保存的markdown内容能够正确显示
- 与现有功能无冲突

### 技术验收
- 代码符合项目的代码规范
- 页面响应式设计正常
- 表单验证规则有效
- 与现有代码结构和风格一致

## 5. 风险评估

### 潜在风险
- 后端API可能尚未支持markdown类型
- markdown内容可能需要特殊处理以确保正确显示

### 风险缓解策略
- 与后端团队确认API支持情况
- 确保前端代码的兼容性，即使后端暂不支持也不会影响现有功能
- 提供清晰的错误处理和用户提示
