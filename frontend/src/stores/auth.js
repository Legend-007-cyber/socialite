import { defineStore } from 'pinia'
import { ref } from 'vue'
import { login as apiLogin, logout as apiLogout, register as apiRegister, getProfile } from '@/api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(null)
  const isAuthenticated = ref(false)
  const loading = ref(false)
  const error = ref(null)

  async function fetchCurrentUser() {
    try {
      const res = await getProfile()
      user.value = res.data
      isAuthenticated.value = true
    } catch {
      user.value = null
      isAuthenticated.value = false
    }
  }

  async function loginUser(credentials) {
    loading.value = true
    error.value = null
    try {
      const res = await apiLogin(credentials)
      await fetchCurrentUser()
      return res.data
    } catch (err) {
      error.value = err.response?.data || 'Login failed'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function registerUser(data) {
    loading.value = true
    error.value = null
    try {
      const res = await apiRegister(data)
      return res.data
    } catch (err) {
      error.value = err.response?.data || 'Registration failed'
      throw err
    } finally {
      loading.value = false
    }
  }

  async function logoutUser() {
    try {
      await apiLogout()
    } finally {
      user.value = null
      isAuthenticated.value = false
    }
  }

  return { user, isAuthenticated, loading, error, fetchCurrentUser, loginUser, registerUser, logoutUser }
})
