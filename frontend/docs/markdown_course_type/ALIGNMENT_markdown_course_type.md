# Markdown 课程类型需求对齐文档

## 1. 项目上下文分析

### 现有项目结构
- 前端项目：`uniapp-teacher`，基于 Vue 3 + TypeScript + Element Plus
- 后端 API：RESTful API，支持课程、章节、课时的管理
- 现有课时类型：video（视频）、document（文档）、quiz（测验）

### 现有代码模式
- 课时类型在 `Lesson` 接口中定义为 `type: 'video' | 'document' | 'quiz'`
- 课程内容管理页面（`CourseContent.vue`）通过条件渲染显示不同类型课时的表单
- 文档类型已经支持 `.md` 格式文件上传

### 业务域和数据模型
- 课程包含多个章节，章节包含多个课时
- 课时是课程的基本组成单元，不同类型的课时有不同的内容存储方式
- 视频课时：存储视频文件URL
- 文档课时：存储文档文件URL
- 测验课时：存储JSON格式的测验内容

## 2. 需求理解确认

### 原始需求
- 新增一种新的课程类型：markdown
- 课程内容存储markdown文档

### 边界确认
- 本次任务仅涉及前端实现，后端API支持由其他团队负责
- 重点是在现有课时类型基础上添加markdown类型
- 需要确保与现有代码结构和风格保持一致

### 需求理解
- 在现有课时类型中添加 `markdown` 类型
- 为markdown类型的课时提供专门的编辑界面
- 支持markdown内容的编辑和预览
- 确保markdown内容能够正确存储和显示

### 疑问澄清
- 后端API是否已经支持markdown类型的课时？
- markdown内容是存储为文件还是直接存储为文本？
- 是否需要支持markdown的实时预览功能？

## 3. 智能决策策略

### 决策点 1：markdown课时的内容存储方式
- 基于现有代码模式，document类型存储文件URL，quiz类型存储文本内容
- 决策：markdown内容直接存储为文本，与quiz类型类似，使用 `content` 字段

### 决策点 2：markdown编辑器的选择
- 考虑使用现有的textarea组件，或集成专门的markdown编辑器
- 决策：先使用textarea组件，后续可考虑集成专业markdown编辑器

### 决策点 3：markdown预览功能
- 是否需要在编辑时提供实时预览
- 决策：暂时不实现预览功能，专注于基本功能的实现

## 4. 最终共识

### 明确的需求描述
- 在现有课时类型中添加 `markdown` 类型
- 为markdown类型的课时提供编辑界面
- 支持markdown内容的输入和存储
- 确保与现有系统的兼容性

### 技术实现方案
- 修改 `Lesson` 接口，在 `type` 中添加 `'markdown'` 选项
- 在 `CourseContent.vue` 中添加markdown类型的表单
- 使用 `content` 字段存储markdown内容
- 保持与现有代码风格和结构一致

### 验收标准
- 能够在课程内容管理页面添加markdown类型的课时
- 能够编辑和保存markdown内容
- 保存的markdown内容能够正确显示
- 与现有功能无冲突

### 任务边界限制
- 仅实现前端部分，后端API支持由其他团队负责
- 暂时不实现markdown预览功能
- 保持与现有代码结构和风格一致
