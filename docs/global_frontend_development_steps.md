# 线下家教平台前端开发步骤文档

## 一、项目概述
本项目是一个线下家教平台，支持用户注册认证为老师或学生，发布和接受家教任务，进行在线面试，以及完成交易流程等功能。

## 二、技术栈选择
- 前端框架：Vue.js 3
- UI组件库：Element Plus
- 状态管理：Pinia
- 路由：Vue Router
- HTTP客户端：Axios
- 地图定位：高德地图API/百度地图API
- 视频会议：腾讯会议SDK
- 构建工具：Vite

## 三、项目结构规划
```
frontend/
├── src/
│   ├── api/              # API请求封装
│   ├── assets/           # 静态资源
│   ├── components/       # 公共组件
│   ├── hooks/            # 自定义钩子
│   ├── layout/           # 布局组件
│   ├── router/           # 路由配置
│   ├── store/            # 状态管理
│   ├── types/            # 类型定义
│   ├── utils/            # 工具函数
│   ├── views/            # 页面组件
│   │   ├── auth/         # 认证相关页面
│   │   ├── teacher/      # 老师相关页面
│   │   ├── student/      # 学生相关页面
│   │   ├── task/         # 任务相关页面
│   │   └── meeting/      # 会议相关页面
│   ├── App.vue
│   └── main.ts
├── public/
├── index.html
├── package.json
└── vite.config.ts
```

## 四、页面与路由设计
1. **认证模块**
   - 注册页面 (`/register`)
   - 登录页面 (`/login`)
   - 身份选择页面 (`/identity-select`)
   - 老师认证页面 (`/teacher-certification`)
   - 学生认证页面 (`/student-certification`)

2. **首页与信息展示**
   - 首页 (`/`)
   - 老师列表页 (`/teachers`)
   - 老师详情页 (`/teacher/:id`)
   - 任务列表页 (`/tasks`)
   - 任务详情页 (`/task/:id`)

3. **任务发布与管理**
   - 学生发布任务页 (`/student/task/create`)
   - 老师发布任务页 (`/teacher/task/create`)
   - 我的任务列表页 (`/my-tasks`)
   - 任务管理页 (`/task/:id/manage`)

4. **沟通与面试**
   - 消息列表页 (`/messages`)
   - 聊天详情页 (`/message/:userId`)
   - 腾讯会议页面 (`/meeting/:roomId`)

5. **交易流程**
   - 任务接单页 (`/task/:id/accept`)
   - 签到页面 (`/task/:id/checkin`)
   - 交易确认页 (`/task/:id/confirm`)

## 五、核心功能开发步骤

### 1. 用户认证系统
```typescript
// src/router/index.ts
import { createRouter, createWebHistory } from 'vue-router'
import RegisterView from '../views/auth/RegisterView.vue'
import LoginView from '../views/auth/LoginView.vue'
// ...其他导入

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/register', component: RegisterView },
    { path: '/login', component: LoginView },
    // ...其他路由
  ]
})

export default router
```

### 2. 老师信息展示功能
```vue
<!-- src/views/teachers/TeacherListView.vue -->
<template>
  <div class="teacher-list-container">
    <el-card v-for="teacher in teachers" :key="teacher.id" shadow="hover">
      <div class="teacher-info">
        <img :src="teacher.avatar" alt="Teacher Avatar" class="avatar">
        <div class="teacher-details">
          <h3>{{ teacher.name }}</h3>
          <p>{{ teacher.subject }} | {{ teacher.education }}</p>
          <p>{{ teacher.experience }}年教学经验</p>
          <div class="rating">
            <el-rate :value="teacher.rating" disabled></el-rate>
            <span>{{ teacher.rating }}</span>
          </div>
        </div>
      </div>
      <el-button @click="viewTeacherDetail(teacher.id)">查看详情</el-button>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getTeachers } from '@/api/teacher'

type Teacher = {
  id: number
  name: string
  avatar: string
  subject: string
  education: string
  experience: number
  rating: number
}

const teachers = ref<Teacher[]>([])
const router = useRouter()

onMounted(async () => {
  try {
    const res = await getTeachers()
    teachers.value = res.data
  } catch (error) {
    console.error('Failed to fetch teachers:', error)
  }
})

const viewTeacherDetail = (id: number) => {
  router.push(`/teacher/${id}`)
}
</script>
```

### 3. 任务发布功能
```vue
<!-- src/views/task/CreateTaskView.vue -->
<template>
  <el-card shadow="hover">
    <template #header>
      <div class="card-header">
        <span>发布任务</span>
      </div>
    </template>
    <el-form ref="taskForm" :model="taskForm" :rules="rules">
      <el-form-item label="任务标题" prop="title">
        <el-input v-model="taskForm.title"></el-input>
      </el-form-item>
      <el-form-item label="任务类型" prop="type">
        <el-select v-model="taskForm.type">
          <el-option label="家教任务" value="tutoring"></el-option>
          <el-option label="教学任务" value="teaching"></el-option>
        </el-select>
      </el-form-item>
      <el-form-item label="学科" prop="subject">
        <el-input v-model="taskForm.subject"></el-input>
      </el-form-item>
      <el-form-item label="年级" prop="grade">
        <el-input v-model="taskForm.grade"></el-input>
      </el-form-item>
      <el-form-item label="时间" prop="time">
        <el-date-picker v-model="taskForm.time" type="datetime"></el-date-picker>
      </el-form-item>
      <el-form-item label="地点" prop="location">
        <el-input v-model="taskForm.location"></el-input>
        <el-button @click="locate">定位</el-button>
      </el-form-item>
      <el-form-item label="人数" prop="peopleCount">
        <el-input v-model="taskForm.peopleCount" type="number"></el-input>
      </el-form-item>
      <el-form-item label="金额" prop="amount">
        <el-input v-model="taskForm.amount" type="number"></el-input>
      </el-form-item>
      <el-form-item label="任务描述" prop="description">
        <el-input v-model="taskForm.description" type="textarea"></el-input>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="submitForm">发布任务</el-button>
      </el-form-item>
    </el-form>
  </el-card>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { createTask } from '@/api/task'

const router = useRouter()
const taskForm = reactive({
  title: '',
  type: 'tutoring',
  subject: '',
  grade: '',
  time: '',
  location: '',
  peopleCount: 1,
  amount: 0,
  description: ''
})

const rules = {
  title: [{ required: true, message: '请输入任务标题', trigger: 'blur' }],
  subject: [{ required: true, message: '请输入学科', trigger: 'blur' }],
  grade: [{ required: true, message: '请输入年级', trigger: 'blur' }],
  time: [{ required: true, message: '请选择时间', trigger: 'change' }],
  location: [{ required: true, message: '请输入地点', trigger: 'blur' }],
  peopleCount: [
    { required: true, message: '请输入人数', trigger: 'blur' },
    { type: 'number', min: 1, message: '人数至少为1', trigger: 'blur' }
  ],
  amount: [
    { required: true, message: '请输入金额', trigger: 'blur' },
    { type: 'number', min: 0, message: '金额不能为负', trigger: 'blur' }
  ],
  description: [{ required: true, message: '请输入任务描述', trigger: 'blur' }]
}

const taskFormRef = ref<any>(null)

const submitForm = async () => {
  taskFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      try {
        await createTask(taskForm)
        ElMessage({ message: '任务发布成功', type: 'success' })
        router.push('/my-tasks')
      } catch (error) {
        ElMessage({ message: '任务发布失败', type: 'error' })
        console.error('Failed to create task:', error)
      }
    }
  })
}

const locate = () => {
  // 调用地图API进行定位
  // 这里简化处理
  ElMessage({ message: '定位功能开发中', type: 'info' })
}
</script>
```

### 4. 任务接单功能
```typescript
// src/api/task.ts
import axios from 'axios'

export const acceptTask = async (taskId: number) => {
  return axios.post(`/api/tasks/${taskId}/accept`)
}

export const getTaskDetail = async (taskId: number) => {
  return axios.get(`/api/tasks/${taskId}`)
}
```

### 5. 腾讯会议集成
```typescript
// src/utils/meeting.ts
import * as TRTC from 'trtc-js-sdk'

export const initMeeting = async (roomId: string, userId: string) => {
  // 初始化腾讯云TRTC
  const client = TRTC.createClient({
    sdkAppID: import.meta.env.VITE_TENCENT_SDK_APP_ID,
    userID: userId,
    userSig: await generateUserSig(userId),
    mode: 'rtc'
  })

  await client.join({ roomID: roomId })
  return client
}

const generateUserSig = async (userId: string) => {
  // 调用后端API生成UserSig
  const res = await fetch(`/api/tencent/generate-sig?userId=${userId}`)
  const data = await res.json()
  return data.userSig
}
```

### 6. 签到与交易完成确认
```vue
<!-- src/views/task/CheckinView.vue -->
<template>
  <el-card shadow="hover">
    <template #header>
      <div class="card-header">
        <span>任务签到</span>
      </div>
    </template>
    <div class="task-info">
      <h3>{{ task.title }}</h3>
      <p>时间: {{ formatDate(task.time) }}</p>
      <p>地点: {{ task.location }}</p>
      <p>状态: {{ getStatusText(task.status) }}</p>
    </div>
    <div class="checkin-section" v-if="task.status === 'pending'">
      <el-button type="primary" @click="checkin">签到</el-button>
      <p class="tips">请到达指定地点后进行签到</p>
    </div>
    <div class="verification-section" v-if="task.status === 'in_progress'">
      <h4>学生验证码</h4>
      <el-input v-model="verificationCode" placeholder="请输入学生提供的验证码"></el-input>
      <el-button type="primary" @click="confirmTask">确认完成</el-button>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getTaskDetail, checkinTask, confirmTask } from '@/api/task'
import { ElMessage } from 'element-plus'

const route = useRoute()
const taskId = Number(route.params.id)
const task = ref<any>(null)
const verificationCode = ref('')

onMounted(async () => {
  try {
    const res = await getTaskDetail(taskId)
    task.value = res.data
  } catch (error) {
    console.error('Failed to fetch task detail:', error)
  }
})

const formatDate = (dateStr: string) => {
  const date = new Date(dateStr)
  return date.toLocaleString()
}

const getStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    'pending': '待签到',
    'in_progress': '进行中',
    'completed': '已完成',
    'cancelled': '已取消'
  }
  return statusMap[status] || status
}

const checkin = async () => {
  try {
    await checkinTask(taskId)
    ElMessage({ message: '签到成功', type: 'success' })
    // 刷新任务状态
    const res = await getTaskDetail(taskId)
    task.value = res.data
  } catch (error) {
    ElMessage({ message: '签到失败', type: 'error' })
    console.error('Failed to checkin:', error)
  }
}

const confirmTask = async () => {
  if (!verificationCode.value) {
    ElMessage({ message: '请输入验证码', type: 'warning' })
    return
  }

  try {
    await confirmTask(taskId, { verificationCode: verificationCode.value })
    ElMessage({ message: '确认成功', type: 'success' })
    // 刷新任务状态
    const res = await getTaskDetail(taskId)
    task.value = res.data
  } catch (error) {
    ElMessage({ message: '确认失败', type: 'error' })
    console.error('Failed to confirm task:', error)
  }
}
</script>
```

## 六、API接口设计

### 1. 用户认证相关
- POST `/api/auth/register` - 用户注册
- POST `/api/auth/login` - 用户登录
- POST `/api/auth/certify-teacher` - 老师认证
- POST `/api/auth/certify-student` - 学生认证

### 2. 老师相关
- GET `/api/teachers` - 获取老师列表
- GET `/api/teachers/:id` - 获取老师详情

### 3. 任务相关
- GET `/api/tasks` - 获取任务列表
- GET `/api/tasks/:id` - 获取任务详情
- POST `/api/tasks` - 创建任务
- POST `/api/tasks/:id/accept` - 接受任务
- POST `/api/tasks/:id/checkin` - 签到
- POST `/api/tasks/:id/confirm` - 确认完成

### 4. 消息与沟通
- GET `/api/messages` - 获取消息列表
- GET `/api/messages/:userId` - 获取与指定用户的聊天记录
- POST `/api/messages` - 发送消息

### 5. 腾讯会议相关
- POST `/api/tencent/create-meeting` - 创建会议
- GET `/api/tencent/generate-sig` - 生成UserSig

## 七、开发与测试流程
1. 环境搭建
   - 安装Node.js和npm
   - 克隆项目代码
   - 安装依赖：`npm install`
   - 启动开发服务器：`npm run dev`

2. 代码规范
   - 使用ESLint进行代码检查
   - 遵循Vue.js风格指南
   - 代码提交前进行格式化

3. 测试策略
   - 单元测试：Jest
   - 端到端测试：Cypress
   - 测试覆盖率目标：≥80%

4. 部署流程
   - 构建生产代码：`npm run build`
   - 部署到测试环境
   - 部署到生产环境

## 八、安全与性能优化
1. 安全措施
   - 防止XSS攻击
   - 防止CSRF攻击
   - 敏感数据加密
   - 接口权限控制

2. 性能优化
   - 代码分割
   - 图片懒加载
   - 缓存策略
   - 首屏加载优化

## 九、项目进度计划
1. 阶段一（2周）：基础架构搭建与认证模块
2. 阶段二（3周）：老师信息展示与任务发布功能
3. 阶段三（2周）：任务接单与沟通功能
4. 阶段四（2周）：腾讯会议集成
5. 阶段五（2周）：签到与交易完成确认
6. 阶段六（1周）：测试与优化
7. 阶段七（1周）：部署与上线

以上是线下家教平台前端开发的详细步骤文档，涵盖了项目概述、技术栈选择、项目结构规划、页面与路由设计、核心功能开发步骤、API接口设计、开发与测试流程、安全与性能优化以及项目进度计划等方面。