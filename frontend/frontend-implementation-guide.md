# 前端开发实施指南

## 项目初始化

### 1. 创建项目

```bash
# 使用Vite创建Vue 3项目
npm create vue@latest frontend
cd frontend

# 或使用Vue CLI
vue create frontend
cd frontend
```

### 2. 安装依赖

```bash
# 核心依赖
npm install vue@^3.3.0 vue-router@^4.2.0 pinia@^2.1.0
npm install axios@^1.4.0 dayjs@^1.11.0

# UI组件库
npm install element-plus@^2.3.0 @element-plus/icons-vue@^2.1.0

# 开发依赖
npm install -D @vitejs/plugin-vue@^4.2.0
npm install -D vite@^4.3.0
npm install -D typescript@^5.0.0
npm install -D @typescript-eslint/parser@^5.59.0
npm install -D @typescript-eslint/eslint-plugin@^5.59.0
npm install -D eslint@^8.40.0
npm install -D eslint-plugin-vue@^9.11.0
npm install -D prettier@^2.8.0
npm install -D sass@^1.62.0

# 其他工具库
npm install echarts@^5.4.0 vue-echarts@^6.5.0
npm install socket.io-client@^4.6.0
npm install file-saver@^2.0.0
npm install pinia-plugin-persistedstate@^3.1.0
```

### 3. 配置文件设置

#### package.json
```json
{
  "name": "edt-platform-frontend",
  "version": "1.0.0",
  "description": "家教平台前端应用",
  "scripts": {
    "dev": "vite",
    "build": "vite build",
    "preview": "vite preview",
    "lint": "eslint src --ext .vue,.js,.ts",
    "lint:fix": "eslint src --ext .vue,.js,.ts --fix",
    "format": "prettier --write src/**/*.{vue,js,ts,json,css,scss}"
  },
  "dependencies": {
    // ... 依赖列表
  },
  "devDependencies": {
    // ... 开发依赖列表
  }
}
```

#### vite.config.js
```javascript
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
  css: {
    preprocessorOptions: {
      scss: {
        additionalData: `@import "@/assets/styles/variables.scss";`
      }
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
    assetsDir: 'assets',
    rollupOptions: {
      output: {
        chunkFileNames: 'js/[name]-[hash].js',
        entryFileNames: 'js/[name]-[hash].js',
        assetFileNames: '[ext]/[name]-[hash].[ext]'
      }
    }
  }
})
```

#### .eslintrc.js
```javascript
module.exports = {
  env: {
    browser: true,
    es2021: true,
    node: true
  },
  extends: [
    'eslint:recommended',
    '@vue/eslint-config-typescript',
    'plugin:vue/vue3-essential'
  ],
  parserOptions: {
    ecmaVersion: 'latest',
    sourceType: 'module'
  },
  plugins: ['vue'],
  rules: {
    'vue/multi-word-component-names': 'off',
    'no-unused-vars': 'warn',
    'no-console': process.env.NODE_ENV === 'production' ? 'warn' : 'off',
    'no-debugger': process.env.NODE_ENV === 'production' ? 'warn' : 'off'
  }
}
```

## 项目结构搭建

### 1. 创建基础目录结构

```bash
mkdir -p src/{api,assets/{images,styles,fonts},components/{Layout,Common,Auth,Course,Teacher,Student,Order,Charts},views/{auth,student,teacher,admin,common},router,store/modules,utils,hooks,plugins,directives}
```

### 2. 创建主要配置文件

#### src/main.js
```javascript
import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import store from './store'

// Element Plus
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'

// 全局样式
import '@/assets/styles/global.scss'

const app = createApp(App)

// 注册Element Plus图标
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

app.use(store)
app.use(router)
app.use(ElementPlus)

app.mount('#app')
```

#### src/App.vue
```vue
<template>
  <div id="app">
    <router-view />
  </div>
</template>

<script setup>
import { provide } from 'vue'
import { useAuthStore } from '@/store/modules/auth'

// 提供全局状态
const authStore = useAuthStore()
provide('authStore', authStore)
</script>

<style lang="scss">
#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  min-height: 100vh;
}
</style>
```

### 3. 环境变量配置

#### .env.development
```
NODE_ENV=development
VITE_APP_TITLE=家教平台
VITE_APP_BASE_API=http://localhost:8080
VITE_APP_AUTH_API=http://localhost:8081
VITE_APP_UPLOAD_URL=http://localhost:9000
VITE_APP_WS_URL=ws://localhost:8082
```

#### .env.production
```
NODE_ENV=production
VITE_APP_TITLE=家教平台
VITE_APP_BASE_API=https://api.edt-platform.com
VITE_APP_AUTH_API=https://api.edt-platform.com/auth-service
VITE_APP_UPLOAD_URL=https://cdn.edt-platform.com
VITE_APP_WS_URL=wss://ws.edt-platform.com
```

## 核心功能开发

### 1. HTTP请求封装

#### src/utils/request.js
```javascript
import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'
import router from '@/router'

const service = axios.create({
  baseURL: import.meta.env.VITE_APP_BASE_API,
  timeout: 15000
})

// 请求拦截器
service.interceptors.request.use(
  config => {
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers.Authorization = `Bearer ${authStore.token}`
    }
    return config
  },
  error => Promise.reject(error)
)

// 响应拦截器
service.interceptors.response.use(
  response => {
    const res = response.data
    if (res.code !== 200) {
      ElMessage.error(res.message || '请求失败')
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
    ElMessage.error(error.message || '网络错误')
    return Promise.reject(error)
  }
)

export default service
```

### 2. 路由配置

#### src/router/index.js
```javascript
import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'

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
  // ... 其他路由
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()
  
  // 设置页面标题
  document.title = to.meta.title ? `${to.meta.title} - 家教平台` : '家教平台'
  
  // 认证检查
  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    next({ path: '/login', query: { redirect: to.fullPath } })
    return
  }
  
  // 角色权限检查
  if (to.meta.role && to.meta.role !== authStore.userRole) {
    next('/403')
    return
  }
  
  next()
})

export default router
```

### 3. 状态管理

#### src/store/index.js
```javascript
import { createPinia } from 'pinia'
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate'

const pinia = createPinia()
pinia.use(piniaPluginPersistedstate)

export default pinia
```

#### src/store/modules/auth.js
```javascript
import { defineStore } from 'pinia'
import { authAPI } from '@/api/auth'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    isAuthenticated: false,
    user: null,
    token: null,
    refreshToken: null
  }),
  
  getters: {
    userRole: (state) => state.user?.role || '',
    isStudent: (state) => state.user?.role === 'student',
    isTeacher: (state) => state.user?.role === 'teacher',
    isAdmin: (state) => state.user?.role === 'admin'
  },
  
  actions: {
    async login(credentials) {
      const response = await authAPI.login(credentials)
      this.token = response.access_token
      this.refreshToken = response.refresh_token
      this.isAuthenticated = true
      await this.fetchUserInfo()
      return response
    },
    
    async logout() {
      try {
        await authAPI.logout()
      } finally {
        this.clearAuth()
      }
    },
    
    async fetchUserInfo() {
      const userInfo = await authAPI.validateToken()
      this.user = userInfo
      return userInfo
    },
    
    clearAuth() {
      this.isAuthenticated = false
      this.user = null
      this.token = null
      this.refreshToken = null
    }
  },
  
  persist: {
    key: 'auth',
    storage: localStorage,
    paths: ['token', 'refreshToken', 'user', 'isAuthenticated']
  }
})
```

## 组件开发指南

### 1. 组件开发原则

- **单一职责**: 每个组件只负责一个特定功能
- **可复用性**: 设计可在多处使用的组件
- **可配置性**: 通过props提供配置选项
- **事件驱动**: 通过事件与父组件通信

### 2. 组件开发模板

```vue
<template>
  <div class="component-name">
    <!-- 组件内容 -->
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'

// Props定义
const props = defineProps({
  title: {
    type: String,
    default: ''
  },
  data: {
    type: Array,
    default: () => []
  }
})

// Emits定义
const emit = defineEmits(['update', 'delete'])

// 响应式数据
const loading = ref(false)

// 计算属性
const computedData = computed(() => {
  return props.data.filter(item => item.active)
})

// 方法
const handleUpdate = (item) => {
  emit('update', item)
}

// 生命周期
onMounted(() => {
  // 初始化逻辑
})
</script>

<style lang="scss" scoped>
.component-name {
  // 组件样式
}
</style>
```

### 3. 公共组件示例

#### 数据表格组件 (src/components/Common/DataTable.vue)
```vue
<template>
  <div class="data-table">
    <div class="table-header" v-if="showHeader">
      <div class="title">{{ title }}</div>
      <div class="actions">
        <slot name="actions"></slot>
      </div>
    </div>
    
    <el-table
      :data="data"
      :loading="loading"
      v-bind="$attrs"
      @selection-change="handleSelectionChange"
    >
      <slot></slot>
    </el-table>
    
    <div class="table-footer" v-if="showPagination">
      <el-pagination
        :current-page="currentPage"
        :page-size="pageSize"
        :total="total"
        :page-sizes="pageSizes"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  title: String,
  data: Array,
  loading: Boolean,
  showHeader: {
    type: Boolean,
    default: true
  },
  showPagination: {
    type: Boolean,
    default: true
  },
  currentPage: {
    type: Number,
    default: 1
  },
  pageSize: {
    type: Number,
    default: 10
  },
  total: {
    type: Number,
    default: 0
  },
  pageSizes: {
    type: Array,
    default: () => [10, 20, 50, 100]
  }
})

const emit = defineEmits(['selection-change', 'size-change', 'current-change'])

const handleSelectionChange = (selection) => {
  emit('selection-change', selection)
}

const handleSizeChange = (size) => {
  emit('size-change', size)
}

const handleCurrentChange = (page) => {
  emit('current-change', page)
}
</script>

<style lang="scss" scoped>
.data-table {
  .table-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;
    
    .title {
      font-size: 18px;
      font-weight: 600;
    }
  }
  
  .table-footer {
    margin-top: 20px;
    display: flex;
    justify-content: flex-end;
  }
}
</style>
```

## 样式规范

### 1. SCSS变量定义

#### src/assets/styles/variables.scss
```scss
// 颜色变量
$primary-color: #409eff;
$success-color: #67c23a;
$warning-color: #e6a23c;
$danger-color: #f56c6c;
$info-color: #909399;

// 文字颜色
$text-primary: #303133;
$text-regular: #606266;
$text-secondary: #909399;
$text-placeholder: #c0c4cc;

// 边框颜色
$border-base: #dcdfe6;
$border-light: #e4e7ed;
$border-lighter: #ebeef5;
$border-extra-light: #f2f6fc;

// 背景颜色
$bg-color: #ffffff;
$bg-color-page: #f2f3f5;
$bg-color-overlay: rgba(255, 255, 255, 0.9);

// 间距
$spacing-xs: 4px;
$spacing-sm: 8px;
$spacing-md: 16px;
$spacing-lg: 24px;
$spacing-xl: 32px;

// 字体大小
$font-size-xs: 12px;
$font-size-sm: 14px;
$font-size-md: 16px;
$font-size-lg: 18px;
$font-size-xl: 20px;

// 圆角
$border-radius-sm: 2px;
$border-radius-md: 4px;
$border-radius-lg: 6px;
$border-radius-xl: 8px;

// 阴影
$box-shadow-light: 0 2px 4px rgba(0, 0, 0, 0.12), 0 0 6px rgba(0, 0, 0, 0.04);
$box-shadow-base: 0 2px 4px rgba(0, 0, 0, 0.12), 0 0 6px rgba(0, 0, 0, 0.12);
$box-shadow-dark: 0 4px 8px rgba(0, 0, 0, 0.12), 0 0 6px rgba(0, 0, 0, 0.12);
```

### 2. 全局样式

#### src/assets/styles/global.scss
```scss
@import './variables.scss';

// 重置样式
* {
  box-sizing: border-box;
}

html, body {
  margin: 0;
  padding: 0;
  font-family: 'Helvetica Neue', Helvetica, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', SimSun, sans-serif;
  font-size: $font-size-md;
  color: $text-primary;
  background-color: $bg-color-page;
}

// 链接样式
a {
  color: $primary-color;
  text-decoration: none;
  
  &:hover {
    opacity: 0.8;
  }
}

// 滚动条样式
::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}

::-webkit-scrollbar-track {
  background: $bg-color;
}

::-webkit-scrollbar-thumb {
  background: $border-base;
  border-radius: 3px;
  
  &:hover {
    background: $text-placeholder;
  }
}

// 通用类
.text-center { text-align: center; }
.text-left { text-align: left; }
.text-right { text-align: right; }

.flex { display: flex; }
.flex-center { display: flex; align-items: center; justify-content: center; }
.flex-between { display: flex; align-items: center; justify-content: space-between; }

.mb-sm { margin-bottom: $spacing-sm; }
.mb-md { margin-bottom: $spacing-md; }
.mb-lg { margin-bottom: $spacing-lg; }

.mt-sm { margin-top: $spacing-sm; }
.mt-md { margin-top: $spacing-md; }
.mt-lg { margin-top: $spacing-lg; }
```

## 测试策略

### 1. 单元测试配置

```bash
npm install -D @vue/test-utils vitest jsdom
```

#### vitest.config.js
```javascript
import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'

export default defineConfig({
  plugins: [vue()],
  test: {
    environment: 'jsdom'
  },
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src')
    }
  }
})
```

### 2. 组件测试示例

```javascript
import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import LoginForm from '@/components/Auth/LoginForm.vue'

test('LoginForm renders correctly', () => {
  const wrapper = mount(LoginForm)
  expect(wrapper.find('.login-form').exists()).toBe(true)
})

test('LoginForm validates input', async () => {
  const wrapper = mount(LoginForm)
  const usernameInput = wrapper.find('input[type="text"]')
  
  await usernameInput.setValue('')
  await usernameInput.trigger('blur')
  
  expect(wrapper.find('.error-message').text()).toBe('请输入用户名')
})
```

## 部署配置

### 1. Docker配置

#### Dockerfile
```dockerfile
# Build stage
FROM node:18-alpine as build-stage
WORKDIR /app
COPY package*.json ./
RUN npm ci --only=production
COPY . .
RUN npm run build

# Production stage
FROM nginx:alpine as production-stage
COPY --from=build-stage /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/nginx.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

#### nginx.conf
```nginx
server {
    listen 80;
    server_name localhost;
    root /usr/share/nginx/html;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api {
        proxy_pass http://backend:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml;
}
```

### 2. CI/CD配置

#### .github/workflows/deploy.yml
```yaml
name: Deploy Frontend

on:
  push:
    branches: [ main ]

jobs:
  build-and-deploy:
    runs-on: ubuntu-latest
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Setup Node.js
      uses: actions/setup-node@v3
      with:
        node-version: '18'
        cache: 'npm'
    
    - name: Install dependencies
      run: npm ci
    
    - name: Run tests
      run: npm run test
    
    - name: Build
      run: npm run build
    
    - name: Deploy
      run: |
        # 部署脚本
```

## 最佳实践

### 1. 代码质量
- 使用ESLint和Prettier保证代码风格一致
- 编写单元测试覆盖核心功能
- 使用TypeScript增强类型安全
- 定期进行代码审查

### 2. 性能优化
- 使用路由懒加载减少初始包大小
- 实现图片懒加载优化加载速度
- 合理使用缓存策略
- 优化打包配置减少资源大小

### 3. 用户体验
- 实现loading状态提升用户体验
- 添加错误边界处理异常情况
- 实现响应式设计适配不同设备
- 优化交互动画增强视觉效果

### 4. 安全考虑
- 实现CSRF防护
- 对用户输入进行验证和转义
- 使用HTTPS传输敏感数据
- 实现适当的权限控制

这个实施指南提供了从项目初始化到部署的完整流程，帮助开发团队快速启动并按照最佳实践进行开发。 