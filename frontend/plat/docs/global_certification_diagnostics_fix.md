# 教师认证表单诊断错误修复记录

## 问题概述
诊断报告显示Certification.vue文件存在以下三个错误：
1. RuleType导入问题："element-plus"没有导出的成员"RuleType"
2. 表单规则类型不兼容：不能将类型"string"分配给类型"RuleType | undefined"
3. 对象文本重复属性：el-upload组件有重复的file-list属性

## 解决方案
### 1. 修复RuleType导入问题
由于element-plus没有导出RuleType类型，我们手动定义了该类型：
```typescript
// 移除从element-plus导入RuleType
import { ElMessage, ElForm, type FormItemRule } from 'element-plus'
// 手动定义RuleType类型
type RuleType = 'string' | 'number' | 'boolean' | 'method' | 'regexp' | 'integer' | 'float' | 'array' | 'object' | 'date' | 'url' | 'email' | 'hex' | 'enum' | ((value: any) => boolean)
```

### 2. 修复表单规则类型不兼容
为表单验证规则中的type属性添加`as const`断言，确保类型安全：
```typescript
email: [
  { required: true, message: '请输入电子邮箱', trigger: 'blur' },
  { type: 'email' as const, message: '请输入有效的电子邮箱', trigger: 'blur' }
],
experienceYears: [
  { required: true, message: '请输入教学经验年限', trigger: 'blur' },
  { type: 'number' as const, min: 0, message: '教学经验年限不能为负数', trigger: 'blur' }
],
hourlyRate: [
  { required: true, message: '请输入小时费率', trigger: 'blur' },
  { type: 'number' as const, min: 0, message: '小时费率不能为负数', trigger: 'blur' }
]
```

### 3. 修复对象文本重复属性
移除el-upload组件中的重复file-list属性：
```vue
<el-upload
  v-model:file-list="certificateFiles"
  class="upload-demo"
  action="#"
  :on-change="handleFileChange"
  :auto-upload="false"
  multiple
  :limit="3"
  :on-exceed="handleExceed"
> <!-- 移除了重复的:file-list="certificateFiles" -->
  <el-button type="primary" icon="Upload">选择文件</el-button>
  <div slot="tip" class="el-upload__tip">
    最多上传3个文件，支持PDF、JPG、PNG格式，单个文件不超过10MB
  </div>
</el-upload>
```

## 验证结果
通过以上修改，三个诊断错误均已修复：
1. 手动定义RuleType类型解决了导入问题
2. 使用`as const`断言确保了表单规则类型的兼容性
3. 移除重复属性解决了对象文本重复属性的问题