# 全局用户系统实现文档

## 功能概述
本文档详细记录了家教平台用户系统的前端实现方案，包括学生端和教师端的核心功能、组件设计、API集成和状态管理。

## 技术栈
- Vue.js 3.x
- TypeScript
- Vuex/Pinia
- Element Plus
- Axios

## 目录结构
```
src/
├── api/
│   └── user.ts              # 用户相关API
├── components/
│   ├── Student/             # 学生相关组件
│   ├── Teacher/             # 教师相关组件
│   └── Common/              # 通用组件
├── views/
│   ├── student/             # 学生端页面
│   ├── teacher/             # 教师端页面
│   └── auth/                # 认证页面
├── store/
│   └── modules/
│       ├── auth.ts          # 认证状态
│       └── user.ts          # 用户状态
└── utils/
    ├── auth.ts              # 认证工具
    └── request.ts           # 请求工具
```

## 核心功能实现

### 1. 用户认证系统

#### 登录功能
```typescript
// src/api/auth.ts
import request from '@/utils/request'

export interface LoginParams {
  username: string
  password: string
  captcha_id: string
  captcha_code: string
}

export interface LoginResult {
  access_token: string
  refresh_token: string
}

export const authAPI = {
  login: (data: LoginParams) => {
    return request<LoginResult>({
      url: '/api/v1/auth/login',
      method: 'post',
      data
    })
  },
  // 其他认证相关API...
}
```

#### 认证状态管理
```typescript
// src/store/modules/auth.ts
import { defineStore } from 'pinia'
import { authAPI, type LoginParams, type LoginResult } from '@/api/auth'

export interface UserInfo {
  id: string
  username: string
  email: string
  phone: string
  role: 'student' | 'teacher' | 'admin'
  avatar: string
  created_at: string
  updated_at: string
}

interface AuthState {
  isAuthenticated: boolean
  user: UserInfo | null
  token: string | null
  refreshToken: string | null
  permissions: string[]
}

export const useAuthStore = defineStore('auth', {
  state: (): AuthState => ({
    isAuthenticated: false,
    user: null,
    token: null,
    refreshToken: null,
    permissions: []
  }),
  
  actions: {
    // 登录
    async login(loginData: LoginParams) {
      try {
        const response = await authAPI.login(loginData)
        this.token = response.access_token
        this.refreshToken = response.refresh_token
        this.isAuthenticated = true
        
        // 获取用户信息
        await this.fetchUserInfo()
        
        return Promise.resolve(response)
      } catch (error) {
        console.error('Login error:', error)
        return Promise.reject(error)
      }
    },
    
    // 获取用户信息
    async fetchUserInfo() {
      try {
        const response = await authAPI.validateToken()
        const userInfo: UserInfo = response.data
        this.user = userInfo
        return userInfo
      } catch (error) {
        this.clearAuth()
        throw error
      }
    },
    
    // 清除认证信息
    clearAuth() {
      this.isAuthenticated = false
      this.user = null
      this.token = null
      this.refreshToken = null
      this.permissions = []
    }
  }
})
```

### 2. 学生端功能

#### 学生仪表板
```vue
<!-- src/views/student/Dashboard.vue -->
<template>
  <div class="student-dashboard">
    <el-card class="dashboard-card">
      <template #header>
        <div class="card-header">
          <span>学习进度概览</span>
        </div>
      </template>
      <div class="progress-container">
        <el-progress :percentage="learningProgress" type="dashboard" />
        <div class="progress-info">
          <p class="progress-text">{{ learningProgress }}% 完成</p>
          <p class="course-count">{{ enrolledCourses }} 门课程进行中</p>
        </div>
      </div>
    </el-card>
    
    <el-card class="dashboard-card">
      <template #header>
        <div class="card-header">
          <span>最近课程安排</span>
        </div>
      </template>
      <div class="schedule-container">
        <el-timeline :reverse="false">
          <el-timeline-item
            v-for="(item, index) in upcomingClasses"
            :key="index"
            :timestamp="formatDate(item.startTime)"
          >
            <el-card>
              <div class="class-info">
                <h4>{{ item.courseName }}</h4>
                <p>教师: {{ item.teacherName }}</p>
                <p>时间: {{ formatDateTime(item.startTime) }} - {{ formatDateTime(item.endTime) }}</p>
                <el-button size="small" type="primary" @click="joinClass(item.id)">
                  进入课堂
                </el-button>
              </div>
            </el-card>
          </el-timeline-item>
        </el-timeline>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useUserStore } from '@/store/modules/user'
import { userAPI } from '@/api/user'
import { formatDate, formatDateTime } from '@/utils/format'

const userStore = useUserStore()
const learningProgress = ref(0)
const enrolledCourses = ref(0)
const upcomingClasses = ref([])

onMounted(async () => {
  try {
    // 获取学习进度
    const progressData = await userAPI.getLearningProgress()
    learningProgress.value = progressData.progress
    enrolledCourses.value = progressData.enrolledCourses
    
    // 获取最近课程
    const scheduleData = await userAPI.getUpcomingClasses()
    upcomingClasses.value = scheduleData.classes
  } catch (error) {
    console.error('Failed to load dashboard data:', error)
  }
})

const joinClass = (classId: string) => {
  // 跳转到课堂页面
  window.location.href = `/student/class/${classId}`
}
</script>

<style scoped lang="scss">
.student-dashboard {
  padding: 20px;
  .dashboard-card {
    margin-bottom: 20px;
  }
  .progress-container {
    display: flex;
    align-items: center;
    justify-content: space-around;
    .progress-info {
      text-align: center;
      .progress-text {
        font-size: 24px;
        font-weight: bold;
        margin-bottom: 10px;
      }
      .course-count {
        color: #666;
      }
    }
  }
  .schedule-container {
    .class-info {
      h4 {
        margin-bottom: 10px;
      }
      p {
        margin-bottom: 5px;
        color: #666;
      }
      button {
        margin-top: 10px;
      }
    }
  }
}
</style>
```

### 3. 教师端功能

#### 教师资料设置
```vue
<!-- src/views/teacher/ProfileSetup.vue -->
<template>
  <div class="teacher-profile">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>教师资料设置</span>
        </div>
      </template>
      <el-form
        ref="profileFormRef"
        :model="profileForm"
        :rules="profileRules"
        label-width="120px"
        class="profile-form"
      >
        <el-form-item label="姓名">
          <el-input v-model="profileForm.name" placeholder="请输入姓名" />
        </el-form-item>
        <el-form-item label="头像">
          <div class="avatar-uploader">
            <el-upload
              class="avatar-upload"
              action="/api/v1/upload/avatar"
              :show-file-list="false"
              :on-success="handleAvatarSuccess"
              :before-upload="beforeAvatarUpload"
            >
              <img v-if="profileForm.avatar" :src="profileForm.avatar" class="avatar" />
              <div v-else class="avatar-placeholder">
                <i class="el-icon-plus avatar-upload-icon"></i>
              </div>
            </el-upload>
          </div>
        </el-form-item>
        <el-form-item label="教学科目">
          <el-select v-model="profileForm.subjectIds" multiple placeholder="请选择教学科目">
            <el-option
              v-for="subject in subjects"
              :key="subject.id"
              :label="subject.name"
              :value="subject.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="教学经验">
          <el-input-number
            v-model="profileForm.teachingExperience"
            :min="0"
            :max="50"
            label="年"
          />
        </el-form-item>
        <el-form-item label="自我介绍">
          <el-input
            v-model="profileForm.introduction"
            type="textarea"
            placeholder="请输入自我介绍"
            :rows="4"
          />
        </el-form-item>
        <el-form-item label="课时费">
          <el-input-number
            v-model="profileForm.hourlyRate"
            :min="50"
            :max="5000"
            label="元/小时"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="submitForm">保存设置</el-button>
          <el-button @click="resetForm">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/store/modules/user'
import { userAPI } from '@/api/user'

const userStore = useUserStore()
const profileFormRef = ref<InstanceType<typeof ElForm>>()
const subjects = ref([])

const profileForm = reactive({
  name: '',
  avatar: '',
  subjectIds: [],
  teachingExperience: 0,
  introduction: '',
  hourlyRate: 200
})

const profileRules = reactive({
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  subjectIds: [{ required: true, message: '请选择教学科目', trigger: 'change' }],
  teachingExperience: [{ required: true, message: '请输入教学经验', trigger: 'blur' }],
  hourlyRate: [{ required: true, message: '请输入课时费', trigger: 'blur' }]
})

onMounted(async () => {
  try {
    // 获取科目列表
    const subjectsData = await userAPI.getSubjects()
    subjects.value = subjectsData.subjects
    
    // 获取教师资料
    if (userStore.user?.role === 'teacher') {
      const profileData = await userAPI.getTeacherProfile()
      Object.assign(profileForm, profileData)
    }
  } catch (error) {
    console.error('Failed to load profile data:', error)
  }
})

const handleAvatarSuccess = (response: any) => {
  if (response.code === 200) {
    profileForm.avatar = response.data.url
    ElMessage.success('头像上传成功')
  } else {
    ElMessage.error('头像上传失败')
  }
}

const beforeAvatarUpload = (file: File) => {
  const isJPG = file.type === 'image/jpeg' || file.type === 'image/png'
  const isLt2M = file.size / 1024 / 1024 < 2

  if (!isJPG) {
    ElMessage.error('上传头像图片只能是 JPG/PNG 格式!')
  }
  if (!isLt2M) {
    ElMessage.error('上传头像图片大小不能超过 2MB!')
  }
  return isJPG && isLt2M
}

const submitForm = async () => {
  try {
    await profileFormRef.value?.validate()
    const response = await userAPI.updateTeacherProfile(profileForm)
    if (response.code === 200) {
      ElMessage.success('资料保存成功')
      // 更新用户信息
      await userStore.fetchUserInfo()
    }
  } catch (error: any) {
    if (error.name === 'ValidationError') {
      return
    }
    ElMessage.error('资料保存失败')
    console.error('Failed to save profile:', error)
  }
}

const resetForm = () => {
  profileFormRef.value?.resetFields()
}
</script>

<style scoped lang="scss">
.teacher-profile {
  padding: 20px;
  .profile-form {
    margin-top: 20px;
  }
  .avatar-uploader {
    .avatar-upload {
      display: block;
      width: 150px;
      height: 150px;
      border-radius: 50%;
      overflow: hidden;
      .avatar {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }
      .avatar-placeholder {
        width: 100%;
        height: 100%;
        background-color: #f0f0f0;
        display: flex;
        align-items: center;
        justify-content: center;
        .avatar-upload-icon {
          font-size: 28px;
          color: #8c939d;
        }
      }
    }
  }
}
</style>
```

## API集成

### 用户相关API
```typescript
// src/api/user.ts
import request from '@/utils/request'

export interface StudentProfile {
  id: string
  studentId: string
  name: string
  avatar: string
  grade: string
  learningGoals: string[]
  createdAt: string
  updatedAt: string
}

export interface TeacherProfile {
  id: string
  teacherId: string
  name: string
  avatar: string
  subjectIds: string[]
  teachingExperience: number
  introduction: string
  hourlyRate: number
  certificationStatus: 'pending' | 'approved' | 'rejected'
  createdAt: string
  updatedAt: string
}

export const userAPI = {
  // 获取学生资料
  getStudentProfile: () => {
    return request<StudentProfile>({
      url: '/api/v1/students/profile',
      method: 'get'
    })
  },
  
  // 更新学生资料
  updateStudentProfile: (data: Partial<StudentProfile>) => {
    return request({
      url: '/api/v1/students/profile',
      method: 'put',
      data
    })
  },
  
  // 获取教师资料
  getTeacherProfile: () => {
    return request<TeacherProfile>({
      url: '/api/v1/teachers/profile',
      method: 'get'
    })
  },
  
  // 更新教师资料
  updateTeacherProfile: (data: Partial<TeacherProfile>) => {
    return request({
      url: '/api/v1/teachers/profile',
      method: 'put',
      data
    })
  },
  
  // 获取学习进度
  getLearningProgress: () => {
    return request({
      url: '/api/v1/students/progress',
      method: 'get'
    })
  },
  
  // 获取最近课程
  getUpcomingClasses: () => {
    return request({
      url: '/api/v1/students/schedule',
      method: 'get'
    })
  },
  
  // 获取科目列表
  getSubjects: () => {
    return request({
      url: '/api/v1/subjects',
      method: 'get'
    })
  }
}
```

## 状态管理

### 用户状态管理
```typescript
// src/store/modules/user.ts
import { defineStore } from 'pinia'
import { userAPI, type StudentProfile, type TeacherProfile } from '@/api/user'
import { useAuthStore } from './auth'

export interface UserState {
  studentProfile: StudentProfile | null
  teacherProfile: TeacherProfile | null
  subjects: any[]
}

export const useUserStore = defineStore('user', {
  state: (): UserState => ({
    studentProfile: null,
    teacherProfile: null,
    subjects: []
  }),
  
  getters: {
    isStudent: (state) => {
      const authStore = useAuthStore()
      return authStore.user?.role === 'student'
    },
    isTeacher: (state) => {
      const authStore = useAuthStore()
      return authStore.user?.role === 'teacher'
    }
  },
  
  actions: {
    // 获取用户资料
    async fetchUserProfile() {
      try {
        const authStore = useAuthStore()
        if (authStore.user?.role === 'student') {
          const studentProfile = await userAPI.getStudentProfile()
          this.studentProfile = studentProfile
        } else if (authStore.user?.role === 'teacher') {
          const teacherProfile = await userAPI.getTeacherProfile()
          this.teacherProfile = teacherProfile
        }
      } catch (error) {
        console.error('Failed to fetch user profile:', error)
        throw error
      }
    },
    
    // 获取科目列表
    async fetchSubjects() {
      try {
        const subjectsData = await userAPI.getSubjects()
        this.subjects = subjectsData.subjects
      } catch (error) {
        console.error('Failed to fetch subjects:', error)
      }
    }
  }
})
```

## 实现难点及解决方案

### 1. 角色权限控制
- **问题**: 不同角色(学生、教师、管理员)拥有不同的页面和功能权限
- **解决方案**: 
  1. 使用路由守卫结合用户角色进行权限控制
  2. 在组件中根据用户角色动态渲染内容
  3. 使用Pinia状态管理存储用户权限信息

### 2. 文件上传处理
- **问题**: 头像上传和证书上传需要处理预览、压缩和错误情况
- **解决方案**: 
  1. 使用Element Plus的上传组件结合自定义逻辑
  2. 上传前进行文件类型和大小验证
  3. 上传成功后更新状态和显示预览

### 3. 表单验证
- **问题**: 复杂表单需要进行多字段验证和错误提示
- **解决方案**: 
  1. 使用Element Plus的表单验证功能
  2. 结合TypeScript接口定义增强类型安全
  3. 自定义验证规则处理复杂验证场景

## 后续优化方向
1. 添加表单数据本地缓存，防止意外刷新丢失
2. 实现资料修改的增量更新，减少网络请求
3. 优化大文件上传体验，添加分片上传功能
4. 增加用户行为分析，提供个性化推荐
5. 实现多语言支持，满足不同地区用户需求