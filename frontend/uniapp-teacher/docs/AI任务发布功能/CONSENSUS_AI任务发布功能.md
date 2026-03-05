# AI任务发布功能 - 共识文档

## 1. 明确的需求描述和验收标准

### 1.1 需求描述
在老师端任务创建页面（`/teacher/tasks/create`）添加 AI 辅助功能，允许用户通过自然语言描述任务需求，AI 自动解析并填充表单字段，提升任务创建效率。

### 1.2 验收标准
1. **UI 交互**：
   - 在表单顶部添加 AI 输入区域（使用 el-card 包裹）
   - 包含文本输入框（el-input type="textarea"）
   - 包含"AI 生成"按钮（el-button type="primary"）
   - 按钮显示加载状态（loading 属性）

2. **功能实现**：
   - 点击"AI 生成"按钮调用 `POST /api/v1/tools/task-to-json` 接口
   - AI 返回的数据自动填充到表单对应字段
   - 支持用户手动修改 AI 填充的内容
   - 错误时显示友好提示（使用 ElMessage）

3. **数据映射**：
   - AI 返回的中文键名正确映射到表单的英文键名
   - 对缺失字段提供合理的默认值
   - 对特殊字段（如 preferred_times）进行格式转换

4. **用户体验**：
   - 加载状态清晰可见
   - 错误提示明确具体
   - 不影响现有表单验证和提交逻辑

## 2. 技术实现方案

### 2.1 整体架构
```
用户输入自然语言
    ↓
点击"AI 生成"按钮
    ↓
调用 AI 接口 (POST /api/v1/tools/task-to-json)
    ↓
接收结构化 JSON 数据
    ↓
数据映射转换 (中文键名 → 英文键名)
    ↓
填充表单字段 (taskForm)
    ↓
用户可手动编辑
    ↓
提交任务
```

### 2.2 核心组件
1. **API 层** (`src/api/task.ts`)：
   - 添加 `taskToJson` 函数
   - 请求格式：`{ natural_language: string }`
   - 响应格式：`{ code: number, message: string, data: TaskData }`

2. **视图层** (`src/views/task/teacher/CreateTask.vue`)：
   - 添加 AI 输入区域
   - 添加 `aiInput` ref 用于存储输入内容
   - 添加 `aiLoading` 状态
   - 实现 `handleAIGenerate` 函数
   - 实现 `mapAIToForm` 映射函数

### 2.3 数据流
```
aiInput (ref<string>)
    ↓
handleAIGenerate()
    ↓
taskAPI.taskToJson(aiInput.value)
    ↓
AI 返回数据
    ↓
mapAIToForm(aiData)
    ↓
taskForm (reactive object)
```

## 3. 技术约束和集成方案

### 3.1 技术栈
- **前端框架**：Vue 3 (Composition API)
- **UI 组件库**：Element Plus
- **HTTP 客户端**：Axios（封装在 src/utils/request.ts）
- **类型系统**：TypeScript

### 3.2 接口规范
**AI 接口**：
- URL：`http://localhost:8085/api/v1/tools/task-to-json`
- Method：`POST`
- Headers：`Content-Type: application/json`
- Request Body：
  ```json
  {
    "natural_language": "招聘高中数学家教，每周三次，每次2小时，价格200元每小时，地点在北京市海淀区"
  }
  ```
- Response Body：
  ```json
  {
    "code": 200,
    "message": "Success",
    "data": {
      "任务名称": "高中数学家教",
      "任务类型": "家教",
      "教学方式": "面授",
      "课程类型": "数学",
      "学科": "数学",
      "年级": "高中",
      "难度": "中等",
      "学生人数": 1,
      "奖励金额": 200,
      "价格单位": "小时",
      "开始日期": "",
      "截止日期": "",
      "课时时长": 2,
      "上课频率": "每周三次",
      "上课时间": "",
      "上课地址": "北京市海淀区",
      "任务描述": "招聘高中数学家教",
      "任务要求": "",
      "支付方式": "",
      "教学目标": "",
      "教学方法": "",
      "教学承诺": ""
    }
  }
  ```

### 3.3 集成方案
1. **API 集成**：
   - 在 `src/api/task.ts` 中添加 AI 接口函数
   - 使用现有的 Axios 实例（从 request.ts 导入）
   - 配置正确的 baseURL（需要支持多服务地址）

2. **组件集成**：
   - 在 CreateTask.vue 的 `<template>` 中添加 AI 输入区域
   - 在 `<script setup>` 中添加相关逻辑
   - 保持现有代码风格和结构

3. **错误处理**：
   - 网络错误：显示"网络错误，请稍后重试"
   - AI 解析错误：显示"AI 解析失败，请重新输入"
   - 数据映射错误：使用默认值并提示

## 4. 任务边界限制

### 4.1 包含范围
- ✅ 修改 `src/views/task/teacher/CreateTask.vue`
- ✅ 修改 `src/api/task.ts`（添加 AI 接口函数）
- ✅ 添加 AI 输入区域
- ✅ 实现 AI 数据映射逻辑
- ✅ 添加加载状态和错误处理

### 4.2 不包含范围
- ❌ 修改现有表单验证逻辑
- ❌ 修改任务提交逻辑
- ❌ 修改其他页面或组件
- ❌ 修改路由配置
- ❌ 修改状态管理（Pinia）

## 5. 验收标准

### 5.1 功能验收
1. AI 接口调用成功，返回正确数据
2. 数据正确映射到表单字段
3. 加载状态正常显示
4. 错误提示友好明确
5. 用户可以手动修改 AI 填充的内容

### 5.2 性能验收
- AI 接口响应时间 < 5 秒
- 数据映射处理时间 < 100ms
- 页面渲染无卡顿

### 5.3 兼容性验收
- 不影响现有表单功能
- 不影响任务创建和编辑功能
- 支持所有现有浏览器

### 5.4 代码质量验收
- 符合项目代码规范
- TypeScript 类型定义完整
- 错误处理完善
- 代码注释清晰

## 6. 质量门控
- ✅ 需求边界清晰无歧义
- ✅ 技术方案与现有架构对齐
- ✅ 验收标准具体可测试
- ✅ 所有关键假设已确认
- ✅ 项目特性规范已对齐
