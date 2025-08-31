# 教师认证表单诊断错误修复记录

## 诊断问题概述
检测到Certification.vue文件中存在两个严重错误：
1. 表单验证规则类型不兼容 - subjects字段的type属性类型错误
2. el-upload组件存在重复属性 - 重复定义了file-list

## 修复方案
### 1. 表单验证规则类型修复
导入RuleType类型，并将subjects字段的type属性从字符串'array'改为`Array as unknown as RuleType`，以确保类型兼容。

### 2. el-upload组件重复属性修复
移除了多余的file-list属性定义，确保v-model:file-list绑定正确。

## 代码修改详情
```typescript
// 修改前 - 表单验证规则
subjects: [
  { required: true, message: '请选择至少一个教学科目', trigger: 'change' },
  { type: 'array', min: 1, message: '请选择至少一个教学科目', trigger: 'change' }
],

// 修改后 - 表单验证规则
import { ElMessage, ElForm, type FormItemRule, type RuleType } from 'element-plus'
// ...
subjects: [
  { required: true, message: '请选择至少一个教学科目', trigger: 'change' },
  { type: Array as unknown as RuleType, min: 1, message: '请选择至少一个教学科目', trigger: 'change' }
],
```

```html
// 修改前 - el-upload组件
<el-upload
  v-model:file-list="certificateFiles"
  class="upload-demo"
  action="#"
  :on-change="handleFileChange"
  :auto-upload="false"
  multiple
  :limit="3"
  :on-exceed="handleExceed"
  :file-list="certificateFiles"
>

// 修改后 - el-upload组件
<el-upload
  v-model:file-list="certificateFiles"
  class="upload-demo"
  action="#"
  :on-change="handleFileChange"
  :auto-upload="false"
  multiple
  :limit="3"
  :on-exceed="handleExceed"
>
```

## 修改日期
"+new Date().toLocaleDateString('zh-CN')+"