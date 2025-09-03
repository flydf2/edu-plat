import { defineStore } from 'pinia'
import { authAPI, type LoginParams } from '@/api/auth'
import { userAPI } from '@/api/user'

export interface UserInfo {
  id: string | number
  username: string
  email: string
  phone?: string
  role: string
  avatar?: string
  created_at: string
  updated_at?: string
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
    userRole: (state) => state.user?.role || '',
    canCreateLive: (state) => state.user?.role === 'teacher' || state.user?.role === 'admin',
    canManageLive: (state) => state.user?.role === 'teacher' || state.user?.role === 'admin'
  },
  
  actions: {
    // 登录
    async login(loginData: LoginParams) {
      try {
        // 确保传递给API的数据格式正确
        const loginParams = {
          username: loginData.username,
          password: loginData.password,
          captcha_code: loginData.captcha_code,
          captcha_id: loginData.captcha_id
        }
        
        const response = await authAPI.login(loginParams)
        this.token = response.data.access_token
        this.refreshToken = response.data.refresh_token
        this.isAuthenticated = true
        
        // 获取用户信息
        await this.fetchUserInfo()

        console.info('直播应用登录成功，状态已更新:', this.$state)
        
        return Promise.resolve(response)
      } catch (error) {
        console.error('直播应用登录错误:', error)
        return Promise.reject(error)
      }
    },
    
    // 登出
    async logout() {
      try {
        if (this.token) {
          await authAPI.logout()
        }
      } catch (error) {
        console.error('Logout error:', error)
      } finally {
        this.clearAuth()
      }
    },
    
    // 获取用户信息
    async fetchUserInfo() {
      try {
        const response = await userAPI.getUserProfile()
        const userData = response.data
        const userInfo: UserInfo = {
          id: userData.id,
          username: userData.username,
          email: userData.email,
          phone: userData.phone,
          role: userData.role,
          avatar: userData.avatar_url,
          created_at: userData.created_at,
          updated_at: userData.updated_at
        }
        this.user = userInfo
        console.info('成功获取用户信息:', userInfo)
        return userInfo
      } catch (error) {
        console.error('获取用户信息失败:', error)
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
    },

    // 检查权限
    hasPermission(permission: string): boolean {
      return this.permissions.includes(permission)
    },

    // 检查角色
    hasRole(role: string): boolean {
      return this.user?.role === role
    }
  },
  
  persist: {
    key: 'live-auth',
    storage: localStorage,
    paths: ['token', 'refreshToken', 'user', 'isAuthenticated', 'permissions']
  }
})