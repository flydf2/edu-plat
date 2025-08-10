# 用户服务 API 实现记录

## 创建日期
2023-10-15

## 创建目的
实现用户服务相关的前端API接口，包括用户信息管理、教师认证和学生信息管理等功能，为前端页面提供数据交互支持。

## 实现的API接口列表

### 1. 用户信息管理
- `getUserProfile`: 获取当前用户信息
- `updateUserProfile`: 更新用户信息
- `uploadAvatar`: 上传用户头像

### 2. 教师管理
- `applyTeacherCertification`: 教师认证申请
- `getTeacherProfile`: 获取教师详情
- `updateTeacherProfile`: 更新教师信息
- `getTeacherList`: 获取教师列表
- `getTeacherById`: 获取指定教师信息

### 3. 学生管理
- `getStudentProfile`: 获取学生详情
- `updateStudentProfile`: 更新学生信息
- `getStudentList`: 获取学生列表

## 数据类型定义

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

### UpdateUserInfoParams
```typescript
interface UpdateUserInfoParams {
  real_name?: string
  avatar_url?: string
  gender?: number
  birth_date?: string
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
  teaching_experience: string
  specialty: string
  introduction: string
  certification_status: string
  created_at: string
  updated_at: string
}
```

### TeacherCertificationParams
```typescript
interface TeacherCertificationParams {
  real_name: string
  education: string
  teaching_experience: string
  specialty: string
  introduction: string
  id_card_front: string
  id_card_back: string
  qualification_certificate: string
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
}
```

### UpdateStudentInfoParams
```typescript
interface UpdateStudentInfoParams {
  real_name?: string
  avatar_url?: string
  grade?: string
  subjects?: string[]
  learning_goals?: string
}
```

## 接口实现说明
所有API接口均使用封装的`request`函数发送HTTP请求，并根据后端API文档定义了相应的请求参数和返回类型。接口遵循RESTful设计风格，使用不同的HTTP方法表示不同的操作类型。

## 使用示例
```typescript
// 获取用户信息示例
import { userAPI } from '@/api/user'

async function fetchUserInfo() {
  try {
    const response = await userAPI.getUserProfile()
    console.log('用户信息:', response.data)
    return response.data
  } catch (error) {
    console.error('获取用户信息失败:', error)
    throw error
  }
}
```

## 后续建议
1. 根据实际需求补充更多用户服务相关的API接口
2. 添加接口调用的错误处理和重试机制
3. 实现请求参数的验证逻辑
4. 考虑添加缓存机制，减少重复请求
5. 完善单元测试和集成测试