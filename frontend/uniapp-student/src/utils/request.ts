import axios from 'axios'

// 创建 axios 实例
const service = axios.create({
  baseURL: import.meta.env.VITE_APP_BASE_API || '/',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 重试配置
const MAX_RETRIES = 3
const RETRY_DELAY = 1000 // 毫秒

// 请求拦截器
service.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
service.interceptors.response.use(
  (response) => {
    const res = response.data
    
    // 检查响应状态
    // 如果响应有code字段，检查是否为200
    if (res && typeof res === 'object' && 'code' in res) {
      if (res.code !== 200) {
        // 处理错误
        const errorMessage = res.message || '请求失败'
        console.error('Request error:', errorMessage)
        return Promise.reject(new Error(errorMessage))
      }
      
      // 如果响应有data字段，返回data
      if ('data' in res) {
        return res.data
      }
    }
    
    // 直接返回响应数据（适用于直接返回数组或对象的情况）
    return res
  },
  async (error) => {
    // 处理网络错误
    if (error.response) {
      const status = error.response.status
      
      // 401 未授权，清除 token 并跳转登录
      if (status === 401) {
        localStorage.removeItem('token')
        window.location.href = '/auth/login'
      }
      
      // 其他错误处理
      const errorMessage = error.response.data?.message || '网络错误'
      console.error('Response error:', errorMessage)
    } else {
      console.error('Network error:', error.message || '网络错误')
    }
    
    // 重试逻辑
    const config = error.config
    if (!config || !config.retry) {
      config.retry = 0
    }
    
    if (config.retry < MAX_RETRIES && error.message.includes('timeout') || error.code === 'ECONNABORTED') {
      config.retry++
      console.log(`Request retry ${config.retry}/${MAX_RETRIES}...`)
      
      // 等待一段时间后重试
      await new Promise(resolve => setTimeout(resolve, RETRY_DELAY))
      
      return service(config)
    }
    
    return Promise.reject(error)
  }
)

export default service
