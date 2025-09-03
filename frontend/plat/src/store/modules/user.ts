import { defineStore } from 'pinia'

export interface User {
  id: number
  username: string
  email: string
  role: string
  avatar?: string
  real_name?: string
  phone?: string
  location?: string
  bio?: string
  education?: string
  major?: string
  university?: string
  experience_years?: number
  hourly_rate?: number
  subjects?: string[]
}

export const useUserStore = defineStore('user', {
  state: () => ({
    user: null as User | null,
    isAuthenticated: false
  }),

  getters: {
    userId: (state) => state.user?.id || 0,
    userRole: (state) => state.user?.role || '',
    userName: (state) => state.user?.real_name || state.user?.username || ''
  },

  actions: {
    setUser(user: User) {
      this.user = user
      this.isAuthenticated = true
    },

    clearUser() {
      this.user = null
      this.isAuthenticated = false
    },

    updateUserInfo(userInfo: Partial<User>) {
      if (this.user) {
        this.user = { ...this.user, ...userInfo }
      }
    }
  },

  persist: true
})
