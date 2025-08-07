import { defineStore } from 'pinia'

interface User {
  id: number
  username: string
  email: string
  role: 'student' | 'teacher' | 'admin'
}

interface AuthState {
  isAuthenticated: boolean
  user: User | null
  token: string | null
  refreshToken: string | null
}

export const useAuthStore = defineStore('auth', {
  state: (): AuthState => ({
    isAuthenticated: false,
    user: null,
    token: null,
    refreshToken: null
  }),
  
  getters: {
    isStudent: (state) => state.user?.role === 'student',
    isTeacher: (state) => state.user?.role === 'teacher',
    isAdmin: (state) => state.user?.role === 'admin',
    userName: (state) => state.user?.username || '',
    userRole: (state) => state.user?.role || ''
  },
  
  actions: {
    // 设置用户信息
    setUser(user: User) {
      this.user = user
      this.isAuthenticated = true
    },
    
    // 设置令牌
    setTokens(token: string, refreshToken: string) {
      this.token = token
      this.refreshToken = refreshToken
    },
    
    // 清除认证信息
    clearAuth() {
      this.isAuthenticated = false
      this.user = null
      this.token = null
      this.refreshToken = null
    },
    
    // 登录 - 简化版本
    async login(credentials: { username: string; password: string }) {
      // TODO: 实现实际的登录逻辑
      console.log('Login with:', credentials)
    },
    
    // 登出
    async logout() {
      // TODO: 实现实际的登出逻辑
      this.clearAuth()
    }
  },
  
  persist: {
    key: 'auth',
    storage: localStorage,
    paths: ['token', 'refreshToken', 'user', 'isAuthenticated']
  }
}) 