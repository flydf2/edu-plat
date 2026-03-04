import { defineStore } from 'pinia'
import { ref } from 'vue'

interface User {
  id: string
  name: string
  email: string
  avatar: string
  role: string
  bio?: string
  education?: string
  experience?: string
  specialties?: string[]
}

export const useUserStore = defineStore('user', () => {
  const user = ref<User | null>(null)
  
  const setUser = (newUser: User) => {
    user.value = newUser
  }
  
  const clearUser = () => {
    user.value = null
  }
  
  return {
    user,
    setUser,
    clearUser
  }
}, {
  persist: true
})