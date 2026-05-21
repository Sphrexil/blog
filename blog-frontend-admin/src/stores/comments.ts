import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { commentApi } from '@/api/client'
import type { Comment } from '@/types'

export const useCommentsStore = defineStore('comments', () => {
  const list = ref<Comment[]>([])
  const total = ref(0)
  const page = ref(1)
  const limit = ref(10)
  const statusFilter = ref<string | undefined>(undefined)
  const loading = ref(false)

  async function fetchComments(params?: { page?: number; limit?: number; status?: string }) {
    loading.value = true
    const res = await commentApi.list(params ?? { page: page.value, limit: limit.value, status: statusFilter.value })
    loading.value = false
    if (res.code === 200) {
      // Real backend returns { list, total } in res.data; mock returns { data, total } in res.data.data
      list.value = res.data.list
      total.value = res.data.total
      if (params) {
        page.value = params.page ?? page.value
        limit.value = params.limit ?? limit.value
        statusFilter.value = params.status
      }
    }
    return res
  }

  const pendingCount = computed(() => list.value.filter(c => c.status === 'pending').length)

  async function approve(id: number) {
    const res = await commentApi.approve(id)
    if (res.code === 200) {
      const c = list.value.find(x => x.id === id)
      if (c) c.status = 'approved'
    }
    return res
  }

  async function remove(id: number) {
    const res = await commentApi.delete(id)
    if (res.code === 200) {
      list.value = list.value.filter(c => c.id !== id)
    }
    return res
  }

  async function reject(id: number) {
    const res = await commentApi.reject(id)
    if (res.code === 200) {
      const c = list.value.find(x => x.id === id)
      if (c) c.status = 'rejected'
    }
    return res
  }

  return { list, total, page, limit, statusFilter, loading, pendingCount, fetchComments, approve, remove, reject }
})