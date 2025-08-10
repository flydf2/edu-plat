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
  
  getters: {
    isStudent: (state) => state.user?.role === 'student',
    isTeacher: (state) => state.user?.role === 'teacher',
    isAdmin: (state) => state.user?.role === 'admin',
    userName: (state) => state.user?.username || '',
    userRole: (state) => state.user?.role || ''
  },
  
  actions: {
    // 登录
    async login(loginData: LoginParams) {
      try {
        const response = await authAPI.login(loginData)
        this.token = response.data.access_token
        this.refreshToken = response.data.refresh_token
        this.isAuthenticated = true
        
        // 获取用户信息
        // this.fetchUserInfo()
        await this.fetchUserInfo()

        console.log('登录成功，状态已更新:', this.$state)
        console.log('持久化状态到localStorage...')
        // 强制持久化到本地
        localStorage.setItem('auth', JSON.stringify({
          'token': this.token,
          'refreshToken': this.refreshToken,
          'user': this.user,
          'isAuthenticated': true,
          'permissions': this.permissions
        }))
        return Promise.resolve(response)
      } catch (error) {
        console.info('登录错误:', error)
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
        const response = await authAPI.validateToken()
        const userInfo: UserInfo = response.data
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
        if (!this.refreshToken) {
          throw new Error('No refresh token available')
        }
        const response = await authAPI.refreshToken(this.refreshToken)
        this.token = response.data.access_token
        this.refreshToken = response.data.refresh_token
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
    paths: ['token', 'refreshToken', 'user', 'isAuthenticated'],
    // 添加序列化和反序列化配置，确保复杂对象正确处理
    serializer: {
      serialize: (value) => JSON.stringify(value),
      deserialize: (value) => JSON.parse(value)
    }
  }
})