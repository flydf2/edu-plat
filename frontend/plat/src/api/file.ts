
import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'

// 创建文件服务专用axios实例
const fileRequest = axios.create({
  baseURL: import.meta.env.VITE_APP_FILE_API || 'http://localhost:8081/api/v1',
  timeout: 8000,
  headers: {
    'Content-Type': 'application/json;charset=UTF-8'
  }
})

// 请求拦截器
fileRequest.interceptors.request.use(   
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
  },
  (error) => {
    console.error('Course request error:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
fileRequest.interceptors.response.use(
  (response) => {
    const res = response.data
    if (res.code !== 200 && res.code !== 204) {
      ElMessage.error(res.message || '文件请求失败')
      return Promise.reject(new Error(res.message || '文件请求失败'))
    }
    return res
  },
  (error) => {
    console.error('Course response error:', error)
    let errorMessage = '课程网络错误'
    if (error.response) {
      errorMessage = error.response.data?.message || `课程请求失败 (${error.response.status})`
    } else if (error.code === 'ECONNABORTED') {
      errorMessage = '课程请求超时，请检查网络连接'
    } else if (error.message.includes('Network Error')) {
      errorMessage = '课程网络连接失败，请检查网络设置'
    }
    ElMessage.error(errorMessage)
    return Promise.reject(error)
  }
)

export const fileAPI = {
  // 用户注册
  upload : async (data: FormData) => {
    const res = await fileRequest<{data : {file_url: string}}>({
      url: '/api/v1/files/upload',
      method: 'post',
      data,
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
    
    return res
  },
  delete : async (url: string) => {
    const res = await fileRequest<{data : {file_url: string}}>({
      url: '/api/v1/files/delete',
      method: 'post',
      data: {
        url
      }
    })
    return res
  },
  get : async (url: string) => {
    const res = await fileRequest<{data : {file_url: string}}>({
      url: '/api/v1/files/get',
      method: 'post',
      data: {
        url
      }
    })
    return res
  },
  getInfo : async (url: string) => {
    const res = await fileRequest<{data : {file_url: string}}>({
      url: '/api/v1/files/getInfo',
      method: 'post',
      data: {
        url
      }
    })
    return res
  }
}