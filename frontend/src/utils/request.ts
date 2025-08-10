import axios, { type AxiosInstance, type AxiosRequestConfig, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'
import router from '@/router'

// 创建axios实例
const service: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_APP_BASE_API,
  timeout: 8000, // 减少超时时间从15秒到8秒
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  },
  // 添加性能优化配置
  validateStatus: (status) => {
    return status >= 200 && status < 400
  }
})

// 重试配置
const MAX_RETRY_COUNT = 0
const RETRY_DELAY = 1000

// 重试函数
const retryRequest = (config: any, retryCount = 0): Promise<any> => {
  return new Promise((resolve) => {
    setTimeout(() => {
      resolve(service(config))
    }, RETRY_DELAY * retryCount)
  })
}

// 请求拦截器
service.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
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
  },
  (error) => {
    console.error('Request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
service.interceptors.response.use(
  (response: AxiosResponse) => {
    console.log(response)

    const res = response.data
    
    // 对验证码接口特殊处理
    if (response.config.url === '/api/v1/auth/captcha') {
      return res
    }
      return res

    console.info(res)
    // 统一处理其他响应格式
    if (res.code !== 200 && res.code !== 204 ) {
      ElMessage.error(res.message || '请求失败111' + res.code)
      
      // Token过期处理
      if (res.code === 401) {
        const authStore = useAuthStore()
        authStore.logout()
        router.push('/login')
      }
      
      return Promise.reject(new Error(res.message || '请求失败222' + res))
    }
    
    return res.data
  },
  async (error) => {
    console.error('Response error:', error)
    
    const config = error.config
    
    // 如果是网络错误或超时，进行重试
    if (error.code === 'ECONNABORTED' || error.message.includes('timeout') || error.message.includes('Network Error')) {
      if (!config.retryCount) {
        config.retryCount = 0
      }
      
      if (config.retryCount < MAX_RETRY_COUNT) {
        config.retryCount++
        console.log(`请求重试第 ${config.retryCount} 次:`, config.url)
        
        try {
          return await retryRequest(config, config.retryCount)
        } catch (retryError) {
          console.error('重试失败:', retryError)
        }
      }
    }
    
    // 显示友好的错误信息
    let errorMessage = '网络错误'
    if (error.response) {
      errorMessage = error.response.data?.message || `请求失败 (${error.response.status})`
    } else if (error.code === 'ECONNABORTED') {
      errorMessage = '请求超时，请检查网络连接'
    } else if (error.message.includes('Network Error')) {
      errorMessage = '网络连接失败，请检查网络设置'
    }
    
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

export default service