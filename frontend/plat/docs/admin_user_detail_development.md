# 管理员用户详情页面开发文档

## 开发概述

将 `/System/Volumes/Data/webcode/service-edt-plat/frontend/src/views/admin/UserDetail.vue` 从占位页面开发为功能完整的用户详情管理界面。该页面用于展示平台用户的详细信息，并根据用户角色（学生/教师）提供不同的信息展示和操作功能。

## 页面结构重构

### 主要组件结构
1. 页面头部：显示用户详情标题和用户ID
2. 用户信息卡片：包含用户基本信息和角色相关详情
3. 标签页组件：
   - 详细信息标签页：展示用户个人信息及角色特定信息
   - 学习统计标签页（学生专属）：展示学习相关统计数据
   - 操作历史标签页：预留功能，将显示用户操作记录
4. 操作按钮区域：根据用户状态和角色提供不同操作

## 功能实现

### 1. 用户基本信息展示
- 头像和用户名显示
- 角色标识（管理员/教师/学生）
- 联系信息（邮箱、电话）
- 账号状态（活跃/禁用/待审核）
- 注册时间

### 2. 角色特定信息
- **教师信息**（当用户角色为教师时）：
  - 学历和教学经验
  - 专业领域
  - 认证状态
  - 个人简介
- **学生信息**（当用户角色为学生时）：
  - 年级和学习科目
  - 学习目标
  - 学习统计数据（已报名课程、学习时长等）
  - 平均成绩

### 3. 用户操作功能
- 启用/禁用用户账号
- 教师认证审核（通过/拒绝）

## 技术实现

### 1. 数据获取与集成
- 使用 `userAPI` 获取用户基本信息
- 根据用户角色动态获取教师或学生特定信息
- 对于学生角色，额外获取学习统计数据和平均成绩

### 2. 响应式设计
- 使用 Flexbox 和 Grid 布局实现自适应界面
- 标签页内容根据屏幕尺寸自动调整
- 统计数据卡片在不同设备上保持良好显示效果

### 3. 类型安全
- 使用 TypeScript 定义明确的数据类型
- 为 API 响应和组件状态提供类型接口
- 使用类型保护处理不同角色的条件渲染

### 4. 用户体验优化
- 添加加载状态指示器
- 表单和操作按钮的状态反馈
- 错误处理和提示信息
- 日期格式化和空值处理

## 关键功能代码示例

### 1. 用户信息获取
```typescript
// 获取用户信息
const getUserInfo = async () => {
  loading.value = true
  try {
    const response = await userAPI.getUserInfo(userId.value)
    userInfo.value = response.data

    // 根据用户角色获取额外信息
    if (userInfo.value.role === 'teacher') {
      await getTeacherInfo()
    } else if (userInfo.value.role === 'student') {
      await getStudentInfo()
      await getLearningStats()
      await getStudentAverageScore()
    }
  } catch (error) {
    ElMessage.error('获取用户信息失败')
    console.error('Failed to get user info:', error)
  } finally {
    loading.value = false
  }
}
```

### 2. 教师认证操作
```typescript
// 教师认证通过
const verifyTeacher = async () => {
  try {
    await userAPI.updateTeacherVerificationStatus(userId.value, { status: 'approved' })
    if (teacherInfo.value) {
      teacherInfo.value.certification_status = 'approved'
    }
    ElMessage.success('教师认证已通过')
  } catch (error) {
    ElMessage.error('更新教师认证状态失败')
    console.error('Failed to verify teacher:', error)
  }
}
```

### 3. 学习统计数据展示
```vue
<template>
  <div class="stats-container">
    <div class="stat-card">
      <div class="stat-value">{{ learningStats?.enrolled_courses || 0 }}</div>
      <div class="stat-label">已报名课程</div>
    </div>
    <div class="stat-card">
      <div class="stat-value">{{ learningStats?.learning_hours || 0 }}小时</div>
      <div class="stat-label">学习时长</div>
    </div>
    <div class="stat-card">
      <div class="stat-value">{{ learningStats?.completed_courses || 0 }}</div>
      <div class="stat-label">已完成课程</div>
    </div>
    <div class="stat-card">
      <div class="stat-value">{{ learningStats?.pending_assignments || 0 }}</div>
      <div class="stat-label">待完成作业</div>
    </div>
  </div>
</template>
```

## 使用的API接口

1. `userAPI.getUserInfo(userId)` - 获取用户基本信息
2. `userAPI.getTeacherInfo(userId)` - 获取教师详细信息
3. `userAPI.getStudentInfo(userId)` - 获取学生详细信息
4. `userAPI.getLearningStats(userId)` - 获取学生学习统计数据
5. `userAPI.getStudentAverageScore(userId)` - 获取学生平均成绩
6. `userAPI.updateTeacherVerificationStatus(userId, { status })` - 更新教师认证状态

## 待实现功能

1. 操作历史记录展示和筛选
2. 用户信息编辑功能
3. 学生成绩详情查看
4. 教师课程列表展示
5. 用户角色变更功能
6. 高级搜索和筛选
7. 导出用户数据功能