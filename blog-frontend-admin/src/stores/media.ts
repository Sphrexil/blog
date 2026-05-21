import { defineStore } from 'pinia'
import { ref } from 'vue'
import { mediaApi } from '@/api/client'
import type { Media } from '@/types'

export const useMediaStore = defineStore('media', () => {
  const list = ref<Media[]>([])
  const loading = ref(false)

  async function fetchList() {
    loading.value = true
    const res = await mediaApi.list()
    loading.value = false
    // Real backend returns { list: Media[], total: number } in res.data
    if (res.code === 200) list.value = res.data.list
    return res
  }

  async function upload(file: File) {
    const res = await mediaApi.upload(file)
    if (res.code === 200) list.value.unshift(res.data)
    return res
  }

  async function remove(id: number) {
    const res = await mediaApi.delete(id)
    if (res.code === 200) list.value = list.value.filter(m => m.id !== id)
    return res
  }

  return { list, loading, fetchList, upload, remove }
})