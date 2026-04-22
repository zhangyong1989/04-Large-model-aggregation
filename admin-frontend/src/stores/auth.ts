import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')

  const userInfo = computed(() => {
    try {
      if (!token.value || token.value === 'admin-secret-token-change-me') {
        return { username: 'Admin', display_name: 'Admin', role: 'admin' }
      }
      const base64 = token.value.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
      return JSON.parse(
        decodeURIComponent(
          Array.from(atob(base64), (c) => '%' + c.charCodeAt(0).toString(16).padStart(2, '0')).join('')
        )
      )
    } catch {
      return { username: 'Admin', display_name: 'Admin', role: 'admin' }
    }
  })

  const displayName = computed(() => userInfo.value.display_name || userInfo.value.username || 'Admin')
  const role = computed(() => userInfo.value.role || 'admin')
  const isLoggedIn = computed(() => !!token.value)

  function setToken(t: string) {
    token.value = t
    localStorage.setItem('token', t)
  }

  function logout() {
    token.value = ''
    localStorage.removeItem('token')
  }

  return { token, userInfo, displayName, role, isLoggedIn, setToken, logout }
})
