import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { userApi } from '@/api/client'
import type { User } from '@/types'

export const useUsersStore = defineStore('users', () => {
  const list = ref<User[]>([])
  const loading = ref(false)
  const total = ref(0)

  async function fetchList() {
    loading.value = true
    const res = await userApi.list()
    loading.value = false
    if (res.code === 200) list.value = res.data
    return res
  }

  async function updateRole(id: number, isAdmin: boolean) {
    const res = await userApi.updateRole(id, { is_admin: isAdmin })
    if (res.code === 200) {
      const u = list.value.find(x => x.id === id)
      if (u) u.is_admin = isAdmin
    }
    return res
  }

  async function deleteUser(id: number) {
    const res = await userApi.delete(id)
    if (res.code === 200) list.value = list.value.filter(u => u.id !== id)
    return res
  }

  const adminCount = computed(() => list.value.filter(u => u.is_admin).length)

  return { list, loading, total, adminCount, fetchList, updateRole, deleteUser }
})
