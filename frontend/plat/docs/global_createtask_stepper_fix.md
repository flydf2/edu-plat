# CreateTask组件步骤条组件修复记录

## 问题描述
```
SyntaxError: The requested module 'http://localhost:3000/node_modules/.vite/deps/element-plus.js?v=72313bef' doesn't provide an export named: 'ElStepper'
```

## 问题原因
在Element Plus中，不存在`ElStepper`组件，正确的步骤条组件应该是`ElSteps`配合`ElStep`使用。

## 解决方案

### 1. 修复导入语句
**文件：** `src/views/teacher/CreateTask.vue`

**修改前：**
```typescript
import { ElForm, ElFormItem, ElInput, ElSelect, ElOption, ElDatePicker, ElCheckboxGroup, ElCheckbox, ElSlider, ElRadioGroup, ElRadio, ElUpload, ElButton, ElAlert, ElDialog, ElStepper, ElStep, ElMessage } from 'element-plus'
```

**修改后：**
```typescript
import { ElForm, ElFormItem, ElInput, ElSelect, ElOption, ElDatePicker, ElCheckboxGroup, ElCheckbox, ElSlider, ElRadioGroup, ElRadio, ElUpload, ElButton, ElAlert, ElDialog, ElSteps, ElStep, ElMessage, ElMessageBox } from 'element-plus'
```

### 2. 修复模板中的组件使用
**修改前：**
```vue
<el-stepper v-model="activeStep" class="mb-6">
  <el-step title="学科与内容" />
  <el-step title="时间安排" />
  <el-step title="服务范围" />
  <el-step title="收费标准" />
  <el-step title="教学承诺" />
</el-stepper>
```

**修改后：**
```vue
<el-steps :active="activeStep" class="mb-6">
  <el-step title="学科与内容" />
  <el-step title="时间安排" />
  <el-step title="服务范围" />
  <el-step title="收费标准" />
  <el-step title="教学承诺" />
</el-steps>
```

## 技术说明
- `ElSteps`是Element Plus中的步骤条容器组件
- 使用`:active`绑定当前激活的步骤，而不是`v-model`
- `ElStep`是单个步骤组件
- 同时添加了缺失的`ElMessageBox`导入

## 影响范围
- 修复了教师创建任务页面的步骤条显示错误
- 确保了Element Plus组件的正确使用
- 解决了模块导入错误

## 后续建议
1. 在使用Element Plus组件时，参考官方文档确认组件名称
2. 注意区分v-model和:active等不同的绑定方式
3. 确保导入所有需要的组件，包括ElMessageBox等工具组件

## 修复时间
2024年12月30日
