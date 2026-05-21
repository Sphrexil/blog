import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { loginApi } from '@/api/client'
import type { ApiResponse } from '@/types'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(localStorage.getItem('admin_jwt'))
  const user = ref<{ id: number; username: string; email: string; is_admin: boolean } | null>(null)

  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.is_admin ?? false)

  async function login(username: string, password: string): Promise<ApiResponse> {
    const res = await loginApi(username, password)
    if (res.code === 200 && res.data?.token) {
      token.value = res.data.token
      user.value = res.data.user
      localStorage.setItem('admin_jwt', res.data.token)
    }
    return res
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem('admin_jwt')
  }

  return { token, user, isLoggedIn, isAdmin, login, logout }
})