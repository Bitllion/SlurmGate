import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as authApi from '@/api/auth'

interface UserInfo {
  id: number
  username: string
  email: string
  role: string
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('access_token') || '')
  const refreshTokenValue = ref(localStorage.getItem('refresh_token') || '')
  const userInfo = ref<UserInfo | null>(null)
  const isLoggedIn = ref(!!token.value)

  function setToken(access: string, refresh: string) {
    token.value = access
    refreshTokenValue.value = refresh
    localStorage.setItem('access_token', access)
    localStorage.setItem('refresh_token', refresh)
    isLoggedIn.value = true
  }

  function clearToken() {
    token.value = ''
    refreshTokenValue.value = ''
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
    isLoggedIn.value = false
    userInfo.value = null
  }

  async function login(username: string, password: string, remember = false) {
    const res = await authApi.login(username, password, remember)
    setToken(res.data.access_token, res.data.refresh_token)
    userInfo.value = res.data.user
    return res
  }

  async function register(username: string, email: string, password: string) {
    return await authApi.register(username, email, password)
  }

  async function fetchProfile() {
    const res = await authApi.getProfile()
    userInfo.value = res.data
    return res
  }

  function logout() {
    authApi.logout().catch(() => {})
    clearToken()
  }

  return {
    token,
    refreshTokenValue,
    userInfo,
    isLoggedIn,
    setToken,
    clearToken,
    login,
    register,
    fetchProfile,
    logout,
  }
})
