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
        console.log("loginData", loginData)
        const response = await authAPI.login(loginData)
        console.log("response", response)
        this.token = response.data.access_token
        this.refreshToken = response.data.refresh_token
        this.isAuthenticated = true
        
        // 获取用户信息
        await this.fetchUserInfo()
        
        return Promise.resolve(response)
      } catch (error) {
        console.info("error", error)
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
    paths: ['token', 'refreshToken', 'user', 'isAuthenticated']
  }
})