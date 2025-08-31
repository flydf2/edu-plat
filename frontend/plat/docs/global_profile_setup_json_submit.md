# ProfileSetup.vue 表单提交优化说明

## 修改背景
根据需求，我们需要确保ProfileSetup.vue文件使用JSON格式提交数据，并且所有文件都以URL字符串形式提交。

## 修改内容
1. **表单提交方式优化**：
   - 明确标注代码使用JSON格式提交数据
   - 添加了相关注释说明提交方式

2. **文件URL处理**：
   - 确保头像字段`avatar_url`以URL字符串形式提交
   - 确保证书URL字段`certificate_urls`以字符串数组形式提交
   - 为`certificate_urls`添加默认值`[]`，防止可能的null值

3. **类型安全优化**：
   - 修复了`userAPI.updateTeacherInfo`调用中用户ID的类型问题，添加了`Number()`转换确保传入的是数字类型

## 代码修改对比
```diff
// 提交表单
const submitForm = async () => {
  try {
    await profileFormRef.value?.validate()
    
    // 分离用户信息和教师信息
    const userInfo: UpdateUserInfoParams = {
      real_name: profileForm.real_name,
      avatar_url: profileForm.avatar_url
    }
    
    // 更新用户基本信息
    await userAPI.updateUserInfo(userInfo)
    
    // 更新教师特定信息
    const teacherInfo = {
      real_name: profileForm.real_name,
      education: profileForm.education,
      major: profileForm.major,
      university: profileForm.university,
      experience_years: profileForm.experience_years,
      subjects: profileForm.subjects,
      introduction: profileForm.introduction,
      hourly_rate: profileForm.hourly_rate,
      location: profileForm.location,
      certificate_urls: profileForm.certificate_urls,
      education_details: profileForm.education_details,
      certificates: profileForm.certificates,
      awards: profileForm.awards,
      teaching_experiences: profileForm.teaching_experiences,
      specialties: profileForm.specialties,
      languages: profileForm.languages,
      research_interests: profileForm.research_interests,
      teaching_philosophy: profileForm.teaching_philosophy,
      teaching_style: profileForm.teaching_style,
      publications: profileForm.publications,
      timezone: profileForm.timezone,
      availability: profileForm.availability,
      linkedin: profileForm.linkedin,
      website: profileForm.website
    }
    
    await userAPI.updateTeacherInfo(userStore.user?.id || 0, teacherInfo)
    ElMessage.success('资料保存成功')
    
    // 更新用户信息
    await userStore.fetchUserInfo()
  } catch (error: any) {
    if (error.name === 'ValidationError') {
      return
    }
    ElMessage.error('资料保存失败')
    console.error('Failed to save profile:', error)
  }
}
```

修改后：

```diff
// 提交表单 - 使用JSON格式提交数据，所有文件均以URL字符串形式提交
const submitForm = async () => {
  try {
    await profileFormRef.value?.validate()
    
    // 分离用户信息和教师信息
    const userInfo: UpdateUserInfoParams = {
      real_name: profileForm.real_name,
      avatar_url: profileForm.avatar_url  // 头像以URL字符串形式提交
    }
    
    // 更新用户基本信息 (使用JSON格式)
    await userAPI.updateUserInfo(userInfo)
    
    // 更新教师特定信息 (使用JSON格式)
    const teacherInfo = {
      real_name: profileForm.real_name,
      education: profileForm.education,
      major: profileForm.major,
      university: profileForm.university,
      experience_years: profileForm.experience_years,
      subjects: profileForm.subjects,
      introduction: profileForm.introduction,
      hourly_rate: profileForm.hourly_rate,
      location: profileForm.location,
      certificate_urls: profileForm.certificate_urls || [],  // 证书URL以字符串数组形式提交
      education_details: profileForm.education_details,
      certificates: profileForm.certificates,
      awards: profileForm.awards,
      teaching_experiences: profileForm.teaching_experiences,
      specialties: profileForm.specialties,
      languages: profileForm.languages,
      research_interests: profileForm.research_interests,
      teaching_philosophy: profileForm.teaching_philosophy,
      teaching_style: profileForm.teaching_style,
      publications: profileForm.publications,
      timezone: profileForm.timezone,
      availability: profileForm.availability,
      linkedin: profileForm.linkedin,
      website: profileForm.website
    }
    
    await userAPI.updateTeacherInfo(Number(userStore.user?.id) || 0, teacherInfo)
    ElMessage.success('资料保存成功')
    
    // 更新用户信息
    await userStore.fetchUserInfo()
  } catch (error: any) {
    if (error.name === 'ValidationError') {
      return
    }
    ElMessage.error('资料保存失败')
    console.error('Failed to save profile:', error)
  }
}
```

## 结论
通过以上修改，ProfileSetup.vue文件现在明确使用JSON格式提交数据，并且所有文件相关字段都以URL字符串形式提交。同时修复了潜在的类型问题，提高了代码的健壮性。