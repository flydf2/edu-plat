# 家教平台前端技术实现规范

## API接口封装

### 基础请求配置

```javascript
// src/utils/request.js
import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'
import router from '@/router'

// 创建axios实例
const service = axios.create({
  baseURL: process.env.VUE_APP_BASE_API || 'http://localhost:8080',
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// 请求拦截器
service.interceptors.request.use(
  config => {
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers['Authorization'] = `Bearer ${authStore.token}`
    }
    return config
  },
  error => {
    console.error('Request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
service.interceptors.response.use(
  response => {
    const res = response.data
    
    // 统一处理响应格式
    if (res.code !== 200) {
      ElMessage.error(res.message || '请求失败')
      
      // Token过期处理
      if (res.code === 401) {
        const authStore = useAuthStore()
        authStore.logout()
        router.push('/login')
      }
      
      return Promise.reject(new Error(res.message || '请求失败'))
    }
    
    return res.data
  },
  error => {
    console.error('Response error:', error)
    ElMessage.error(error.message || '网络错误')
    return Promise.reject(error)
  }
)

export default service
```

### API模块封装

```javascript
// src/api/auth.js
import request from '@/utils/request'

export const authAPI = {
  // 获取验证码
  getCaptcha() {
    return request({
      url: '/api/v1/auth/captcha',
      method: 'get'
    })
  },
  
  // 验证验证码
  verifyCaptcha(data) {
    return request({
      url: '/api/v1/auth/verify-captcha',
      method: 'post',
      data
    })
  },
  
  // 用户登录
  login(data) {
    return request({
      url: '/api/v1/auth/login',
      method: 'post',
      data
    })
  },
  
  // 用户登出
  logout() {
    return request({
      url: '/api/v1/auth/logout',
      method: 'post'
    })
  },
  
  // 刷新令牌
  refreshToken(refreshToken) {
    return request({
      url: '/api/v1/auth/refresh',
      method: 'post',
      data: { refresh_token: refreshToken }
    })
  },
  
  // 验证令牌
  validateToken() {
    return request({
      url: '/api/v1/auth/validate',
      method: 'get'
    })
  }
}

// src/api/user.js
import request from '@/utils/request'

export const userAPI = {
  // 用户注册
  register(data) {
    return request({
      url: '/users/register',
      method: 'post',
      data
    })
  },
  
  // 获取用户信息
  getUserById(id) {
    return request({
      url: `/users/${id}`,
      method: 'get'
    })
  },
  
  // 更新用户信息
  updateUser(id, data) {
    return request({
      url: `/users/${id}`,
      method: 'put',
      data
    })
  },
  
  // 上传头像
  uploadAvatar(id, avatarUrl) {
    return request({
      url: `/users/${id}/avatar`,
      method: 'post',
      data: { avatar_url: avatarUrl }
    })
  },
  
  // 获取用户列表
  getUserList(params) {
    return request({
      url: '/users',
      method: 'get',
      params
    })
  },
  
  // 删除用户
  deleteUser(id) {
    return request({
      url: `/users/${id}`,
      method: 'delete'
    })
  }
}

// src/api/teacher.js
import request from '@/utils/request'

export const teacherAPI = {
  // 教师认证申请
  submitCertification(id, data) {
    return request({
      url: `/teachers/${id}/certification`,
      method: 'post',
      data
    })
  },
  
  // 获取教师详情
  getTeacherProfile(id) {
    return request({
      url: `/teachers/${id}/profile`,
      method: 'get'
    })
  },
  
  // 更新教师信息
  updateTeacherProfile(id, data) {
    return request({
      url: `/teachers/${id}/profile`,
      method: 'put',
      data
    })
  },
  
  // 获取教师列表
  getTeacherList(params) {
    return request({
      url: '/teachers',
      method: 'get',
      params
    })
  },
  
  // 更新教师认证状态
  updateVerificationStatus(id, data) {
    return request({
      url: `/teachers/${id}/verification`,
      method: 'put',
      data
    })
  },
  
  // 通过ID获取教师信息
  getTeacherById(id) {
    return request({
      url: `/teachers/${id}`,
      method: 'get'
    })
  }
}

// src/api/student.js
import request from '@/utils/request'

export const studentAPI = {
  // 获取学生详情
  getStudentProfile(id) {
    return request({
      url: `/students/${id}/profile`,
      method: 'get'
    })
  },
  
  // 更新学生信息
  updateStudentProfile(id, data) {
    return request({
      url: `/students/${id}/profile`,
      method: 'put',
      data
    })
  },
  
  // 获取学生列表
  getStudentList(params) {
    return request({
      url: '/students',
      method: 'get',
      params
    })
  }
}
```

## 状态管理实现（Pinia）

```javascript
// src/store/index.js
import { createPinia } from 'pinia'
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate'

const pinia = createPinia()
pinia.use(piniaPluginPersistedstate)

export default pinia

// src/store/modules/auth.js
import { defineStore } from 'pinia'
import { authAPI } from '@/api/auth'
import { userAPI } from '@/api/user'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    isAuthenticated: false,
    user: null,
    token: null,
    refreshToken: null,
    permissions: []
  }),
  
  getters: {
    isStudent: (state) => state.user?.role === 'student',
    isTeacher: (state) => state.user?.role === 'teacher',
    isAdmin: (state) => state.user?.role === 'admin',
    userName: (state) => state.user?.username || '',
    userRole: (state) => state.user?.role || ''
  },
  
  actions: {
    // 登录
    async login(loginData) {
      try {
        const response = await authAPI.login(loginData)
        this.token = response.access_token
        this.refreshToken = response.refresh_token
        this.isAuthenticated = true
        
        // 获取用户信息
        await this.fetchUserInfo()
        
        return Promise.resolve(response)
      } catch (error) {
        return Promise.reject(error)
      }
    },
    
    // 登出
    async logout() {
      try {
        await authAPI.logout()
      } catch (error) {
        console.error('Logout error:', error)
      } finally {
        this.clearAuth()
      }
    },
    
    // 获取用户信息
    async fetchUserInfo() {
      try {
        const userInfo = await authAPI.validateToken()
        this.user = userInfo
        return userInfo
      } catch (error) {
        this.clearAuth()
        throw error
      }
    },
    
    // 刷新令牌
    async refreshTokenAction() {
      try {
        const response = await authAPI.refreshToken(this.refreshToken)
        this.token = response.access_token
        this.refreshToken = response.refresh_token
        return response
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
  },
  
  persist: {
    key: 'auth',
    storage: localStorage,
    paths: ['token', 'refreshToken', 'user', 'isAuthenticated']
  }
})

// src/store/modules/user.js
import { defineStore } from 'pinia'
import { userAPI, teacherAPI, studentAPI } from '@/api'

export const useUserStore = defineStore('user', {
  state: () => ({
    profile: null,
    teacherProfile: null,
    studentProfile: null,
    userList: [],
    teacherList: [],
    studentList: []
  }),
  
  getters: {
    currentProfile: (state) => {
      const authStore = useAuthStore()
      if (authStore.isTeacher) return state.teacherProfile
      if (authStore.isStudent) return state.studentProfile
      return state.profile
    }
  },
  
  actions: {
    // 获取用户资料
    async fetchUserProfile(id) {
      try {
        this.profile = await userAPI.getUserById(id)
        return this.profile
      } catch (error) {
        throw error
      }
    },
    
    // 获取教师资料
    async fetchTeacherProfile(id) {
      try {
        this.teacherProfile = await teacherAPI.getTeacherProfile(id)
        return this.teacherProfile
      } catch (error) {
        throw error
      }
    },
    
    // 获取学生资料
    async fetchStudentProfile(id) {
      try {
        this.studentProfile = await studentAPI.getStudentProfile(id)
        return this.studentProfile
      } catch (error) {
        throw error
      }
    },
    
    // 更新用户信息
    async updateUserProfile(id, data) {
      try {
        const result = await userAPI.updateUser(id, data)
        this.profile = result
        return result
      } catch (error) {
        throw error
      }
    },
    
    // 获取用户列表
    async fetchUserList(params) {
      try {
        const result = await userAPI.getUserList(params)
        this.userList = result.list
        return result
      } catch (error) {
        throw error
      }
    }
  }
})
```

## 路由配置

```javascript
// src/router/index.js
import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import studentRoutes from './student'
import teacherRoutes from './teacher'
import adminRoutes from './admin'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: () => import('@/views/common/Home.vue'),
    meta: { title: '首页' }
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/Login.vue'),
    meta: { title: '登录', guest: true }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/auth/Register.vue'),
    meta: { title: '注册', guest: true }
  },
  
  // 学生端路由
  {
    path: '/student',
    component: () => import('@/components/Layout/StudentLayout.vue'),
    meta: { requiresAuth: true, role: 'student' },
    children: studentRoutes
  },
  
  // 教师端路由
  {
    path: '/teacher',
    component: () => import('@/components/Layout/TeacherLayout.vue'),
    meta: { requiresAuth: true, role: 'teacher' },
    children: teacherRoutes
  },
  
  // 管理员路由
  {
    path: '/admin',
    component: () => import('@/components/Layout/AdminLayout.vue'),
    meta: { requiresAuth: true, role: 'admin' },
    children: adminRoutes
  },
  
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/common/NotFound.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    return savedPosition || { top: 0 }
  }
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()
  
  // 设置页面标题
  document.title = to.meta.title ? `${to.meta.title} - 家教平台` : '家教平台'
  
  // 检查是否需要认证
  if (to.meta.requiresAuth) {
    if (!authStore.isAuthenticated) {
      next({
        path: '/login',
        query: { redirect: to.fullPath }
      })
      return
    }
    
    // 检查角色权限
    if (to.meta.role && to.meta.role !== authStore.userRole) {
      next('/403')
      return
    }
  }
  
  // 已登录用户访问登录/注册页面，重定向到对应首页
  if (to.meta.guest && authStore.isAuthenticated) {
    const role = authStore.userRole
    next(`/${role}/dashboard`)
    return
  }
  
  next()
})

export default router

// src/router/student.js
export default [
  {
    path: 'dashboard',
    name: 'StudentDashboard',
    component: () => import('@/views/student/Dashboard.vue'),
    meta: { title: '学生仪表板' }
  },
  {
    path: 'courses',
    name: 'StudentCourses',
    component: () => import('@/views/student/CourseList.vue'),
    meta: { title: '课程列表' }
  },
  {
    path: 'courses/:id',
    name: 'CourseDetail',
    component: () => import('@/views/student/CourseDetail.vue'),
    meta: { title: '课程详情' }
  },
  {
    path: 'orders',
    name: 'StudentOrders',
    component: () => import('@/views/student/OrderList.vue'),
    meta: { title: '我的订单' }
  },
  {
    path: 'profile',
    name: 'StudentProfile',
    component: () => import('@/views/student/Profile.vue'),
    meta: { title: '个人资料' }
  }
]
```

## 公共组件示例

```vue
<!-- src/components/Auth/LoginForm.vue -->
<template>
  <el-card class="login-form">
    <div class="login-header">
      <h2>用户登录</h2>
      <p>欢迎回到家教平台</p>
    </div>
    
    <el-form
      ref="loginFormRef"
      :model="loginForm"
      :rules="loginRules"
      @submit.prevent="handleLogin"
    >
      <el-form-item prop="username">
        <el-input
          v-model="loginForm.username"
          placeholder="请输入用户名"
          prefix-icon="User"
          size="large"
        />
      </el-form-item>
      
      <el-form-item prop="password">
        <el-input
          v-model="loginForm.password"
          type="password"
          placeholder="请输入密码"
          prefix-icon="Lock"
          size="large"
          show-password
        />
      </el-form-item>
      
      <el-form-item prop="captcha">
        <div class="captcha-wrapper">
          <el-input
            v-model="loginForm.captcha_code"
            placeholder="请输入验证码"
            prefix-icon="Key"
            size="large"
          />
          <div class="captcha-image" @click="refreshCaptcha">
            <img v-if="captchaImage" :src="captchaImage" alt="验证码" />
            <span v-else>点击获取</span>
          </div>
        </div>
      </el-form-item>
      
      <el-form-item>
        <el-button
          type="primary"
          size="large"
          :loading="loading"
          @click="handleLogin"
          style="width: 100%"
        >
          登录
        </el-button>
      </el-form-item>
    </el-form>
    
    <div class="login-footer">
      <router-link to="/register">还没有账号？立即注册</router-link>
    </div>
  </el-card>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'
import { authAPI } from '@/api/auth'

const router = useRouter()
const authStore = useAuthStore()

const loginFormRef = ref(null)
const loading = ref(false)
const captchaImage = ref('')

const loginForm = reactive({
  username: '',
  password: '',
  captcha_id: '',
  captcha_code: ''
})

const loginRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度至少6位', trigger: 'blur' }
  ],
  captcha_code: [
    { required: true, message: '请输入验证码', trigger: 'blur' }
  ]
}

// 获取验证码
const getCaptcha = async () => {
  try {
    const response = await authAPI.getCaptcha()
    captchaImage.value = `data:image/png;base64,${response.image_base64}`
    loginForm.captcha_id = response.captcha_id
  } catch (error) {
    ElMessage.error('获取验证码失败')
  }
}

// 刷新验证码
const refreshCaptcha = () => {
  getCaptcha()
}

// 处理登录
const handleLogin = async () => {
  if (!loginFormRef.value) return
  
  await loginFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    loading.value = true
    
    try {
      await authStore.login(loginForm)
      ElMessage.success('登录成功')
      
      // 根据用户角色跳转
      const role = authStore.userRole
      router.push(`/${role}/dashboard`)
      
    } catch (error) {
      ElMessage.error(error.message || '登录失败')
      refreshCaptcha() // 刷新验证码
    } finally {
      loading.value = false
    }
  })
}

onMounted(() => {
  getCaptcha()
})
</script>

<style lang="scss" scoped>
.login-form {
  width: 400px;
  margin: 0 auto;
  
  .login-header {
    text-align: center;
    margin-bottom: 30px;
    
    h2 {
      color: #409eff;
      margin-bottom: 10px;
    }
    
    p {
      color: #999;
      font-size: 14px;
    }
  }
  
  .captcha-wrapper {
    display: flex;
    gap: 10px;
    
    .el-input {
      flex: 1;
    }
    
    .captcha-image {
      width: 120px;
      height: 40px;
      border: 1px solid #dcdfe6;
      border-radius: 4px;
      cursor: pointer;
      display: flex;
      align-items: center;
      justify-content: center;
      
      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }
      
      span {
        color: #999;
        font-size: 12px;
      }
    }
  }
  
  .login-footer {
    text-align: center;
    margin-top: 20px;
    
    a {
      color: #409eff;
      text-decoration: none;
      
      &:hover {
        text-decoration: underline;
      }
    }
  }
}
</style>
```

## 表单验证工具

```javascript
// src/utils/validate.js
export const validateRules = {
  // 用户名验证
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 50, message: '用户名长度在3到50个字符', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_]+$/, message: '用户名只能包含字母、数字和下划线', trigger: 'blur' }
  ],
  
  // 邮箱验证
  email: [
    { required: true, message: '请输入邮箱地址', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ],
  
  // 密码验证
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '密码长度在6到20个字符', trigger: 'blur' }
  ],
  
  // 手机号验证
  phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ],
  
  // 真实姓名验证
  realName: [
    { required: true, message: '请输入真实姓名', trigger: 'blur' },
    { max: 50, message: '姓名长度不能超过50个字符', trigger: 'blur' }
  ],
  
  // 年龄验证
  age: [
    { required: true, message: '请输入年龄', trigger: 'blur' },
    { type: 'number', min: 5, max: 22, message: '年龄必须在5-22岁之间', trigger: 'blur' }
  ]
}

// 自定义验证函数
export const customValidators = {
  // 确认密码验证
  confirmPassword: (password) => {
    return (rule, value, callback) => {
      if (value === '') {
        callback(new Error('请再次输入密码'))
      } else if (value !== password) {
        callback(new Error('两次输入密码不一致'))
      } else {
        callback()
      }
    }
  },
  
  // 课时费验证
  hourlyRate: (rule, value, callback) => {
    if (value === '') {
      callback(new Error('请输入课时费'))
    } else if (isNaN(value) || value < 0) {
      callback(new Error('课时费必须是正数'))
    } else {
      callback()
    }
  }
}
```

## 工具函数

```javascript
// src/utils/format.js
import dayjs from 'dayjs'

// 日期格式化
export const formatDate = (date, format = 'YYYY-MM-DD') => {
  return dayjs(date).format(format)
}

export const formatDateTime = (date) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

// 相对时间
export const formatRelativeTime = (date) => {
  return dayjs(date).fromNow()
}

// 价格格式化
export const formatPrice = (price) => {
  return `¥${parseFloat(price).toFixed(2)}`
}

// 数字格式化
export const formatNumber = (num) => {
  return new Intl.NumberFormat('zh-CN').format(num)
}

// 手机号脱敏
export const maskPhone = (phone) => {
  if (!phone) return ''
  return phone.replace(/(\d{3})\d{4}(\d{4})/, '$1****$2')
}

// 邮箱脱敏
export const maskEmail = (email) => {
  if (!email) return ''
  const [username, domain] = email.split('@')
  const maskedUsername = username.substring(0, 2) + '****'
  return `${maskedUsername}@${domain}`
}

// 状态标签映射
export const statusTagMap = {
  active: { text: '活跃', type: 'success' },
  inactive: { text: '非活跃', type: 'info' },
  pending: { text: '待审核', type: 'warning' },
  approved: { text: '已通过', type: 'success' },
  rejected: { text: '已拒绝', type: 'danger' }
}

// 角色映射
export const roleMap = {
  student: '学生',
  teacher: '教师',
  admin: '管理员'
}

// 科目映射
export const subjectMap = {
  math: '数学',
  english: '英语',
  physics: '物理',
  chemistry: '化学',
  biology: '生物',
  history: '历史',
  geography: '地理',
  politics: '政治'
}
```

## 环境配置

```javascript
// .env.development
NODE_ENV=development
VUE_APP_BASE_API=http://localhost:8080
VUE_APP_AUTH_API=http://localhost:8081
VUE_APP_UPLOAD_URL=http://localhost:9000

// .env.production
NODE_ENV=production
VUE_APP_BASE_API=https://api.edt-platform.com
VUE_APP_AUTH_API=https://api.edt-platform.com/auth-service
VUE_APP_UPLOAD_URL=https://cdn.edt-platform.com

// vite.config.js
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src')
    }
  },
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
      },
      '/auth': {
        target: 'http://localhost:8081',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/auth/, '/api/v1/auth')
      }
    }
  },
  build: {
    outDir: 'dist',
    assetsDir: 'static',
    rollupOptions: {
      output: {
        chunkFileNames: 'static/js/[name]-[hash].js',
        entryFileNames: 'static/js/[name]-[hash].js',
        assetFileNames: 'static/[ext]/[name]-[hash].[ext]'
      }
    }
  }
})
```

## 性能优化配置

```javascript
// 路由懒加载
const routes = [
  {
    path: '/student/dashboard',
    component: () => import(/* webpackChunkName: "student" */ '@/views/student/Dashboard.vue')
  }
]

// 组件懒加载
export default {
  components: {
    AsyncComponent: () => import('@/components/AsyncComponent.vue')
  }
}

// 图片懒加载
import VueLazyload from 'vue-lazyload'

app.use(VueLazyload, {
  preLoad: 1.3,
  error: '/static/images/error.png',
  loading: '/static/images/loading.gif',
  attempt: 1
})
```

这个技术规范文档提供了详细的代码实现示例，涵盖了前端开发的各个方面，包括API封装、状态管理、路由配置、组件开发、工具函数等，为前端开发提供了具体的技术指导。 