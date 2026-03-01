import { defineStore } from 'pinia'

interface UserState {
  userInfo: {
    id: number
    username: string
    email: string
    avatar: string
    phone: string
    studentId: string
    name: string
  } | null
  loading: boolean
  error: string | null
}

export const useUserStore = defineStore('user', {
  state: (): UserState => ({
    userInfo: JSON.parse(localStorage.getItem('userInfo') || 'null'),
    loading: false,
    error: null
  }),
  getters: {
    getUserInfo: (state) => state.userInfo,
    getLoading: (state) => state.loading,
    getError: (state) => state.error
  },
  actions: {
    setUserInfo(userInfo: any) {
      this.userInfo = userInfo
      localStorage.setItem('userInfo', JSON.stringify(userInfo))
    },
    clearUserInfo() {
      this.userInfo = null
      localStorage.removeItem('userInfo')
    },
    setLoading(loading: boolean) {
      this.loading = loading
    },
    setError(error: string | null) {
      this.error = error
    },
    reset() {
      this.userInfo = null
      this.loading = false
      this.error = null
      localStorage.removeItem('userInfo')
    }
  },
  persist: true
})
