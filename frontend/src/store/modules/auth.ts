import { defineStore } from 'pinia'
import { authAPI, type LoginParams, type LoginResult } from '@/api/auth'
import { userAPI } from '@/api/user'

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

        console.info('登录成功，状态已更新:', this.$state)
        console.info('状态将通过Pinia持久化插件自动保存到localStorage')
        
        // 验证持久化是否工作，如果不工作则手动保存
        setTimeout(() => {
          const storedAuth = localStorage.getItem('auth')
          console.log('localStorage中的auth数据:', storedAuth)
          if (storedAuth) {
            console.log('Pinia持久化插件工作正常！')
          } else {
            console.warn('Pinia持久化插件未工作，手动保存状态到localStorage')
            // 手动保存状态
            localStorage.setItem('auth', JSON.stringify({
              token: this.token,
              refreshToken: this.refreshToken,
              user: this.user,
              isAuthenticated: this.isAuthenticated,
              permissions: this.permissions
            }))
            console.log('手动持久化完成')
          }
        }, 100)
        return Promise.resolve(response)
      } catch (error) {
        console.error('登录错误:', error)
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
        const response = await userAPI.getUserProfile()
        // 正确处理响应数据结构，从response.data.data中获取用户信息
        const userInfo: UserInfo = {
          id: response.data.id,
          username: response.data.username,
          email: response.data.email,
          phone: response.data.phone,
          role: response.data.role,
          avatar: response.data.avatar_url,
          created_at: response.data.created_at,
          updated_at: response.data.updated_at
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
    }
  },
  
  persist: {
    key: 'auth',
    storage: localStorage,
    paths: ['token', 'refreshToken', 'user', 'isAuthenticated', 'permissions']
  }
})