# 学生个人资料页面 API 集成记录

## 概述
本文档记录了 `/src/views/student/Profile.vue` 文件从模拟数据到真实 API 数据的集成过程，包括所使用的 API 接口、实现细节和待改进事项。

## API 集成内容

### 1. 导入 API 和类型定义
在文件开头导入了 `userAPI` 对象，用于调用用户相关的 API 接口：
```typescript
import { userAPI } from '@/api/user'
```

### 2. 用户信息加载
将 `loadUserInfo` 函数从模拟数据实现更新为调用真实 API：
- 使用 `userAPI.getUserProfile()` 获取用户信息
- 实现了 API 响应数据处理（字段映射、默认值设置、性别转换）
- 添加了错误处理逻辑（错误日志记录和用户提示）

```typescript
const loadUserInfo = () => {
  userAPI.getUserProfile()
    .then(response => {
      const data = response.data
      userInfo.value = {
        id: data.id,
        name: data.real_name || '',
        nickname: data.nickname || '',
        avatar: data.avatar_url || defaultAvatar,
        gender: data.gender === 1 ? 'male' : data.gender === 2 ? 'female' : '',
        birthDate: data.birth_date || '',
        phone: data.phone || '',
        bio: data.bio || '',
        email: data.email || ''
      }

      // 初始化表单数据
      profileForm.name = userInfo.value.name
      profileForm.nickname = userInfo.value.nickname
      profileForm.gender = userInfo.value.gender
      profileForm.birthDate = userInfo.value.birthDate
      profileForm.phone = userInfo.value.phone
      profileForm.bio = userInfo.value.bio
    })
    .catch(error => {
      console.error('获取用户信息失败:', error)
      ElMessage.error('获取用户信息失败')
    })
}
```

### 3. 个人资料提交
将 `submitProfileForm` 函数从模拟实现更新为调用真实 API：
- 使用 `userAPI.updateUserInfo(updateData)` 更新用户信息
- 实现了表单数据到 API 参数的转换（特别是性别字段）
- 添加了成功/失败回调处理

```typescript
const submitProfileForm = () => {
  profileFormRef.value?.validate((valid) => {
    if (valid) {
      const updateData = {
        real_name: profileForm.name,
        avatar_url: userInfo.avatar,
        gender: profileForm.gender === 'male' ? 1 : profileForm.gender === 'female' ? 2 : 0,
        birth_date: profileForm.birthDate,
        phone: profileForm.phone,
        bio: profileForm.bio
      }

      userAPI.updateUserInfo(updateData)
        .then(response => {
          ElMessage.success('个人资料更新成功')
          // 更新用户信息
          userInfo.name = profileForm.name
          userInfo.nickname = profileForm.nickname
          userInfo.gender = profileForm.gender
          userInfo.birthDate = profileForm.birthDate
          userInfo.phone = profileForm.phone
          userInfo.bio = profileForm.bio
        })
        .catch(error => {
          console.error('更新个人资料失败:', error)
          ElMessage.error('更新个人资料失败')
        })
    }
  })
}
```

### 4. 头像上传
将 `handleAvatarUpload` 函数从模拟实现更新为调用真实 API：
- 使用 `userAPI.uploadAvatar(formData)` 上传头像文件
- 使用 `FormData` 处理文件上传
- 添加了成功/失败回调处理

```typescript
const handleAvatarUpload = (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (file) {
    const formData = new FormData()
    formData.append('avatar', file)

    userAPI.uploadAvatar(formData)
      .then(response => {
        userInfo.avatar = response.data.avatar_url
        ElMessage.success('头像上传成功')
      })
      .catch(error => {
        console.error('头像上传失败:', error)
        ElMessage.error('头像上传失败')
      })
  }
}
```

### 5. 学习统计加载
将 `loadLearningStats` 函数从模拟数据实现更新为调用真实 API：
- 使用 `userAPI.getLearningStats(userInfo.id)` 获取学习统计数据
- 添加了用户 ID 验证
- 实现了 API 响应数据处理和统计图表数据转换
- 课程进度和最近学习记录暂时保留模拟数据（待后续 API 支持）

```typescript
const loadLearningStats = () => {
  if (!userInfo.id) {
    return
  }

  userAPI.getLearningStats(userInfo.id)
    .then(response => {
      const statsData = response.data
      learningStats.value = [
        { label: '已完成课程', value: statsData.completed_courses, suffix: '门' },
        { label: '学习时长', value: statsData.learning_hours, suffix: '小时', precision: 1 },
        { label: '已报名课程', value: statsData.enrolled_courses, suffix: '门' },
        { label: '待完成作业', value: statsData.pending_assignments, suffix: '个' }
      ]

      // 课程进度和最近学习记录暂时使用模拟数据
      courseProgress.value = [
        { name: '高等数学基础', progress: 85 },
        { name: 'Python编程入门', progress: 60 },
        { name: '英语口语提升', progress: 100 },
        { name: '大学物理', progress: 40 }
      ]

      recentLearning.value = [
        { courseId: 1, courseName: '高等数学基础', lastLearnTime: '2023-06-20 14:30', progress: 85 },
        { courseId: 3, courseName: 'Python编程入门', lastLearnTime: '2023-06-19 16:45', progress: 60 },
        { courseId: 2, courseName: '英语口语提升', lastLearnTime: '2023-06-18 10:15', progress: 100 }
      ]
    })
    .catch(error => {
      console.error('获取学习统计失败:', error)
      ElMessage.error('获取学习统计失败')
    })
}
```

## 使用的 API 接口

1. `userAPI.getUserProfile()`: 获取用户个人资料
2. `userAPI.updateUserInfo(params)`: 更新用户信息
3. `userAPI.uploadAvatar(formData)`: 上传用户头像
4. `userAPI.getLearningStats(userId)`: 获取用户学习统计

## 待改进事项

1. 实现课程进度和最近学习记录的真实 API 集成
2. 添加修改密码功能的 API 集成
3. 优化错误处理和用户反馈
4. 添加数据加载状态指示器
5. 实现学习趋势图表的数据集成

## 总结
通过本次开发，Profile.vue 页面已成功从模拟数据迁移到真实 API 数据，实现了用户信息的获取与更新、头像上传和学习统计数据展示等功能。代码结构更加清晰，错误处理更加完善，用户体验得到提升。后续将继续完善剩余功能的 API 集成。