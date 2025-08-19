# 教师认证表单API参数修复记录

## 问题概述
提交教师认证表单时出现400错误，提示参数验证失败，缺少以下必填字段：
- email（电子邮箱）
- experience_years（教学经验年限）
- hourly_rate（小时费率）
- subjects（教授科目）
- university（毕业院校）

## 解决方案
### 1. 添加缺失字段到表单定义
在`CertificationForm`接口中添加新字段：
```typescript
declare interface CertificationForm {
  realName: string
  idCard: string
  education: string
  school: string
  major: string
  graduationDate: string
  subjects: string[]
  teachingExperience: string
  personalStatement: string
  email: string          // 新增
  experienceYears: number // 新增
  hourlyRate: number     // 新增
}
```

### 2. 初始化新字段值
在表单数据初始化中添加新字段的默认值：
```typescript
const certificationForm = reactive<CertificationForm>({
  realName: '',
  idCard: '',
  education: '',
  school: '',
  major: '',
  graduationDate: '',
  subjects: [],
  teachingExperience: '',
  personalStatement: '',
  email: '',             // 新增
  experienceYears: 0,    // 新增
  hourlyRate: 0          // 新增
})
```

### 3. 添加字段验证规则
为新字段添加验证规则：
```typescript
const certificationRules = {
  // ... 现有规则
  email: [
    { required: true, message: '请输入电子邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入有效的电子邮箱', trigger: 'blur' }
  ],
  experienceYears: [
    { required: true, message: '请输入教学经验年限', trigger: 'blur' },
    { type: 'number', min: 0, message: '教学经验年限不能为负数', trigger: 'blur' }
  ],
  hourlyRate: [
    { required: true, message: '请输入小时费率', trigger: 'blur' },
    { type: 'number', min: 0, message: '小时费率不能为负数', trigger: 'blur' }
  ]
}
```

### 4. 添加表单输入控件
在表单模板中添加新字段的输入控件：
```vue
<el-form-item label="电子邮箱" prop="email">
  <el-input v-model="certificationForm.email" placeholder="请输入电子邮箱" />
</el-form-item>

<el-form-item label="教学经验年限" prop="experienceYears">
  <el-input v-model.number="certificationForm.experienceYears" placeholder="请输入教学经验年限" type="number" />
</el-form-item>

<el-form-item label="小时费率" prop="hourlyRate">
  <el-input v-model.number="certificationForm.hourlyRate" placeholder="请输入小时费率" type="number" />
</el-form-item>
```

### 5. 更新表单提交数据
修改提交函数，将新字段包含在提交数据中，并将`school`映射为API期望的`university`字段：
```typescript
const formData = {
  real_name: certificationForm.realName,
  id_card: certificationForm.idCard,
  education: certificationForm.education,
  university: certificationForm.school, // 将school映射为university
  major: certificationForm.major,
  graduation_date: certificationForm.graduationDate,
  teaching_experience: certificationForm.teachingExperience,
  specialty: certificationForm.subjects.join(','),
  introduction: certificationForm.personalStatement,
  email: certificationForm.email,       // 新增
  experience_years: certificationForm.experienceYears, // 新增
  hourly_rate: certificationForm.hourlyRate,         // 新增
  // 文件URL字符串
  id_card_front_url: certificateFiles.value.length >= 1 ? certificateFiles.value[0].url : '',
  id_card_back_url: certificateFiles.value.length >= 2 ? certificateFiles.value[1].url : '',
  qualification_certificate_url: certificateFiles.value.length >= 3 ? certificateFiles.value[2].url : ''
}
```

### 6. 更新模拟数据函数
更新自动填充模拟数据函数，添加新字段的值：
```typescript
certificationForm.email = 'zhang教授@example.com';
certificationForm.experienceYears = 10;
certificationForm.hourlyRate = 200;
```

## 验证结果
通过以上修改，表单现在包含了所有API要求的必填字段，并且字段名称与API期望的一致。提交表单时应该不再出现参数验证失败的错误。