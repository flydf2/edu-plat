import axios, { type AxiosInstance, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '../store/modules/auth'
import router from '../router'

// 扩展Error类型以支持response属性
export interface ApiError extends Error {
  response?: {
    status: number
    data: any
    message: string
  }
}

// 创建axios实例
const service: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://teacher.edu.eluup.com',
  timeout: 8000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  },
  validateStatus: (status) => {
    return status >= 200 && status < 600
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
    const token = authStore.getToken
    if (token) {
      config.headers = config.headers || {}
      config.headers['Authorization'] = `Bearer ${token}`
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
      const res = response.data
      
      // 检查HTTP状态码和业务状态码
      if (response.status >= 400 || (res.code && res.code !== 200 && res.code !== 204)) {
        // Token过期处理
        if (response.status === 401 || res.code === 401) {
          ElMessage.error(res.message || '登录已过期，请重新登录')
          const authStore = useAuthStore()
          authStore.reset()
          router.push('/login')
          return Promise.reject(new Error(res.message || '登录已过期'))
        }
        
        // 对于其他错误，不在这里显示ElMessage，而是将错误信息传递给组件处理
        const error = new Error(res.message || '请求失败') as ApiError
        // 将完整的响应数据附加到错误对象上，方便组件获取
        error.response = {
          status: response.status || res.code,
          data: res,
          message: res.message
        }
        
        return Promise.reject(error)
      }
      
      // 处理后端返回的数据格式，提取data字段
      return res.data || res
    },
  async (error) => {
    console.error('Response error:', error)
    
    const config = error.config
    
    // 处理HTTP错误状态码（如409等业务错误）
    if (error.response && error.response.data) {
      const res = error.response.data
      
      // 如果是401错误，特殊处理
      if (error.response.status === 401) {
        ElMessage.error(res.message || '登录已过期，请重新登录')
        const authStore = useAuthStore()
        authStore.reset()
        router.push('/login')
        return Promise.reject(new Error(res.message || '登录已过期'))
      }
      
      // 对于其他业务错误，创建包含接口返回信息的错误对象
      const apiError = new Error(res.message || '请求失败') as ApiError
      apiError.response = {
        status: error.response.status,
        data: res,
        message: res.message
      }
      
      return Promise.reject(apiError)
    }
    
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
    
    // 其他网络错误的友好提示
    let errorMessage = '网络错误'
    if (error.code === 'ECONNABORTED') {
      errorMessage = '请求超时，请检查网络连接'
    } else if (error.message.includes('Network Error')) {
      errorMessage = '网络连接失败，请检查网络设置'
    }
    
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

export default service