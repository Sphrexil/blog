import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { categoryApi } from '@/api/client'
import type { Category, CategoryForm } from '@/types'

export const useCategoriesStore = defineStore('categories', () => {
  const list = ref<Category[]>([])
  const loading = ref(false)
  const total = ref(0)

  async function fetchList() {
    loading.value = true
    const res = await categoryApi.list()
    loading.value = false
    if (res.code === 200) list.value = res.data
    return res
  }

  async function create(payload: CategoryForm) {
    const res = await categoryApi.create(payload)
    if (res.code === 200) list.value.unshift(res.data)
    return res
  }

  async function update(id: number, payload: CategoryForm) {
    const res = await categoryApi.update(id, payload)
    if (res.code === 200) {
      const idx = list.value.findIndex(c => c.id === id)
      if (idx !== -1) list.value[idx] = res.data
    }
    return res
  }

  async function remove(id: number) {
    const res = await categoryApi.delete(id)
    if (res.code === 200) list.value = list.value.filter(c => c.id !== id)
    return res
  }

  const totalCount = computed(() => list.value.length)

  return { list, loading, total, totalCount, fetchList, create, update, remove }
})
