# API Authorization Header Update

## 修改概述
为API目录下的专用axios实例添加Authorization请求头，确保请求携带用户认证token。

## 修改详情

### 1. 修改文件
- `/src/api/auth.ts`
- `/src/api/course.ts`

### 2. 具体变更

#### 对auth.ts的修改
1. 导入useAuthStore:
```typescript
import { useAuthStore } from '@/store/modules/auth'
```

2. 在请求拦截器中添加Authorization头:
```typescript
// 请求拦截器
authRequest.interceptors.request.use(
  (config) => {
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers = config.headers || {}
      config.headers['Authorization'] = `Bearer ${authStore.token}`
    }
    // 添加时间戳避免缓存
    if (config.method === 'get') {
      config.params = {
        ...config.params,
        _t: Date.now()
      }
    }
    return config
  }
)
```

#### 对course.ts的修改
1. 导入useAuthStore:
```typescript
import { useAuthStore } from '@/store/modules/auth'
```

2. 在请求拦截器中添加Authorization头:
```typescript
// 请求拦截器
courseRequest.interceptors.request.use(
  (config) => {
    const authStore = useAuthStore()
    if (authStore.token) {
      config.headers = config.headers || {}
      config.headers['Authorization'] = `Bearer ${authStore.token}`
    }
    // 添加时间戳避免缓存
    if (config.method === 'get') {
      config.params = {
        ...config.params,
        _t: Date.now()
      }
    }
    return config
  }
)
```

## 原因
之前API请求没有携带认证token，导致需要认证的接口请求失败。参照`/src/utils/request.ts`中的实现，为专用axios实例添加相同的认证逻辑。

## 影响范围
- 所有通过authRequest发送的认证相关请求
- 所有通过courseRequest发送的课程相关请求

这些请求现在会自动携带用户认证token，确保对需要认证的后端API的正确访问。