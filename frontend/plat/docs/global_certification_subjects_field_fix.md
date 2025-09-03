# 教师认证表单科目字段修复记录

## 问题概述
提交教师认证表单时，API返回400错误：`{"code":400,"message":"参数验证失败","errors":{"subjects":"教授科目不能为空"},"timestamp":"2025-08-15T14:09:19.319386+08:00"}`

## 问题原因
检查代码发现，在`submitCertification`函数中，表单数据被转换为以下格式：
```javascript
const formData = {
  // ...其他字段...
  specialty: certificationForm.subjects.join(','),  // 问题在这里
  // ...其他字段...
}
```

API期望接收的字段名为`subjects`，但代码中使用了`specialty`，导致API无法正确识别科目信息，从而返回"教授科目不能为空"的错误。

## 解决方案
将`formData`对象中的`specialty`字段重命名为`subjects`，确保与API期望的参数名称匹配：
```javascript
const formData = {
  // ...其他字段...
  subjects: certificationForm.subjects.join(','),  // 已修复
  // ...其他字段...
}
```

## 代码修改对比
### 修改前
```javascript
            graduation_date: certificationForm.graduationDate,
            teaching_experience: certificationForm.teachingExperience,
            specialty: certificationForm.subjects.join(','),
            introduction: certificationForm.personalStatement,
```

### 修改后
```javascript
            graduation_date: certificationForm.graduationDate,
            teaching_experience: certificationForm.teachingExperience,
            subjects: certificationForm.subjects.join(','),
            introduction: certificationForm.personalStatement,
```

## 验证方法
1. 打开教师认证页面
2. 填写完整表单信息，确保选择至少一个教学科目
3. 提交表单，确认不再出现"教授科目不能为空"的错误
4. 检查API响应，确认认证申请提交成功

## 修复日期
2025-08-15