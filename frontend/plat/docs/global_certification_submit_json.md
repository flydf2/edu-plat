# 教师认证表单提交方式修改记录

## 修改背景
将教师认证表单的数据提交方式从FormData格式改为JSON格式，并将文件上传方式从直接上传文件对象改为使用文件URL字符串。

## 修改内容
1. 将`submitCertification`函数中的FormData创建和数据追加替换为JSON对象构建
2. 添加了身份证号、毕业院校、专业和毕业时间等之前未提交的字段
3. 将文件上传从提交File对象改为提交文件URL字符串
4. 调整了API调用参数类型转换

## 代码修改详情
```typescript
// 修改前
const formData = new FormData()
formData.append('real_name', certificationForm.realName)
formData.append('education', certificationForm.education)
formData.append('teaching_experience', certificationForm.teachingExperience)
formData.append('specialty', certificationForm.subjects.join(','))
formData.append('introduction', certificationForm.personalStatement)

// 添加文件
if (certificateFiles.value.length >= 1) {
  formData.append('id_card_front', certificateFiles.value[0].file)
}
if (certificateFiles.value.length >= 2) {
  formData.append('id_card_back', certificateFiles.value[1].file)
}
if (certificateFiles.value.length >= 3) {
  formData.append('qualification_certificate', certificateFiles.value[2].file)
}

// 修改后
const formData = {
  real_name: certificationForm.realName,
  id_card: certificationForm.idCard,
  education: certificationForm.education,
  school: certificationForm.school,
  major: certificationForm.major,
  graduation_date: certificationForm.graduationDate,
  teaching_experience: certificationForm.teachingExperience,
  specialty: certificationForm.subjects.join(','),
  introduction: certificationForm.personalStatement,
  // 文件URL字符串
  id_card_front_url: certificateFiles.value.length >= 1 ? certificateFiles.value[0].url : '',
  id_card_back_url: certificateFiles.value.length >= 2 ? certificateFiles.value[1].url : '',
  qualification_certificate_url: certificateFiles.value.length >= 3 ? certificateFiles.value[2].url : ''
}
```

## 实现说明
1. 表单数据现在以JSON对象形式构建，包含了更多的个人信息字段
2. 文件上传部分不再提交File对象，而是使用文件的URL字符串
3. 对于可能不存在的文件，设置了空字符串作为默认值
4. 保持了与后端API的类型转换兼容

## 修改日期
"+new Date().toLocaleDateString('zh-CN')+"