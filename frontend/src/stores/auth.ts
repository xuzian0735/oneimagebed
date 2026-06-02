import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { login as apiLogin, getMe, type LoginResponse, type UserInfo } from '@/api/auth'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<UserInfo | null>(null)
  const token = ref<string | null>(localStorage.getItem('token'))

  const isLoggedIn = computed(() => !!token.value && !!user.value)
  const isAdmin = computed(() => user.value?.role === 0)

  function setAuth(data: LoginResponse) {
    token.value = data.token
    user.value = data.user
    localStorage.setItem('token', data.token)
  }

  async function login(username: string, password: string) {
    const data = await apiLogin(username, password)
    setAuth(data)
  }

  async function checkAuth() {
    if (!token.value) return
    try {
      const info = await getMe()
      user.value = info
    } catch {
      // Token invalid, clear it
      token.value = null
      user.value = null
      localStorage.removeItem('token')
    }
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem('token')
  }

  return {
    user,
    token,
    isLoggedIn,
    isAdmin,
    login,
    checkAuth,
    logout,
  }
})
