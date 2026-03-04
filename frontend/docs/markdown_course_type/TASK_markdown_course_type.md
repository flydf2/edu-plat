# Markdown 课程类型任务拆分文档

## 1. 子任务拆分

### 子任务 1：修改类型定义
- **输入契约**：
  - 现有 `course.ts` 文件中的 `Lesson` 和 `CreateLessonParams` 接口
- **输出契约**：
  - 更新后的类型定义，包含 `markdown` 类型
- **实现约束**：
  - 保持与现有代码风格一致
  - 确保类型定义的正确性
- **依赖关系**：
  - 无前置依赖
  - 后续子任务依赖此任务

### 子任务 2：修改课时类型选择器
- **输入契约**：
  - 现有 `CourseContent.vue` 文件中的课时类型选择器
- **输出契约**：
  - 添加 "Markdown" 选项的课时类型选择器
- **实现约束**：
  - 保持与现有UI风格一致
  - 确保选项值正确
- **依赖关系**：
  - 依赖子任务 1（类型定义修改）

### 子任务 3：添加 Markdown 编辑表单
- **输入契约**：
  - 现有 `CourseContent.vue` 文件中的表单结构
- **输出契约**：
  - Markdown 类型的编辑表单
- **实现约束**：
  - 使用 textarea 组件
  - 提供清晰的输入提示
  - 保持与现有表单风格一致
- **依赖关系**：
  - 依赖子任务 2（课时类型选择器修改）

### 子任务 4：修改类型切换处理
- **输入契约**：
  - 现有 `handleLessonTypeChange` 方法
- **输出契约**：
  - 支持 Markdown 类型的类型切换处理
- **实现约束**：
  - 确保切换时正确清空和初始化相关字段
  - 保持与现有逻辑一致
- **依赖关系**：
  - 依赖子任务 3（Markdown 编辑表单添加）

### 子任务 5：测试功能
- **输入契约**：
  - 实现完成的 Markdown 课程类型功能
- **输出契约**：
  - 功能测试报告
- **实现约束**：
  - 测试添加 Markdown 类型课时
  - 测试编辑和保存 Markdown 内容
  - 测试与现有功能的兼容性
- **依赖关系**：
  - 依赖子任务 4（类型切换处理修改）

### 子任务 6：更新文档
- **输入契约**：
  - 实现完成的功能
  - 现有文档
- **输出契约**：
  - 更新后的文档
- **实现约束**：
  - 记录修改内容
  - 提供使用说明
- **依赖关系**：
  - 依赖子任务 5（功能测试）

## 2. 任务依赖图

```mermaid
graph TD
    A[修改类型定义] --> B[修改课时类型选择器]
    B --> C[添加Markdown编辑表单]
    C --> D[修改类型切换处理]
    D --> E[测试功能]
    E --> F[更新文档]
```

## 3. 输入输出示例

### 子任务 1：修改类型定义
- **输入**：
  ```typescript
  // 现有Lesson接口
  export interface Lesson {
    // ...
    type: 'video' | 'document' | 'quiz'
    // ...
  }
  ```
- **输出**：
  ```typescript
  // 修改后Lesson接口
  export interface Lesson {
    // ...
    type: 'video' | 'document' | 'quiz' | 'markdown'
    // ...
  }
  ```

### 子任务 2：修改课时类型选择器
- **输入**：
  ```vue
  <el-select v-model="lessonForm.type" placeholder="请选择课时类型">
    <el-option label="视频" value="video" />
    <el-option label="文档" value="document" />
    <el-option label="测验" value="quiz" />
  </el-select>
  ```
- **输出**：
  ```vue
  <el-select v-model="lessonForm.type" placeholder="请选择课时类型">
    <el-option label="视频" value="video" />
    <el-option label="文档" value="document" />
    <el-option label="测验" value="quiz" />
    <el-option label="Markdown" value="markdown" />
  </el-select>
  ```

### 子任务 3：添加 Markdown 编辑表单
- **输入**：
  ```vue
  <el-form-item label="测验内容" v-else-if="lessonForm.type === 'quiz'">
    <!-- 测验内容表单 -->
  </el-form-item>
  ```
- **输出**：
  ```vue
  <el-form-item label="测验内容" v-else-if="lessonForm.type === 'quiz'">
    <!-- 测验内容表单 -->
  </el-form-item>
  <el-form-item label="Markdown内容" v-else-if="lessonForm.type === 'markdown'">
    <!-- Markdown内容表单 -->
  </el-form-item>
  ```

## 4. 验收标准

### 子任务 1：修改类型定义
- 类型定义正确更新
- 代码编译通过

### 子任务 2：修改课时类型选择器
- 课时类型选择器中显示 "Markdown" 选项
- 选项值正确设置为 "markdown"

### 子任务 3：添加 Markdown 编辑表单
- Markdown 类型的编辑表单正确显示
- 表单使用 textarea 组件
- 表单验证规则正确

### 子任务 4：修改类型切换处理
- 切换到 Markdown 类型时正确显示 Markdown 编辑表单
- 切换类型时正确清空和初始化相关字段

### 子任务 5：测试功能
- 能够成功添加 Markdown 类型的课时
- 能够成功编辑和保存 Markdown 内容
- 与现有功能无冲突

### 子任务 6：更新文档
- 文档内容完整
- 记录了所有修改内容
- 提供了使用说明
