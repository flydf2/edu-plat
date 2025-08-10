# 用户服务API前端实现文档

## 实现概述
本文档记录了用户服务API的前端实现细节，包括基础URL配置、专用axios实例创建、请求/响应拦截器配置以及各API接口的具体实现方法。

## 基础URL配置
用户服务API的基础URL通过环境变量`VITE_APP_USER_API`进行配置，当前开发环境下的值为：
```
VITE_APP_USER_API=http://localhost:8082
```

## 专用axios实例创建
为用户服务创建了专用的axios实例`userRequest`，配置如下：
```typescript
import axios from 'axios'
import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'

// 创建用户服务专用axios实例
const userRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_USER_API as string,
  timeout: 8000 // 8秒超时
})
```

## 请求拦截器
请求拦截器用于添加认证token和时间戳（避免缓存）：
```typescript
userRequest.interceptors.request.use(
  (config) => {
    // 添加token
    const token = getToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    // 添加时间戳避免缓存
    config.params = { ...config.params, _t: Date.now() }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)
```

## 响应拦截器
响应拦截器用于统一处理响应和错误：
```typescript
userRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    return res
  },
  (error) => {
    // 处理网络错误
    let errorMessage = '请求失败'
    if (error.response) {
      // 服务器返回了错误状态码
      const status = error.response.status
      switch (status) {
        case 401:
          errorMessage = '未授权，请重新登录'
          // 可以在这里添加跳转登录页的逻辑
          break
        case 403:
          errorMessage = '权限不足'
          break
        case 404:
          errorMessage = '请求资源不存在'
          break
        case 500:
          errorMessage = '服务器内部错误'
          break
        default:
          errorMessage = `请求失败，状态码: ${status}`
      }
    } else if (error.request) {
      // 请求已发送但未收到响应
      errorMessage = '请求超时'
    } else {
      // 设置请求时发生错误
      errorMessage = `请求错误: ${error.message}`
    }
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)
```

## API接口实现
用户服务API接口通过`userAPI`对象实现，包含以下方法：

### 1. 用户注册
```typescript
// 用户注册
register: (data: { username: string, email: string, password: string, phone: string, role: string }) => {
  return userRequest<{ data: UserInfo }>({
    url: '/api/v1/users/register',
    method: 'post',
    data
  })
}
```

### 2. 用户登录
```typescript
// 用户登录
login: (data: { username: string, password: string }) => {
  return userRequest<{ data: { user: UserInfo, token: string } }>({
    url: '/api/v1/users/login',
    method: 'post',
    data
  })
}
```

### 3. 获取用户信息
```typescript
// 获取用户信息
getUserProfile: () => {
  return userRequest<{ data: UserInfo }>({
    url: '/api/v1/users/profile',
    method: 'get'
  })
}
```

### 4. 获取指定用户信息
```typescript
// 获取指定用户信息
getUserInfo: (id: number) => {
  return userRequest<{ data: UserInfo }>({
    url: `/api/v1/users/${id}`,
    method: 'get'
  })
}
```

### 5. 更新用户信息
```typescript
// 更新用户信息
updateUserProfile: (data: UpdateUserInfoParams) => {
  return userRequest<{ data: UserInfo }>({
    url: '/api/v1/users/profile',
    method: 'put',
    data
  })
}
```

### 6. 上传头像
```typescript
// 上传头像
uploadAvatar: (formData: FormData) => {
  return userRequest<{ data: { avatar_url: string } }>({
    url: '/api/v1/users/:id/avatar',
    method: 'post',
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}
```

### 7. 用户列表
```typescript
// 用户列表
getUserList: (params: { page: number, page_size: number, role?: string, status?: string }) => {
  return userRequest<{ data: { list: UserInfo[], total: number, page: number, size: number } }>({
    url: '/api/v1/users',
    method: 'get',
    params
  })
}
```

### 8. 删除用户
```typescript
// 删除用户
deleteUser: (id: number) => {
  return userRequest<{ data: null }>({
    url: `/api/v1/users/${id}`,
    method: 'delete'
  })
}
```

### 9. 教师认证申请
```typescript
// 教师认证申请
applyTeacherCertification: (userId: number, data: TeacherCertificationParams) => {
  return userRequest<{ data: TeacherInfo }>({
    url: `/api/v1/teachers/${userId}/certification`,
    method: 'post',
    data
  })
}
```

### 10. 获取教师详情
```typescript
// 获取教师详情
getTeacherProfile: (userId: number) => {
  return userRequest<{ data: TeacherInfo }>({
    url: `/api/v1/teachers/${userId}`,
    method: 'get'
  })
}
```

### 11. 通过ID获取教师信息
```typescript
// 通过ID获取教师信息
getTeacherById: (id: number) => {
  return userRequest<{ data: TeacherInfo }>({
    url: `/api/v1/teachers/id/${id}`,
    method: 'get'
  })
}
```

### 12. 更新教师信息
```typescript
// 更新教师信息
updateTeacherProfile: (userId: number, data: Partial<TeacherInfo>) => {
  return userRequest<{ data: TeacherInfo }>({
    url: `/api/v1/teachers/${userId}`,
    method: 'put',
    data
  })
}
```

### 13. 更新教师认证状态
```typescript
// 更新教师认证状态
updateTeacherVerificationStatus: (userId: number, data: { status: string }) => {
  return userRequest<{ data: null }>({
    url: `/api/v1/teachers/${userId}/verification`,
    method: 'put',
    data
  })
}
```

### 14. 获取教师列表
```typescript
// 获取教师列表
getTeacherList: (params: { page: number, page_size: number, subjects?: string[], location?: string, min_rating?: number, max_hourly_rate?: number }) => {
  return userRequest<{ data: { list: TeacherInfo[], total: number, page: number, size: number } }>({
    url: '/api/v1/teachers',
    method: 'get',
    params
  })
}
```

### 15. 获取学生详情
```typescript
// 获取学生详情
getStudentProfile: (userId: number) => {
  return userRequest<{ data: StudentInfo }>({
    url: `/api/v1/students/${userId}`,
    method: 'get'
  })
}
```

### 16. 更新学生信息
```typescript
// 更新学生信息
updateStudentProfile: (userId: number, data: UpdateStudentInfoParams) => {
  return userRequest<{ data: StudentInfo }>({
    url: `/api/v1/students/${userId}`,
    method: 'put',
    data
  })
}
```

### 17. 获取学生列表
```typescript
// 获取学生列表
getStudentList: (params: { page: number, page_size: number, name?: string, age?: number, grade?: string, subject?: string }) => {
  return userRequest<{ data: { list: StudentInfo[], total: number, page: number, size: number } }>({
    url: '/api/v1/students',
    method: 'get',
    params
  })
}
```

## 数据模型
```typescript
// 用户信息接口
export interface UserInfo {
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

// 更新用户信息参数接口
export interface UpdateUserInfoParams {
  real_name?: string
  avatar_url?: string
  gender?: number
  birth_date?: string
}

// 教师信息接口
export interface TeacherInfo {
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

// 教师认证参数接口
export interface TeacherCertificationParams {
  real_name: string
  education: string
  teaching_experience: string
  specialty: string
  introduction: string
  id_card_front: string
  id_card_back: string
  qualification_certificate: string
}

// 学生信息接口
export interface StudentInfo {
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

// 更新学生信息参数接口
export interface UpdateStudentInfoParams {
  real_name?: string
  avatar_url?: string
  grade?: string
  subjects?: string[]
  learning_goals?: string
}
```

## 修改记录
- **创建时间**：2023-11-24
- **修改内容**：
  1. 在.env.development文件中添加用户服务环境变量`VITE_APP_USER_API=http://localhost:8082`
  2. 创建专用axios实例`userRequest`，配置基础URL为`VITE_APP_USER_API`
  3. 添加请求/响应拦截器
  4. 将所有用户相关API接口的`request`调用替换为`userRequest`调用
  5. 调整接口路径以符合后端API规范
  6. 添加了新的API接口：用户注册、登录、获取指定用户信息、用户列表、删除用户、更新教师认证状态等
  7. 更新了部分接口的参数和返回值类型以更准确地反映其功能