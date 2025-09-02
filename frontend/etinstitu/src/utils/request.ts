import axios, { AxiosInstance, AxiosRequestConfig, AxiosResponse } from 'axios'
import { ElMessage } from 'element-plus'
import router from '../router'

// 创建axios实例
const request: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
request.interceptors.request.use(
  (config: AxiosRequestConfig) => {
    // 获取token
    const token = localStorage.getItem('token') || sessionStorage.getItem('token')
    
    // 如果存在token，则添加到请求头
    if (token) {
      config.headers = config.headers || {}
      config.headers['Authorization'] = `Bearer ${token}`
    }
    
    return config
  },
  (error) => {
    console.error('请求配置错误:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
request.interceptors.response.use(
  (response: AxiosResponse) => {
    // 统一处理响应数据
    const { data } = response
    
    // 根据API文档，后端返回的格式是 { success: boolean, code: number, message: string, data: any }
    if (data && typeof data === 'object') {
      // 如果有success字段，且为false，则视为错误
      if ('success' in data && !data.success) {
        // 显示错误信息
        ElMessage.error(data.message || '请求失败')
        
        // 处理特定错误码
        handleErrorByCode(data.code)
        
        return Promise.reject(new Error(data.message || '请求失败'))
      }
      
      // 返回完整的响应数据，包含success、code、message、data
      return data
    }
    
    return response
  },
  (error) => {
    console.error('响应错误:', error)
    
    // 处理网络错误
    if (!error.response) {
      ElMessage.error('网络错误，请检查网络连接')
      return Promise.reject(error)
    }
    
    // 处理HTTP错误状态码
    const { status } = error.response
    let errorMessage = '请求失败'
    
    switch (status) {
      case 400:
        errorMessage = '请求参数错误'
        break
      case 401:
        errorMessage = '未授权，请重新登录'
        // 清除token并跳转到登录页面
        handleUnauthorized()
        break
      case 403:
        errorMessage = '权限不足'
        break
      case 404:
        errorMessage = '请求的资源不存在'
        break
      case 500:
        errorMessage = '服务器内部错误'
        break
      default:
        errorMessage = `请求失败，状态码：${status}`
    }
    
    // 显示错误信息
    ElMessage.error(errorMessage)
    
    // 处理特定错误码
    if (error.response.data && error.response.data.code) {
      handleErrorByCode(error.response.data.code)
    }
    
    return Promise.reject(error)
  }
)

// 处理未授权错误
function handleUnauthorized() {
  // 清除token
  localStorage.removeItem('token')
  sessionStorage.removeItem('token')
  
  // 跳转到登录页面
  router.replace({
    path: '/login',
    query: {
      redirect: router.currentRoute.value.fullPath
    }
  })
}

// 根据错误码处理错误
function handleErrorByCode(code: number) {
  switch (code) {
    case 40101:
      // 未登录或token过期
      handleUnauthorized()
      break
    case 40301:
      // 权限不足
      ElMessage.warning('您没有权限执行此操作')
      break
    case 50001:
      // 数据库错误
      ElMessage.error('系统繁忙，请稍后再试')
      break
    // 可以根据项目需求添加更多错误码处理
    default:
      break
  }
}

// 导出request实例和常见的HTTP请求方法
export default request

export const get = <T = any>(url: string, params?: any, config?: AxiosRequestConfig): Promise<T> => {
  return request.get<T>(url, { params, ...config })
}

export const post = <T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<T> => {
  return request.post<T>(url, data, config)
}

export const put = <T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<T> => {
  return request.put<T>(url, data, config)
}

export const del = <T = any>(url: string, params?: any, config?: AxiosRequestConfig): Promise<T> => {
  return request.delete<T>(url, { params, ...config })
}

export const patch = <T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<T> => {
  return request.patch<T>(url, data, config)
}

// 文件上传请求
export const uploadFile = <T = any>(url: string, file: File, filename: string = 'file', config?: AxiosRequestConfig): Promise<T> => {
  const formData = new FormData()
  formData.append(filename, file)
  
  return request.post<T>(url, formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    },
    ...config
  })
}

// 批量文件上传请求
export const uploadFiles = <T = any>(url: string, files: File[], filename: string = 'files', config?: AxiosRequestConfig): Promise<T> => {
  const formData = new FormData()
  files.forEach(file => formData.append(filename, file))
  
  return request.post<T>(url, formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    },
    ...config
  })
}

// 下载文件请求
export const downloadFile = (url: string, params?: any, filename?: string): void => {
  request.get(url, {
    params,
    responseType: 'blob'
  }).then(response => {
    const blob = new Blob([response.data])
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    
    // 设置文件名
    if (filename) {
      link.download = filename
    } else {
      // 尝试从响应头中获取文件名
      const contentDisposition = response.headers['content-disposition']
      if (contentDisposition) {
        const match = contentDisposition.match(/filename="?([^;"]+)"?/)
        if (match && match[1]) {
          link.download = decodeURIComponent(match[1])
        }
      }
    }
    
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
  }).catch(error => {
    console.error('文件下载失败:', error)
    ElMessage.error('文件下载失败')
  })
}

// 检查响应是否成功
export const isResponseSuccess = (response: any): boolean => {
  return response && typeof response === 'object' && response.success === true
}

// 获取响应中的数据
export const getResponseData = (response: any): any => {
  if (isResponseSuccess(response)) {
    return response.data
  }
  return null
}