# 用户API集成文档

## 概述
`src/api/user.ts`文件定义了用户、教师和学生相关的API接口，提供了用户管理、认证、信息更新等功能。本文档将详细介绍这些API接口的使用方法和集成示例。

## API接口说明

### 用户认证相关接口

#### 1. 用户注册
```typescript
userAPI.register(data: { username: string, email: string, password: string, phone: string, role: string }): Promise<UserInfo>
```
- 功能：注册新用户
- 参数：
  - username: 用户名
  - email: 邮箱
  - password: 密码
  - phone: 手机号
  - role: 用户角色('student'或'teacher')
- 返回：注册成功的用户信息

#### 2. 用户登录
```typescript
userAPI.login(data: { username: string, password: string }): Promise<{ user: UserInfo, token: string }>
```
- 功能：用户登录
- 参数：
  - username: 用户名
  - password: 密码
- 返回：用户信息和token

#### 3. 获取用户信息
```typescript
userAPI.getUserInfo(id: number): Promise<UserInfo>
```
- 功能：根据ID获取用户信息
- 参数：
  - id: 用户ID
- 返回：用户信息

### 用户管理相关接口

#### 1. 获取用户列表
```typescript
userAPI.getUserList(params: { page: number, pageSize: number, role?: string, status?: string, ids?: number[] }): Promise<{ list: UserInfo[], total: number, page: number, size: number }>
```
- 功能：获取用户列表（支持分页和筛选）
- 参数：
  - page: 当前页码
  - pageSize: 每页数量
  - role: 用户角色(可选)
  - status: 用户状态(可选)
  - ids: 用户ID列表(可选)
- 返回：用户列表和分页信息

#### 2. 删除用户
```typescript
userAPI.deleteUser(id: number): Promise<null>
```
- 功能：删除用户
- 参数：
  - id: 用户ID
- 返回：无

#### 3. 获取用户个人资料
```typescript
userAPI.getUserProfile(): Promise<UserInfo>
```
- 功能：获取当前登录用户的个人资料
- 参数：无
- 返回：用户信息

#### 4. 更新用户信息
```typescript
userAPI.updateUserInfo(data: UpdateUserInfoParams): Promise<UserInfo>
```
- 功能：更新用户信息
- 参数：
  - data: 更新的用户信息（包含real_name、avatar_url、gender、birth_date等字段）
- 返回：更新后的用户信息

#### 5. 上传用户头像
```typescript
userAPI.uploadAvatar(file: FormData): Promise<{ avatar_url: string }>
```
- 功能：上传用户头像
- 参数：
  - file: 头像文件（FormData格式）
- 返回：上传后的头像URL

### 教师相关接口

#### 1. 教师认证
```typescript
userAPI.teacherCertification(data: TeacherCertificationParams): Promise<TeacherInfo>
```
- 功能：教师认证
- 参数：
  - data: 教师认证信息（包含real_name、education、teaching_experience等字段）
- 返回：教师信息

#### 2. 获取教师信息
```typescript
userAPI.getTeacherInfo(userId: number): Promise<TeacherInfo>
```
- 功能：获取教师信息
- 参数：
  - userId: 用户ID
- 返回：教师信息

#### 3. 获取教师列表
```typescript
userAPI.getTeacherList(params: { page: number, pageSize: number, certification_status?: string }): Promise<{ list: TeacherInfo[], total: number, page: number, size: number }>
```
- 功能：获取教师列表
- 参数：
  - page: 当前页码
  - pageSize: 每页数量
  - certification_status: 认证状态(可选)
- 返回：教师列表和分页信息

### 学生相关接口

#### 1. 获取学生信息
```typescript
userAPI.getStudentInfo(userId: number): Promise<StudentInfo>
```
- 功能：获取学生信息
- 参数：
  - userId: 用户ID
- 返回：学生信息

#### 2. 获取学生列表
```typescript
userAPI.getStudentList(params: { page: number, pageSize: number, grade?: string }): Promise<{ list: StudentInfo[], total: number, page: number, size: number }>
```
- 功能：获取学生列表
- 参数：
  - page: 当前页码
  - pageSize: 每页数量
  - grade: 年级(可选)
- 返回：学生列表和分页信息

#### 3. 获取学生学习统计
```typescript
userAPI.getLearningStats(studentId: number): Promise<{ enrolled_courses: number, learning_hours: number, completed_courses: number, pending_assignments: number }>
```
- 功能：获取学生学习统计
- 参数：
  - studentId: 学生ID
- 返回：学习统计信息

## 接口集成示例

### 在页面中使用用户API

以下是在Vue组件中使用`userAPI`的示例：

```vue
<template>
  <div class="profile-container">
    <div v-if="userInfo" class="user-info">
      <img :src="userInfo.avatar_url" alt="用户头像" class="avatar" />
      <h2>{{ userInfo.username }}</h2>
      <p>{{ userInfo.email }}</p>
    </div>
    <el-button @click="updateUserProfile">更新资料</el-button>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { userAPI, type UserInfo, type UpdateUserInfoParams } from '@/api/user'
import { ElMessage } from 'element-plus'

const userInfo = ref<UserInfo | null>(null)

// 获取用户资料
const fetchUserProfile = async () => {
  try {
    const data = await userAPI.getUserProfile()
    userInfo.value = data
  } catch (error) {
    ElMessage.error('获取用户资料失败')
    console.error('Failed to fetch user profile:', error)
  }
}

// 更新用户资料
const updateUserProfile = async () => {
  try {
    const updateData: UpdateUserInfoParams = {
      real_name: '张三',
      gender: 1
    }
    const data = await userAPI.updateUserInfo(updateData)
    userInfo.value = data
    ElMessage.success('更新资料成功')
  } catch (error) {
    ElMessage.error('更新资料失败')
    console.error('Failed to update user profile:', error)
  }
}

// 页面加载时获取用户资料
onMounted(() => {
  fetchUserProfile()
})
</script>
```

## 类型定义

`user.ts`文件中定义了以下主要类型：

### UserInfo
```typescript
interface UserInfo {
  id: number
  username: string
  email: string
  phone?: string
  role: string
  real_name?: string
  avatar_url?: string
  gender?: number
  birth_date?: string
  status: string
  created_at: string
}
```

### TeacherInfo
```typescript
interface TeacherInfo {
  id: number
  user_id: number
  real_name: string
  avatar_url?: string
  education: string
  major: string
  university: string
  experience_years: number
  subjects: string[]
  certificate_urls: string[]
  introduction: string
  hourly_rate: number
  location: string
  verification_status: string
  rating: number
  total_students: number
  total_hours: number
  created_at: string
  updated_at: string
}
```

### StudentInfo
```typescript
interface StudentInfo {
  id: number
  user_id: number
  real_name: string
  avatar_url?: string
  grade: string
  subjects: string[]
  learning_goals: string
  created_at: string
  updated_at: string
  email?: string
  phone?: string
  name?: string
  nickname?: string
  username?: string
}
```

## 错误处理

API调用可能会返回以下错误状态码：
- 401: 未授权，请重新登录
- 403: 权限不足
- 404: 请求资源不存在
- 500: 服务器内部错误

建议在调用API时使用try-catch捕获错误，并提供友好的错误提示。

## 最佳实践
1. 在组件挂载时获取用户信息
2. 使用TypeScript类型确保类型安全
3. 合理处理加载状态和错误信息
4. 对于频繁使用的用户信息，可以考虑使用Vuex或Pinia进行状态管理
5. 确保在调用需要认证的API时，用户已登录并携带有效token